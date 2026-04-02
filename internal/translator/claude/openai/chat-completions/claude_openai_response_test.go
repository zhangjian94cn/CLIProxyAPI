package chat_completions

import (
	"context"
	"testing"

	"github.com/tidwall/gjson"
)

func TestConvertClaudeResponseToOpenAI_StreamUsageIncludesCachedTokens(t *testing.T) {
	ctx := context.Background()
	var param any

	out := ConvertClaudeResponseToOpenAI(
		ctx,
		"claude-opus-4-6",
		nil,
		nil,
		[]byte(`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"input_tokens":13,"output_tokens":4,"cache_read_input_tokens":22000,"cache_creation_input_tokens":31}}`),
		&param,
	)
	if len(out) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(out))
	}

	if gotPromptTokens := gjson.GetBytes(out[0], "usage.prompt_tokens").Int(); gotPromptTokens != 22044 {
		t.Fatalf("expected prompt_tokens %d, got %d", 22044, gotPromptTokens)
	}
	if gotCompletionTokens := gjson.GetBytes(out[0], "usage.completion_tokens").Int(); gotCompletionTokens != 4 {
		t.Fatalf("expected completion_tokens %d, got %d", 4, gotCompletionTokens)
	}
	if gotTotalTokens := gjson.GetBytes(out[0], "usage.total_tokens").Int(); gotTotalTokens != 22048 {
		t.Fatalf("expected total_tokens %d, got %d", 22048, gotTotalTokens)
	}
	if gotCachedTokens := gjson.GetBytes(out[0], "usage.prompt_tokens_details.cached_tokens").Int(); gotCachedTokens != 22000 {
		t.Fatalf("expected cached_tokens %d, got %d", 22000, gotCachedTokens)
	}
}

func TestConvertClaudeResponseToOpenAINonStream_UsageIncludesCachedTokens(t *testing.T) {
	rawJSON := []byte("data: {\"type\":\"message_start\",\"message\":{\"id\":\"msg_123\",\"model\":\"claude-opus-4-6\"}}\n" +
		"data: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"input_tokens\":13,\"output_tokens\":4,\"cache_read_input_tokens\":22000,\"cache_creation_input_tokens\":31}}\n")

	out := ConvertClaudeResponseToOpenAINonStream(context.Background(), "", nil, nil, rawJSON, nil)

	if gotPromptTokens := gjson.GetBytes(out, "usage.prompt_tokens").Int(); gotPromptTokens != 22044 {
		t.Fatalf("expected prompt_tokens %d, got %d", 22044, gotPromptTokens)
	}
	if gotCompletionTokens := gjson.GetBytes(out, "usage.completion_tokens").Int(); gotCompletionTokens != 4 {
		t.Fatalf("expected completion_tokens %d, got %d", 4, gotCompletionTokens)
	}
	if gotTotalTokens := gjson.GetBytes(out, "usage.total_tokens").Int(); gotTotalTokens != 22048 {
		t.Fatalf("expected total_tokens %d, got %d", 22048, gotTotalTokens)
	}
	if gotCachedTokens := gjson.GetBytes(out, "usage.prompt_tokens_details.cached_tokens").Int(); gotCachedTokens != 22000 {
		t.Fatalf("expected cached_tokens %d, got %d", 22000, gotCachedTokens)
	}
}

func TestConvertClaudeResponseToOpenAINonStream_PlainMessageJSON(t *testing.T) {
	rawJSON := []byte(`{
		"id":"msg_plain_123",
		"type":"message",
		"role":"assistant",
		"model":"glm-5",
		"content":[
			{"type":"thinking","thinking":"considering"},
			{"type":"text","text":"OK"},
			{"type":"tool_use","id":"tool_1","name":"lookup","input":{"q":"hi"}}
		],
		"stop_reason":"tool_use",
		"usage":{"input_tokens":8,"output_tokens":2}
	}`)

	out := ConvertClaudeResponseToOpenAINonStream(context.Background(), "mydamoxing/glm-5", nil, nil, rawJSON, nil)

	if got := gjson.GetBytes(out, "id").String(); got != "msg_plain_123" {
		t.Fatalf("id = %q, want %q", got, "msg_plain_123")
	}
	if got := gjson.GetBytes(out, "model").String(); got != "glm-5" {
		t.Fatalf("model = %q, want %q", got, "glm-5")
	}
	if got := gjson.GetBytes(out, "choices.0.message.content").String(); got != "OK" {
		t.Fatalf("message.content = %q, want %q", got, "OK")
	}
	if got := gjson.GetBytes(out, "choices.0.message.reasoning").String(); got != "considering" {
		t.Fatalf("message.reasoning = %q, want %q", got, "considering")
	}
	if got := gjson.GetBytes(out, "choices.0.finish_reason").String(); got != "tool_calls" {
		t.Fatalf("finish_reason = %q, want %q", got, "tool_calls")
	}
	if got := gjson.GetBytes(out, "choices.0.message.tool_calls.0.function.name").String(); got != "lookup" {
		t.Fatalf("tool_calls[0].function.name = %q, want %q", got, "lookup")
	}
	if got := gjson.GetBytes(out, "choices.0.message.tool_calls.0.function.arguments").String(); got != `{"q":"hi"}` {
		t.Fatalf("tool_calls[0].function.arguments = %q, want %q", got, `{"q":"hi"}`)
	}
	if got := gjson.GetBytes(out, "usage.prompt_tokens").Int(); got != 8 {
		t.Fatalf("usage.prompt_tokens = %d, want %d", got, 8)
	}
	if got := gjson.GetBytes(out, "usage.completion_tokens").Int(); got != 2 {
		t.Fatalf("usage.completion_tokens = %d, want %d", got, 2)
	}
}
