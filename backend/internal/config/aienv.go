package config

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"lemmary/backend/internal/aiprovider"
	"lemmary/backend/internal/localai"
	"lemmary/backend/internal/strutil"
)

// AIEnv is the AI configuration read from the environment, once, before the app exists.
//
// Self-hosted (Managed false, the default): values seed the settings singleton
// on first boot and are inert afterwards; the Settings page is then the authority.
//
// Managed (Managed true): the operator owns the AI bill, so these are re-applied
// on every boot and the tenant cannot edit providers, model bindings, duplicate
// detection, timeouts or retries. Language settings stay tenant-owned.
type AIEnv struct {
	Managed   bool
	Providers aiprovider.Bootstrap

	// Managed only: from this moment the instance refuses writes.
	WritableUntil time.Time

	// Operator-owned in managed mode.
	NearDuplicateEnabled   bool
	NearDuplicateThreshold float64
	OCRTimeout             time.Duration
	AITimeout              time.Duration
	WorkerTimeout          time.Duration
	WorkerMaxRetries       int

	// Seed-only in both modes; managed mode does not reset these on restart.
	DeepSearchLanguages string
	ExtractionPromptVer string

	// LocalAILicences are the built-in provider's licences the operator accepts
	// in LOCAL_AI_ACCEPT_LICENCES, recorded on every boot. A seeded built-in
	// model needs its own listed here.
	LocalAILicences []localai.Licence

	// ModelCatalogURL is where a model's context window is looked up, so a
	// research turn can be shown against it. Never blank as read from the
	// environment: an empty AI_MODEL_CATALOG_URL falls back to the default, and
	// the lookup is turned off by giving a provider no catalogue in Settings.
	ModelCatalogURL string
}

// Environment variable names in one place, so the error messages and the
// parsing cannot drift apart.
const (
	EnvManaged       = "MANAGED"
	EnvWritableUntil = "WRITABLE_UNTIL"

	// EnvModelCatalogURL points the context-window lookup somewhere other than
	// pi.dev. Empty falls back to that default rather than turning it off.
	EnvModelCatalogURL = "AI_MODEL_CATALOG_URL"

	EnvAISDK     = "AI_SDK"
	EnvAIAPIKey  = "AI_API_KEY"
	EnvAIBaseURL = "AI_BASE_URL"
	EnvAIModel   = "AI_MODEL"

	// EnvAIEmbeddingModel names the retrieval embedding model: on the AI_SDK
	// provider by default, or on the AI_EMBEDDING_SDK one when that is set.
	EnvAIEmbeddingModel = "AI_EMBEDDING_MODEL"

	// The embedding provider block exists for a self-hosted embedding sidecar,
	// which is by definition a different endpoint from the language model. Unset
	// still means embeddings ride on the AI_SDK provider.
	EnvAIEmbeddingSDK     = "AI_EMBEDDING_SDK"
	EnvAIEmbeddingAPIKey  = "AI_EMBEDDING_API_KEY"
	EnvAIEmbeddingBaseURL = "AI_EMBEDDING_BASE_URL"

	// EnvAIResearchModel names the model on the AI_SDK provider that drives the
	// Deep Research reasoning loop. Empty falls back to AI_MODEL.
	EnvAIResearchModel = "AI_RESEARCH_MODEL"

	// The web-search block seeds the provider backing web_search and web_fetch.
	// Unset means no web call is served. Its own SDK always: no SDK that chats
	// or reads a document also searches the web.
	EnvWebSearchSDK     = "WEB_SEARCH_SDK"
	EnvWebSearchAPIKey  = "WEB_SEARCH_API_KEY"
	EnvWebSearchBaseURL = "WEB_SEARCH_BASE_URL"

	// EnvLocalAILicences accepts licences of the built-in provider's models, a
	// comma-separated list of gemma and ocria. Naming one is the operator
	// accepting its terms, the way an admin does in the setup.
	EnvLocalAILicences = "LOCAL_AI_ACCEPT_LICENCES"

	EnvOCRSDK     = "OCR_SDK"
	EnvOCRAPIKey  = "OCR_API_KEY"
	EnvOCRBaseURL = "OCR_BASE_URL"
	EnvOCRModel   = "OCR_MODEL"
)

