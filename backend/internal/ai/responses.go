package ai

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"
	"github.com/openai/openai-go/v3/shared/constant"
	"lemmary/backend/internal/aiprovider"
)

// Some models are served only by the Responses API: OpenAI's gpt-5 family
// refuses function tools alongside its server-side reasoning_effort on
// /chat/completions, and OpenCode routes a quarter of its catalogue there
// outright. The request stays chat-completions-shaped everywhere and is
// translated here and back, so no call site changes.

func CompleteViaResponses(
	ctx context.Context,
	client openai.Client,
	logger *slog.Logger,
	sdk, baseURL string,
	params openai.ChatCompletionNewParams,
	extra ...any,
) (*openai.ChatCompletion, error) {
	if logger == nil {
		logger = slog.Default()
	}
	req, err := responsesParamsFrom(params)
	if err != nil {
		return nil, err
	}
	aiprovider.LogRequest(
		logger,
		sdk,
		http.MethodPost,
		aiprovider.ResponsesURL(baseURL),
		string(params.Model),
		append(extra, "api", "responses")...,
	)
	resp, err := client.Responses.New(ctx, req)
	if err != nil {
		return nil, err
	}
	if err := responseFailure(resp); err != nil {
		return nil, err
	}
	return chatCompletionFrom(resp), nil
}

func (c *OpenAIClient) completeViaResponses(ctx context.Context, params openai.ChatCompletionNewParams, extra ...any) (*openai.ChatCompletion, error) {
	resp, err := CompleteViaResponses(ctx, c.client, c.logger, c.sdk, c.baseURL, params, extra...)
	if params.Temperature.Valid() && isUnsupportedTemperatureError(err) {
		c.logger.Warn("model rejected temperature; retrying with API default",
			"model", params.Model,
			slog.Any("error", err),
		)
		params.Temperature = param.Opt[float64]{}
		resp, err = CompleteViaResponses(ctx, c.client, c.logger, c.sdk, c.baseURL, params, append(extra, "retry", "omit_temperature")...)
		if err == nil {
			rememberNoTemperature(c.baseURL, string(params.Model))
		}
	}
	if err == nil {
		logUsage(c.logger, string(params.Model), usageOf(resp), extra...)
	}
	return resp, err
}

// responseFailure turns a generation the provider gave up on into an error.
// The Responses API reports that in the body with a 200, so left alone it would
// reach the caller as an empty answer.
func responseFailure(resp *responses.Response) error {
	if resp == nil {
		return fmt.Errorf("responses: no response")
	}
	switch resp.Status {
	// Empty covers gateways that do not report a status at all.
	case "", "completed", "incomplete", "in_progress":
		return nil
	}
	if msg := strings.TrimSpace(resp.Error.Message); msg != "" {
		return fmt.Errorf("responses: %s: %s", resp.Status, msg)
	}
	return fmt.Errorf("responses: %s", resp.Status)
}

// completeStreamingViaResponses: text deltas arrive as
// response.output_text.delta events, usage on the final response.completed.
func (c *OpenAIClient) completeStreamingViaResponses(
	ctx context.Context,
	params openai.ChatCompletionNewParams,
	onDelta func(string),
	extra ...any,
) (string, Usage, error) {
	req, err := responsesParamsFrom(params)
	if err != nil {
		return "", Usage{}, err
	}
	aiprovider.LogRequest(
		c.logger,
		c.sdk,
		http.MethodPost,
		aiprovider.ResponsesURL(c.baseURL),
		string(params.Model),
		append(extra, "stream", true, "api", "responses")...,
	)

	stream := c.client.Responses.NewStreaming(ctx, req)
	defer stream.Close()

	var b strings.Builder
	var usage Usage
	// A stream can fail in-band. ssestream raises an event as an error only
	// when it carries a nested "error" object, and a Responses error event puts
	// its code and message at the top level, so an exploded generation would
	// otherwise look like a short but successful answer.
	var failed error
	for stream.Next() {
		event := stream.Current()
		switch event.Type {
		case "response.output_text.delta":
			delta := event.Delta
			if delta == "" {
				continue
			}
			b.WriteString(delta)
			if onDelta != nil {
				onDelta(delta)
			}
		case "response.completed", "response.incomplete":
			usage = usageFromResponses(event.Response.Usage)
		case "response.failed":
			usage = usageFromResponses(event.Response.Usage)
			failed = responseFailure(&event.Response)
		case "error":
			failed = fmt.Errorf("responses stream: %s", streamEventMessage(event))
		}
	}
	if err = stream.Err(); err == nil {
		err = failed
	}
	if err == nil {
		logUsage(c.logger, string(params.Model), usage, append(extra, "stream", true, "api", "responses")...)
	}
	return b.String(), usage, err
}

