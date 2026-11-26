package agent

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type llmTransport func(*http.Request) (*http.Response, error)

func (f llmTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func fakeLLM(t *testing.T, reply func(int, []json.RawMessage) string) *LLMClient {
	t.Helper()
	calls := 0
	transport := llmTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		var body struct {
			Model    string            `json:"model"`
			Messages []json.RawMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.Model != "test-model" || len(body.Messages) == 0 {
			t.Errorf("request=%+v", body)
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(reply(calls, body.Messages)))}, nil
	})
	return &LLMClient{model: "test-model", client: openai.NewClient(option.WithBaseURL("https://example.invalid/v1/"), option.WithAPIKey("test"), option.WithMaxRetries(0), option.WithHTTPClient(&http.Client{Transport: transport}))}
}

func TestChat(t *testing.T) {
	c := fakeLLM(t, func(int, []json.RawMessage) string {
		return `{"choices":[{"message":{"role":"assistant","content":"hello"}}]}`
	})
	got, err := c.Chat(context.Background(), []openai.ChatCompletionMessageParamUnion{openai.UserMessage("hi")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "hello" {
		t.Errorf("content=%q", got.Content)
	}
}

func TestChatNoChoices(t *testing.T) {
	c := fakeLLM(t, func(int, []json.RawMessage) string { return `{"choices":[]}` })
	if _, err := c.Chat(context.Background(), []openai.ChatCompletionMessageParamUnion{openai.UserMessage("hi")}, nil); err == nil {
		t.Error("accepted missing choices")
	}
}

func TestInvestigationToolLoop(t *testing.T) {
	c := fakeLLM(t, func(call int, messages []json.RawMessage) string {
		if call == 1 {
			return `{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"call-1","type":"function","function":{"name":"echo","arguments":"{\"value\":\"evidence\"}"}}]}}]}`
		}
		if len(messages) != 4 {
			t.Errorf("messages = %d, want system, user, assistant, tool", len(messages))
		} else {
			var tool struct {
				Role    string `json:"role"`
				ID      string `json:"tool_call_id"`
				Content string `json:"content"`
			}
			if err := json.Unmarshal(messages[3], &tool); err != nil {
				t.Fatal(err)
			}
			if tool.Role != "tool" || tool.ID != "call-1" || !strings.Contains(tool.Content, "evidence") {
				t.Errorf("tool response not forwarded: %+v", tool)
			}
		}
		return `{"choices":[{"message":{"role":"assistant","content":"{\"status\":\"healthy\",\"severity\":\"info\",\"summary\":\"verified\",\"rootCause\":\"none\",\"impact\":\"none\",\"evidence\":[\"evidence\"],\"confidence\":1,\"notify\":false}"}}]}`
	})
	a := NewAgent(c, testGateway(t), 2)
	got, err := a.Investigate(context.Background(), "test alert")
	if err != nil {
		t.Fatal(err)
	}
	if got.Summary != "verified" {
		t.Errorf("assessment=%+v", got)
	}
}

func TestInvestigationIterationLimit(t *testing.T) {
	a := NewAgent(nil, testGateway(t), 0)
	if _, err := a.Investigate(context.Background(), "test"); err == nil || !strings.Contains(err.Error(), "maximum") {
		t.Errorf("error=%v", err)
	}
}

func TestInvestigationExhaustsIterations(t *testing.T) {
	calls := 0
	c := fakeLLM(t, func(_ int, _ []json.RawMessage) string {
		calls++
		return `{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"call-1","type":"function","function":{"name":"echo","arguments":"{}"}}]}}]}`
	})
	got, err := NewAgent(c, testGateway(t), 2).Investigate(t.Context(), "alert")
	if got != nil || err == nil || !strings.Contains(err.Error(), "maximum investigation iterations: 2") {
		t.Fatalf("assessment=%v error=%v", got, err)
	}
	if calls != 2 {
		t.Errorf("LLM calls=%d, want 2", calls)
	}
}

func TestInvestigationInvalidFinalResponse(t *testing.T) {
	c := fakeLLM(t, func(int, []json.RawMessage) string {
		return `{"choices":[{"message":{"role":"assistant","content":"not JSON"}}]}`
	})
	got, err := NewAgent(c, testGateway(t), 1).Investigate(t.Context(), "alert")
	if got != nil || err == nil || !strings.Contains(err.Error(), "invalid final assessment") {
		t.Fatalf("assessment=%v error=%v", got, err)
	}
}