// AIEnvFromEnv errors on incomplete values only in managed mode, where the
// tenant cannot repair a missing key from Settings. Off it, absence means the
// setup wizard will ask.
func AIEnvFromEnv() (AIEnv, error) {
	managed, err := strictBool(EnvManaged)
	if err != nil {
		return AIEnv{}, err
	}
	env := AIEnv{
		Managed:                managed,
		NearDuplicateEnabled:   getEnvBool("NEAR_DUPLICATE_DETECTION_ENABLED", false),
		NearDuplicateThreshold: getEnvFloat("NEAR_DUPLICATE_THRESHOLD", DefaultNearDuplicateThreshold),
		OCRTimeout:             time.Duration(envIntDefault("OCR_TIMEOUT_SEC", 90, 1)) * time.Second,
		AITimeout:              time.Duration(envIntDefault("AI_TIMEOUT_SEC", 90, 1)) * time.Second,
		WorkerTimeout:          time.Duration(envIntDefault("WORKER_TIMEOUT_SEC", 300, 1)) * time.Second,
		WorkerMaxRetries:       envIntDefault("WORKER_MAX_RETRIES", 0, 0),
		DeepSearchLanguages:    NormalizeLanguageList(os.Getenv("DEEP_SEARCH_LANGUAGES")),
		ExtractionPromptVer:    getEnv("EXTRACTION_PROMPT_VERSION", "v1"),
		ModelCatalogURL:        getEnv(EnvModelCatalogURL, aiprovider.DefaultCatalogURL),
	}

	llm, err := parseLLM()
	if err != nil {
		return AIEnv{}, err
	}
	ocr, err := parseOCR(llm)
	if err != nil {
		return AIEnv{}, err
	}
	embedding, err := parseEmbedding(llm)
	if err != nil {
		return AIEnv{}, err
	}
	// The embedding binding is seeded from the language model's spec; a
	// defaulted model has to reach it too.
	if llm.EmbeddingModel == "" {
		llm.EmbeddingModel = embedding.Model
	}
	webSearch, err := parseWebSearch()
	if err != nil {
		return AIEnv{}, err
	}
	// Before the licence check: on a managed instance the provider is not
	// offered at all, which is the answer worth giving.
	if managed && (aiprovider.BuiltIn(ocr.SDK) || aiprovider.BuiltIn(embedding.SDK)) {
		return AIEnv{}, fmt.Errorf("%s=1 cannot use %s: the built-in provider is not offered on a managed instance",
			EnvManaged, aiprovider.SDKLemmaryLocalAI)
	}
	if env.LocalAILicences, err = parseLocalAI(ocr, embedding, llm.EmbeddingModel); err != nil {
		return AIEnv{}, err
	}
	env.Providers = aiprovider.Bootstrap{LLM: llm, OCR: ocr, Embedding: embedding, WebSearch: webSearch}

	if env.Managed {
		if env.WritableUntil, err = strictTime(EnvWritableUntil); err != nil {
			return AIEnv{}, err
		}
		if err := env.validateManaged(); err != nil {
			return AIEnv{}, err
		}
	}
	return env, nil
}

// strictTime refuses rather than ignores, for strictBool's reason: a typo read
// as unset would leave the instance writable forever.
func strictTime(key string) (time.Time, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s=%q is not an RFC3339 time such as 2026-01-02T15:04:05Z, or leave it unset", key, raw)
	}
	return t, nil
}

// strictBool refuses a value it cannot read rather than falling back to off:
// MANAGED is the billing lock, and a typo read as "off" would leave
// Settings editable and the environment unapplied.
func strictBool(key string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "":
		return false, nil
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf(
			"%s=%q is not a boolean; use 1/true/yes/on or 0/false/no/off, or leave it unset",
			key, os.Getenv(key))
	}
}

