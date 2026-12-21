package ai

import (
	"errors"
	"net/http"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
	"lemmary/backend/internal/aiprovider"
)

func CompletionTemperature(model string, value float64) param.Opt[float64] {
	if !aiprovider.AllowsCustomTemperature(model) {
		return param.Opt[float64]{}
	}
	return openai.Float(value)
}

func omitRefusedTemperature(baseURL string, params *openai.ChatCompletionNewParams) {
	if params.Temperature.Valid() && needsNoTemperature(baseURL, string(params.Model)) {
		params.Temperature = param.Opt[float64]{}
	}
}

func isUnsupportedTemperatureError(err error) bool {
	if err == nil {
		return false
	}
	if apiErr, ok := errors.AsType[*openai.Error](err); ok {
		if apiErr.StatusCode != http.StatusBadRequest && apiErr.StatusCode != http.StatusUnprocessableEntity {
			return false
		}
		if strings.EqualFold(strings.TrimSpace(apiErr.Param), "temperature") {
			return true
		}
		if strings.Contains(strings.ToLower(apiErr.Message), "temperature") {
			return true
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "temperature") &&
		(strings.Contains(msg, "does not support") || strings.Contains(msg, "unsupported"))
}

// isUnsupportedResponseFormatError recognises a provider refusing JSON mode.
// Providers word it differently; the parameter name is the common thread.
func isUnsupportedResponseFormatError(err error) bool {
	if err == nil {
		return false
	}
	if apiErr, ok := errors.AsType[*openai.Error](err); ok {
		if strings.EqualFold(strings.TrimSpace(apiErr.Param), "response_format") {
			return true
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "response_format") || strings.Contains(msg, "json_object")
}