func streamEventMessage(event responses.ResponseStreamEventUnion) string {
	if msg := strings.TrimSpace(event.Message); msg != "" {
		return msg
	}
	if code := strings.TrimSpace(event.Code); code != "" {
		return code
	}
	return "the provider ended the stream with an error"
}

// responsesParamsFrom carries across only the fields this codebase actually
// sends; a field nobody sets cannot silently mistranslate.
func responsesParamsFrom(params openai.ChatCompletionNewParams) (responses.ResponseNewParams, error) {
	input, err := responsesInputFrom(params.Messages)
	if err != nil {
		return responses.ResponseNewParams{}, err
	}
	req := responses.ResponseNewParams{
		Model: shared.ResponsesModel(params.Model),
		Input: responses.ResponseNewParamsInputUnion{OfInputItemList: input},
		// The archive replays the whole thread every round, so a stored copy is a
		// copy we did not ask for.
		Store: openai.Bool(false),
		// The same grouping key /chat/completions carries. A gpt-5 model that
		// was moved here by a refusal is still the same conversation, and would
		// otherwise lose the cache on the way across.
		PromptCacheKey: params.PromptCacheKey,
	}
	if params.Temperature.Valid() {
		req.Temperature = params.Temperature
	}
	if params.MaxTokens.Valid() {
		req.MaxOutputTokens = params.MaxTokens
	}
	if params.ResponseFormat.OfJSONObject != nil {
		req.Text = responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigUnionParam{
				OfJSONObject: &shared.ResponseFormatJSONObjectParam{},
			},
		}
	}
	for _, tool := range params.Tools {
		def := tool.GetFunction()
		if def == nil {
			continue
		}
		fn := responses.FunctionToolParam{
			Name:       def.Name,
			Parameters: map[string]any(def.Parameters),
			// The archive's schemas are hand-written guidance rather than
			// contracts, and strict mode rejects several of them outright.
			Strict: openai.Bool(false),
		}
		if def.Description.Valid() {
			fn.Description = def.Description
		}
		req.Tools = append(req.Tools, responses.ToolUnionParam{OfFunction: &fn})
	}
	if choice := params.ToolChoice.OfAuto.Or(""); choice != "" {
		req.ToolChoice = responses.ResponseNewParamsToolChoiceUnion{
			OfToolChoiceMode: param.NewOpt(responses.ToolChoiceOptions(choice)),
		}
	}
	return req, nil
}

// responsesInputFrom turns the chat message list into Responses input items.
// The two shapes disagree about tool calls: chat carries them on the assistant
// message and answers with a tool-role message, Responses makes each one a
// free-standing item.
func responsesInputFrom(messages []openai.ChatCompletionMessageParamUnion) (responses.ResponseInputParam, error) {
	input := make(responses.ResponseInputParam, 0, len(messages))
	for _, msg := range messages {
		switch {
		case msg.OfSystem != nil:
			input = append(input, responses.ResponseInputItemParamOfMessage(
				msg.OfSystem.Content.OfString.Or(""), responses.EasyInputMessageRoleSystem))
		case msg.OfDeveloper != nil:
			input = append(input, responses.ResponseInputItemParamOfMessage(
				msg.OfDeveloper.Content.OfString.Or(""), responses.EasyInputMessageRoleDeveloper))
		case msg.OfUser != nil:
			item, err := responsesUserItem(*msg.OfUser)
			if err != nil {
				return nil, err
			}
			input = append(input, item)
		case msg.OfAssistant != nil:
			if text := msg.OfAssistant.Content.OfString.Or(""); text != "" {
				input = append(input, responses.ResponseInputItemParamOfMessage(
					text, responses.EasyInputMessageRoleAssistant))
			}
			for _, call := range msg.OfAssistant.ToolCalls {
				fn := call.OfFunction
				if fn == nil {
					continue
				}
				input = append(input, responses.ResponseInputItemParamOfFunctionCall(
					fn.Function.Arguments, fn.ID, fn.Function.Name))
			}
		case msg.OfTool != nil:
			// The helper stopped taking the call id in v3, and an output that
			// carries none correlates to nothing.
			output := responses.ResponseInputItemParamOfFunctionCallOutput(
				msg.OfTool.Content.OfString.Or(""))
			output.OfFunctionCallOutput.CallID = openai.String(msg.OfTool.ToolCallID)
			input = append(input, output)
		default:
			return nil, fmt.Errorf("responses: unsupported message shape")
		}
	}
	return input, nil
}