func parseLLM() (aiprovider.ProviderSpec, error) {
	baseURL := aiprovider.NormalizeBaseURL(
		strings.TrimSpace(getEnv(EnvAISDK, aiprovider.SDKOpenAI)), os.Getenv(EnvAIBaseURL))
	// An OpenAI-compatible SDK aimed at OpenCode is the opencode SDK. Read before
	// the checks below, so they ask about the SDK that will actually serve.
	sdk := aiprovider.NormalizeOpenCodeSDK(
		strings.TrimSpace(getEnv(EnvAISDK, aiprovider.SDKOpenAI)), baseURL)
	// EnvLLMSDKs, not LLMSDKs: chatgpt chats, but its credential is minted by
	// signing in, so naming it here would seed a row this file cannot complete.
	if !aiprovider.IsLLM(sdk) || aiprovider.RequiresOAuth(sdk) {
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q is not a language-model SDK that can be configured from the environment (want one of %s)",
			EnvAISDK, sdk, strings.Join(aiprovider.EnvLLMSDKs(), ", "))
	}

	if err := missingAddress(EnvAISDK, sdk, EnvAIBaseURL, baseURL); err != nil {
		return aiprovider.ProviderSpec{}, err
	}

	spec := aiprovider.ProviderSpec{
		SDK:            sdk,
		APIKey:         strings.TrimSpace(os.Getenv(EnvAIAPIKey)),
		BaseURL:        baseURL,
		Model:          strings.TrimSpace(getEnv(EnvAIModel, aiprovider.DefaultExtractModel)),
		EmbeddingModel: strings.TrimSpace(os.Getenv(EnvAIEmbeddingModel)),
		ResearchModel:  strings.TrimSpace(os.Getenv(EnvAIResearchModel)),
	}
	return spec, nil
}

// parseOCR reads the optional second provider. Unset runs OCR on the LLM.
func parseOCR(llm aiprovider.ProviderSpec) (aiprovider.ProviderSpec, error) {
	sdk := strings.TrimSpace(os.Getenv(EnvOCRSDK))
	key := strings.TrimSpace(os.Getenv(EnvOCRAPIKey))
	baseURL := strings.TrimSpace(os.Getenv(EnvOCRBaseURL))
	model := strings.TrimSpace(os.Getenv(EnvOCRModel))
	// Before the SDK is compared with the language model, or an OCR_SDK=openai on
	// the same OpenCode endpoint would look like a second provider with no key.
	sdk = aiprovider.NormalizeOpenCodeSDK(sdk, strutil.FirstNonEmpty(baseURL, llm.BaseURL))

	if sdk == "" {
		if key != "" || baseURL != "" || model != "" {
			// A key or model without an SDK is a half-written intention; folding it into
			// the LLM provider would point OCR somewhere not asked for.
			return aiprovider.ProviderSpec{}, fmt.Errorf(
				"%s, %s or %s is set without %s; name the OCR provider's SDK, or leave them all unset to run OCR on the %s provider",
				EnvOCRAPIKey, EnvOCRBaseURL, EnvOCRModel, EnvOCRSDK, EnvAISDK)
		}
		return aiprovider.ProviderSpec{}, nil
	}
	if !aiprovider.ValidSDK(sdk) {
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q is not a known SDK (want one of %s)",
			EnvOCRSDK, sdk, strings.Join(aiprovider.ValidSDKs, ", "))
	}
	if !aiprovider.CanOCR(sdk) {
		// Valid as an SDK, just not for this job. Caught here rather than on the first
		// uploaded document.
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q cannot read a document (want one of %s)",
			EnvOCRSDK, sdk, strings.Join(aiprovider.OCRSDKs(), ", "))
	}
	// EnvOCRSDKs, not OCRSDKs: chatgpt reads documents, but its credential is
	// minted by signing in, so naming it here would seed a row this file can never
	// complete. Bind OCR to it from Settings once it is signed in.
	if aiprovider.RequiresOAuth(sdk) {
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q cannot be configured from the environment: it is signed in to from Settings, not given a key (want one of %s)",
			EnvOCRSDK, sdk, strings.Join(aiprovider.EnvOCRSDKs(), ", "))
	}

	// The same SDK is the same endpoint, so reuse the language model credential.
	if sdk == llm.SDK {
		if key == "" {
			key = llm.APIKey
		}
		if baseURL == "" {
			baseURL = llm.BaseURL
		}
	} else if key == "" && aiprovider.RequiresAPIKey(sdk) {
		// Rejected in both modes: off managed the environment seeds once, and OCR
		// would silently bind to the language model. A local sidecar is exempt because
		// it has no key to give, being reached by URL alone.
		// default when OCR_BASE_URL was left empty.
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q needs %s; it is a different endpoint from %s=%q and cannot borrow its key",
			EnvOCRSDK, sdk, EnvOCRAPIKey, EnvAISDK, llm.SDK)
	}
	if err := missingAddress(EnvOCRSDK, sdk, EnvOCRBaseURL, baseURL); err != nil {
		return aiprovider.ProviderSpec{}, err
	}
	// OCRia-nano reads scans far better than Tesseract; its licence still has
	// to be named in LOCAL_AI_ACCEPT_LICENCES, which parseLocalAI checks.
	if aiprovider.BuiltIn(sdk) && model == "" {
		model = localai.ModelOCRiaNano
	}
	if aiprovider.RequiresOCRModel(sdk) && model == "" {
		if sdk == llm.SDK {
			model = llm.Model
		} else {
			return aiprovider.ProviderSpec{}, fmt.Errorf(
				"%s=%q needs %s; only %s read a document without one",
				EnvOCRSDK, sdk, EnvOCRModel, strings.Join(aiprovider.ModellessOCRSDKs(), ", "))
		}
	}

	return aiprovider.ProviderSpec{
		SDK:     sdk,
		APIKey:  key,
		BaseURL: aiprovider.NormalizeBaseURL(sdk, baseURL),
		Model:   model,
	}, nil
}

