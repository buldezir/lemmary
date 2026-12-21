package ai

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEnvelopedError(t *testing.T) {
	t.Parallel()
	wrapped, ok := envelopedError([]byte(mistralTemperatureRefusal))
	if !ok || !strings.HasPrefix(string(wrapped), `{"error":{"object":"error","message":"temperature is controlled`) {
		t.Fatalf("mistral body = %s, %v", wrapped, ok)
	}
	wrapped, ok = envelopedError([]byte(mistralValidationRefusal))
	var validation struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
	}
	if !ok || json.Unmarshal(wrapped, &validation) != nil {
		t.Fatalf("mistral validation body = %s, %v", wrapped, ok)
	}
	if validation.Error.Message != "body.temperature: Extra inputs are not permitted" || validation.Error.Type != "invalid_request_error" {
		t.Fatalf("mistral validation error = %+v", validation.Error)
	}
	wrapped, ok = envelopedError([]byte(mistralBodyRefusal))
	if !ok || json.Unmarshal(wrapped, &validation) != nil || validation.Error.Message != "body.messages: Field required" {
		t.Fatalf("mistral top-level validation body = %s, %v", wrapped, ok)
	}
	for name, body := range map[string]string{
		"already enveloped":  `{"error":{"message":"bad"}}`,
		"string error":       `{"error":"bad"}`,
		"detail only":        `{"detail":"The usage limit has been reached"}`,
		"detail and message": `{"detail":"The usage limit has been reached","message":"Bad Request"}`,
		"message not string": `{"object":"error","message":{"reason":"field required"},"type":"invalid_request_error"}`,
		"empty validation":   `{"object":"error","message":{"detail":[]}}`,
		"empty top-level":    `{"detail":[]}`,
		"no message":         `{"object":"error","type":"invalid_request_error"}`,
		"numeric message":    `{"message":42}`,
		"blank message":      `{"message":"  "}`,
		"not json":           `upstream connect error`,
		"array":              `[{"message":"bad"}]`,
	} {
		if got, ok := envelopedError([]byte(body)); ok {
			t.Errorf("%s: wrapped as %s", name, got)
		}
	}
}