func responsesUserItem(msg openai.ChatCompletionUserMessageParam) (responses.ResponseInputItemUnionParam, error) {
	if msg.Content.OfString.Valid() {
		return responses.ResponseInputItemParamOfMessage(
			msg.Content.OfString.Value, responses.EasyInputMessageRoleUser), nil
	}
	content := make(responses.ResponseInputMessageContentListParam, 0, len(msg.Content.OfArrayOfContentParts))
	for _, part := range msg.Content.OfArrayOfContentParts {
		switch {
		case part.OfText != nil:
			content = append(content, responses.ResponseInputContentParamOfInputText(part.OfText.Text))
		case part.OfImageURL != nil:
			image := responses.ResponseInputImageParam{
				ImageURL: openai.String(part.OfImageURL.ImageURL.URL),
				Detail:   responses.ResponseInputImageDetail(part.OfImageURL.ImageURL.Detail),
			}
			if image.Detail == "" {
				image.Detail = responses.ResponseInputImageDetailAuto
			}
			content = append(content, responses.ResponseInputContentUnionParam{OfInputImage: &image})
		case part.OfFile != nil:
			file := responses.ResponseInputFileParam{
				FileData: part.OfFile.File.FileData,
				FileID:   part.OfFile.File.FileID,
				Filename: part.OfFile.File.Filename,
			}
			content = append(content, responses.ResponseInputContentUnionParam{OfInputFile: &file})
		default:
			return responses.ResponseInputItemUnionParam{}, fmt.Errorf("responses: unsupported user content part")
		}
	}
	return responses.ResponseInputItemParamOfInputMessage(content, string(responses.EasyInputMessageRoleUser)), nil
}

// chatCompletionFrom folds a Response back into the one-choice chat completion
// the call sites read. Reasoning items are dropped: replaying them would mean
// threading provider-specific state through every caller.
func chatCompletionFrom(resp *responses.Response) *openai.ChatCompletion {
	if resp == nil {
		return nil
	}
	var text strings.Builder
	var calls []openai.ChatCompletionMessageToolCallUnion
	for _, item := range resp.Output {
		switch item.Type {
		case "message":
			for _, part := range item.Content {
				if part.Type == "output_text" {
					text.WriteString(part.Text)
				}
			}
		case "function_call":
			calls = append(calls, openai.ChatCompletionMessageToolCallUnion{
				ID:   item.CallID,
				Type: "function",
				Function: openai.ChatCompletionMessageFunctionToolCallFunction{
					Name:      item.Name,
					Arguments: item.Arguments.OfString,
				},
			})
		}
	}

	finish := "stop"
	if len(calls) > 0 {
		finish = "tool_calls"
	} else if resp.Status == "incomplete" {
		// The only incomplete reason that maps onto a chat finish_reason; the
		// callers treat anything else as a plain stop anyway.
		finish = "length"
	}

	return &openai.ChatCompletion{
		ID:    resp.ID,
		Model: resp.Model,
		Choices: []openai.ChatCompletionChoice{{
			Index:        0,
			FinishReason: finish,
			Message: openai.ChatCompletionMessage{
				Role:      constant.ValueOf[constant.Assistant](),
				Content:   text.String(),
				ToolCalls: calls,
			},
		}},
		Usage: openai.CompletionUsage{
			PromptTokens:     resp.Usage.InputTokens,
			CompletionTokens: resp.Usage.OutputTokens,
			TotalTokens:      resp.Usage.TotalTokens,
			PromptTokensDetails: openai.CompletionUsagePromptTokensDetails{
				CachedTokens: resp.Usage.InputTokensDetails.CachedTokens,
			},
		},
	}
}

func usageFromResponses(u responses.ResponseUsage) Usage {
	return Usage{
		Prompt:     int(u.InputTokens),
		Completion: int(u.OutputTokens),
		Cached:     int(u.InputTokensDetails.CachedTokens),
	}
}