// parseEmbedding reads the optional third provider. Unset means embeddings run
// on the language model. Naming an SDK without a model would create a provider
// row with nothing bound to it, which reads as a feature that never embeds.
func parseEmbedding(llm aiprovider.ProviderSpec) (aiprovider.ProviderSpec, error) {
	sdk := strings.TrimSpace(os.Getenv(EnvAIEmbeddingSDK))
	key := strings.TrimSpace(os.Getenv(EnvAIEmbeddingAPIKey))
	baseURL := strings.TrimSpace(os.Getenv(EnvAIEmbeddingBaseURL))
	model := strings.TrimSpace(os.Getenv(EnvAIEmbeddingModel))
	// Same reading as parseLLM, so CanEmbed refuses an AI_EMBEDDING_SDK=openai
	// pointed at OpenCode: that endpoint has no /embeddings whatever it is called.
	sdk = aiprovider.NormalizeOpenCodeSDK(sdk, strutil.FirstNonEmpty(baseURL, llm.BaseURL))

	if sdk == "" {
		if key != "" || baseURL != "" {
			// Same half-written intention parseOCR refuses. AI_EMBEDDING_MODEL alone is
			// not in this list: on its own it means "embed on the AI_SDK provider".
			return aiprovider.ProviderSpec{}, fmt.Errorf(
				"%s or %s is set without %s; name the embedding provider's SDK, or leave them both unset to embed on the %s provider",
				EnvAIEmbeddingAPIKey, EnvAIEmbeddingBaseURL, EnvAIEmbeddingSDK, EnvAISDK)
		}
		// ...unless the language model's SDK cannot embed: opencode chats but serves
		// no /embeddings, so there is nothing to fall back to. Caught here rather than
		// at the first upload, with the binding still reading as configured.
		if model != "" && !aiprovider.CanEmbed(llm.SDK) {
			return aiprovider.ProviderSpec{}, fmt.Errorf(
				"%s is set but %s=%q cannot serve embeddings; name a %s (one of %s), or unset %s to search by keywords alone",
				EnvAIEmbeddingModel, EnvAISDK, llm.SDK, EnvAIEmbeddingSDK,
				strings.Join(aiprovider.EmbeddingSDKs(), ", "), EnvAIEmbeddingModel)
		}
		return aiprovider.ProviderSpec{}, nil
	}
	if !aiprovider.CanEmbed(sdk) {
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q cannot serve embeddings (want one of %s)",
			EnvAIEmbeddingSDK, sdk, strings.Join(aiprovider.EnvEmbeddingSDKs(), ", "))
	}
	// The built-in provider has one embedding model, so there is nothing to ask.
	if aiprovider.BuiltIn(sdk) && model == "" {
		model = localai.ModelEmbeddingGemma
	}
	if model == "" {
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q needs %s; without it the provider is created and nothing binds to it",
			EnvAIEmbeddingSDK, sdk, EnvAIEmbeddingModel)
	}

	// The same SDK is the same endpoint, so reuse the language model credential.
	if sdk == llm.SDK {
		if key == "" {
			key = llm.APIKey
		}
		if baseURL == "" {
			baseURL = llm.BaseURL
		}
	} else if key == "" && aiprovider.RequiresAPIKey(sdk) {
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q needs %s; it is a different endpoint from %s=%q and cannot borrow its key",
			EnvAIEmbeddingSDK, sdk, EnvAIEmbeddingAPIKey, EnvAISDK, llm.SDK)
	}
	if err := missingAddress(EnvAIEmbeddingSDK, sdk, EnvAIEmbeddingBaseURL, baseURL); err != nil {
		return aiprovider.ProviderSpec{}, err
	}

	return aiprovider.ProviderSpec{
		SDK:     sdk,
		APIKey:  key,
		BaseURL: aiprovider.NormalizeBaseURL(sdk, baseURL),
		Model:   model,
	}, nil
}

