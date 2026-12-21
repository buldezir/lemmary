package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/openai/openai-go/v3/option"
)

// envelopeErrorBody exists because the SDK parses only an {"error": …}
// envelope, and Mistral answers at the top level: without it Message and Param
// stay empty, Error() ends at the status line, and no refusal is recognised.
func envelopeErrorBody(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	resp, err := next(req)
	if err != nil || resp == nil || resp.Body == nil || resp.StatusCode < http.StatusBadRequest {
		return resp, err
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, err
	}
	if wrapped, ok := envelopedError(body); ok {
		body = wrapped
		resp.ContentLength = int64(len(body))
		resp.Header.Del("Content-Length")
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}

func envelopedError(body []byte) ([]byte, bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return nil, false
	}
	if _, ok := fields["error"]; ok {
		return nil, false
	}
	var detail string
	if json.Unmarshal(fields["detail"], &detail) == nil && strings.TrimSpace(detail) != "" {
		return nil, false
	}
	var message string
	if json.Unmarshal(fields["message"], &message) != nil {
		source := fields["message"]
		if source == nil {
			source = body
		}
		message = validationMessage(source)
		flat, err := json.Marshal(message)
		if err != nil {
			return nil, false
		}
		fields["message"] = flat
		if body, err = json.Marshal(fields); err != nil {
			return nil, false
		}
	}
	if strings.TrimSpace(message) == "" {
		return nil, false
	}
	wrapped, err := json.Marshal(map[string]json.RawMessage{"error": body})
	return wrapped, err == nil
}

// validationMessage exists because Mistral's 422 for a malformed body is a
// validation list, {"detail":[{"loc":["body","messages"],"msg":…}]}, at the top
// level or under message, where the SDK reads only a string. It flattens that
// to "body.messages: …" so the refusal can be read at all.
func validationMessage(raw json.RawMessage) string {
	var validation struct {
		Detail []struct {
			Loc []any  `json:"loc"`
			Msg string `json:"msg"`
		} `json:"detail"`
	}
	if json.Unmarshal(raw, &validation) != nil {
		return ""
	}
	var lines []string
	for _, item := range validation.Detail {
		loc := make([]string, 0, len(item.Loc))
		for _, part := range item.Loc {
			loc = append(loc, fmt.Sprint(part))
		}
		line := strings.TrimSpace(strings.Join(loc, ".") + ": " + strings.TrimSpace(item.Msg))
		if line = strings.Trim(line, ": "); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "; ")
}
