package appapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/router"

	"lemmary/backend/internal/aiprovider"
	"lemmary/backend/internal/config"
	"lemmary/backend/internal/localai"
)

type localAIModel struct {
	Job      localai.Job       `json:"job"`
	ID       string            `json:"id"`
	Assets   []string          `json:"assets"`
	Licences []localai.Licence `json:"licences"`
	Ready    bool              `json:"ready"`
}

type localAILicence struct {
	ID       localai.Licence `json:"id"`
	Version  string          `json:"version"`
	URL      string          `json:"url"`
	Accepted bool            `json:"accepted"`
}

type localAIStatus struct {
	Assets   []localai.AssetStatus `json:"assets"`
	Models   []localAIModel        `json:"models"`
	Licences []localAILicence      `json:"licences"`
}

// registerLocalAIRoutes serves the setup wizard of the built-in provider. None
// of it exists under MANAGED: the operator owns that instance's AI.
func registerLocalAIRoutes(g *router.RouterGroup[*core.RequestEvent], app core.App, rt *config.Runtime, m *localai.Manager) {
	off := unlessManaged(rt)
	g.GET("/local-ai/status", bindAdmin(func(e *core.RequestEvent) error {
		return writeLocalAIStatus(e, app, m, http.StatusOK)
	})).BindFunc(off)
	g.GET("/local-ai/licences/{id}", bindAdmin(handleGetLocalAILicence)).BindFunc(off)
	g.POST("/local-ai/accept", bindAdmin(handlePostLocalAIAccept(app, m))).BindFunc(off)
	g.POST("/local-ai/install", bindAdmin(handlePostLocalAIInstall(app, m))).BindFunc(off)
}

func writeLocalAIStatus(e *core.RequestEvent, app core.App, m *localai.Manager, status int) error {
	out := localAIStatus{Assets: m.Status()}
	for _, mod := range localai.Models {
		out.Models = append(out.Models, localAIModel{
			Job: mod.Job, ID: mod.ID, Assets: mod.Assets, Licences: mod.Licences(), Ready: m.Ready(mod.Job, mod.ID),
		})
	}
	for _, t := range localai.Licences {
		accepted, err := localai.Accepted(app, t.ID)
		if err != nil {
			return writeError(e, http.StatusInternalServerError, "Failed to read the accepted licences.")
		}
		out.Licences = append(out.Licences, localAILicence{ID: t.ID, Version: t.Version, URL: t.URL, Accepted: accepted})
	}
	return writeJSON(e, status, out)
}

// The full text is served only for the licence the wizard shows in full; the
// Gemma terms are linked.
func handleGetLocalAILicence(e *core.RequestEvent) error {
	if localai.Licence(e.Request.PathValue("id")) != localai.LicenceOCRia {
		return writeError(e, http.StatusNotFound, "Unknown licence.")
	}
	return writeJSON(e, http.StatusOK, map[string]string{"text": localai.OCRiaLicenceText()})
}

func handlePostLocalAIAccept(app core.App, m *localai.Manager) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		var req struct {
			Licence localai.Licence `json:"licence"`
		}
		if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
			return writeError(e, http.StatusBadRequest, "Invalid request body.")
		}
		if _, ok := localai.FindTerms(req.Licence); !ok {
			return writeError(e, http.StatusBadRequest, "Unknown licence.")
		}
		if err := localai.Accept(app, req.Licence, e.Auth.Email()); err != nil {
			return writeError(e, http.StatusInternalServerError, "Failed to record the accepted licence.")
		}
		return writeLocalAIStatus(e, app, m, http.StatusOK)
	}
}

// handlePostLocalAIInstall starts the downloads a model needs and, once they
// have all verified, binds the job to it. Nothing is bound before then, so a
// binding never names a model that cannot run.
func handlePostLocalAIInstall(app core.App, m *localai.Manager) func(*core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		var req struct {
			ProviderID string      `json:"provider_id"`
			Job        localai.Job `json:"job"`
			Model      string      `json:"model"`
		}
		if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
			return writeError(e, http.StatusBadRequest, "Invalid request body.")
		}
		p, err := aiprovider.FindByID(app, req.ProviderID)
		if err != nil || p == nil || p.SDK != aiprovider.SDKLemmaryLocalAI {
			return writeError(e, http.StatusBadRequest, "Choose a Lemmary Engine provider.")
		}
		model, ok := localai.FindModel(req.Job, strings.TrimSpace(req.Model))
		if !ok {
			return writeError(e, http.StatusBadRequest, "Unknown Lemmary Engine model.")
		}
		for _, l := range model.Licences() {
			accepted, err := localai.Accepted(app, l)
			if err != nil {
				return writeError(e, http.StatusInternalServerError, "Failed to read the accepted licences.")
			}
			if !accepted {
				return writeError(e, http.StatusConflict, "Accept the model's licence before downloading it.")
			}
		}
		settings, err := app.FindRecordById(config.CollectionName, config.SingletonID)
		if err != nil {
			return writeError(e, http.StatusInternalServerError, "Failed to read the settings.")
		}
		asked := bindingOf(settings, model.Job)
		logger := app.Logger().With("component", "local_ai", "model", model.ID)
		m.Install(model, func(err error, latest bool) {
			if err != nil {
				logger.Warn("local AI download failed", "error", err)
				return
			}
			if !latest {
				logger.Info("a later install of this job was asked for; not binding this one")
				return
			}
			if err := bindLocalAI(app, p.ID, model, asked); err != nil {
				logger.Warn("binding the installed local AI model failed", "error", err)
			}
		})
		return writeLocalAIStatus(e, app, m, http.StatusAccepted)
	}
}

type jobBinding struct{ provider, model string }

func bindingOf(settings *core.Record, job localai.Job) jobBinding {
	if job == localai.JobOCR {
		return jobBinding{settings.GetString("ocr_provider_id"), settings.GetString("ocr_model")}
	}
	return jobBinding{settings.GetString("embedding_provider_id"), settings.GetString("embedding_model")}
}

// bindLocalAI points the job at the installed model, unless the provider was
// deleted or changed while it downloaded, or the job's binding is no longer
// the one it was when the install was asked for: someone chose since.
func bindLocalAI(app core.App, providerID string, model localai.Model, asked jobBinding) error {
	p, err := aiprovider.FindByID(app, providerID)
	if err != nil || p == nil || p.SDK != aiprovider.SDKLemmaryLocalAI {
		return nil
	}
	return app.RunInTransaction(func(txApp core.App) error {
		settings, err := txApp.FindRecordById(config.CollectionName, config.SingletonID)
		if err != nil {
			return err
		}
		if now := bindingOf(settings, model.Job); now != asked || now == (jobBinding{providerID, model.ID}) {
			return nil
		}
		switch model.Job {
		case localai.JobOCR:
			settings.Set("ocr_provider_id", providerID)
			settings.Set("ocr_model", model.ID)
		case localai.JobEmbed:
			settings.Set("embedding_provider_id", providerID)
			settings.Set("embedding_model", model.ID)
			settings.Set("embedding_dims", 0)
		}
		return txApp.Save(settings)
	})
}