// parseLocalAI reads LOCAL_AI_ACCEPT_LICENCES and checks what OCR_SDK and
// AI_EMBEDDING_SDK name of the built-in provider: a model it has, and the
// licence that model needs accepted. Refused at boot rather than seeded
// half-done: a row bound to a model it may never download reads as working.
func parseLocalAI(ocr, embedding aiprovider.ProviderSpec, embeddingModel string) ([]localai.Licence, error) {
	var accepted []localai.Licence
	for part := range strings.SplitSeq(os.Getenv(EnvLocalAILicences), ",") {
		id := localai.Licence(strings.ToLower(strings.TrimSpace(part)))
		if id == "" {
			continue
		}
		if _, ok := localai.FindTerms(id); !ok {
			return nil, fmt.Errorf("%s names %q; want gemma, ocria or both", EnvLocalAILicences, id)
		}
		accepted = append(accepted, id)
	}
	for _, seeded := range []struct {
		sdkVar, modelVar string
		spec             aiprovider.ProviderSpec
		job              localai.Job
		model            string
	}{
		{EnvOCRSDK, EnvOCRModel, ocr, localai.JobOCR, ocr.Model},
		{EnvAIEmbeddingSDK, EnvAIEmbeddingModel, embedding, localai.JobEmbed, embeddingModel},
	} {
		if !aiprovider.BuiltIn(seeded.spec.SDK) {
			continue
		}
		model, ok := localai.FindModel(seeded.job, seeded.model)
		if !ok {
			return nil, fmt.Errorf("%s=%q has no model %q for %s (want one of %s)", seeded.sdkVar, seeded.spec.SDK,
				seeded.model, seeded.modelVar, strings.Join(localModelIDs(seeded.job), ", "))
		}
		if err := model.Unavailable(); err != nil {
			return nil, fmt.Errorf("%s=%s: %w", seeded.sdkVar, seeded.spec.SDK, err)
		}
		for _, l := range model.Licences() {
			if !slices.Contains(accepted, l) {
				terms, _ := localai.FindTerms(l)
				return nil, fmt.Errorf("%s=%s with model %s needs %s=%s: listing it there accepts the model's licence terms (%s)",
					seeded.sdkVar, seeded.spec.SDK, seeded.model, EnvLocalAILicences, l, terms.URL)
			}
		}
	}
	return accepted, nil
}

func localModelIDs(job localai.Job) []string {
	var ids []string
	for _, m := range localai.Models {
		if m.Job == job {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

// missingAddress refuses an SDK that needs an address and has no default one,
// in both modes, the way a missing key is refused: the row would otherwise be
// seeded pointing nowhere.
func missingAddress(sdkVar, sdk, urlVar, baseURL string) error {
	if aiprovider.RequiresBaseURL(sdk) && aiprovider.NormalizeBaseURL(sdk, baseURL) == "" {
		return fmt.Errorf("%s=%q needs %s; it has no default address", sdkVar, sdk, urlVar)
	}
	return nil
}

// parseWebSearch reads the optional web-search provider. Unset means no web
// call is served -- Ask AI offers no web tools, and research declares them and
// refuses -- which is the pre-flag behaviour and a working state.
func parseWebSearch() (aiprovider.ProviderSpec, error) {
	sdk := strings.TrimSpace(os.Getenv(EnvWebSearchSDK))
	key := strings.TrimSpace(os.Getenv(EnvWebSearchAPIKey))
	baseURL := strings.TrimSpace(os.Getenv(EnvWebSearchBaseURL))

	if sdk == "" {
		if key != "" || baseURL != "" {
			// The same half-written intention parseOCR refuses. There is nothing
			// to fold this into: no other provider can search the web.
			return aiprovider.ProviderSpec{}, fmt.Errorf(
				"%s or %s is set without %s; name the web-search provider's SDK (one of %s), or leave them both unset to run without web search",
				EnvWebSearchAPIKey, EnvWebSearchBaseURL, EnvWebSearchSDK,
				strings.Join(aiprovider.WebSearchSDKs(), ", "))
		}
		return aiprovider.ProviderSpec{}, nil
	}
	if !aiprovider.CanWebSearch(sdk) {
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q cannot search the web (want one of %s)",
			EnvWebSearchSDK, sdk, strings.Join(aiprovider.WebSearchSDKs(), ", "))
	}
	if key == "" {
		return aiprovider.ProviderSpec{}, fmt.Errorf(
			"%s=%q needs %s", EnvWebSearchSDK, sdk, EnvWebSearchAPIKey)
	}

	return aiprovider.ProviderSpec{
		SDK:     sdk,
		APIKey:  key,
		BaseURL: aiprovider.NormalizeBaseURL(sdk, baseURL),
	}, nil
}

// validateManaged refuses what a managed instance cannot serve and cannot be
// repaired out of.
func (e AIEnv) validateManaged() error {
	if !e.Providers.LLM.Configured() {
		return fmt.Errorf("%s=1 requires %s; a managed instance has no setup wizard to supply one",
			EnvManaged, EnvAIAPIKey)
	}
	if e.Providers.LLM.Model == "" {
		return fmt.Errorf("%s=1 requires %s", EnvManaged, EnvAIModel)
	}
	return nil
}

// Defaults is the Config an install starts from, and the fallback when the
// settings record cannot be read, so it must never return something unusable.
func (e AIEnv) Defaults() Config {
	return Config{
		OCRModel:                      e.Providers.OCRModel(),
		ExtractModel:                  e.Providers.LLM.Model,
		ResearchModel:                 e.Providers.LLM.ResearchModel,
		EmbeddingModel:                e.Providers.LLM.EmbeddingModel,
		OCRTimeout:                    e.OCRTimeout,
		OCRPageMode:                   OCRPageModeAuto,
		DeepSearchLanguages:           e.DeepSearchLanguages,
		OpenAITimeout:                 e.AITimeout,
		WorkerCronExpr:                WorkerCronFromEnv(),
		WorkerTimeout:                 e.WorkerTimeout,
		WorkerMaxRetries:              e.WorkerMaxRetries,
		ExtractionPromptVer:           e.ExtractionPromptVer,
		NearDuplicateDetectionEnabled: e.NearDuplicateEnabled,
		NearDuplicateThreshold:        e.NearDuplicateThreshold,
		AlwaysRequireReview:           true,
	}
}
