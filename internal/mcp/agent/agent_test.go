package agent

import (
	"strings"
	"testing"
)

func TestParseAssessment(t *testing.T) {
	raw := `{"status":"degraded","severity":"warning","summary":"app unavailable","rootCause":"crash","impact":"requests fail","evidence":["pod crashes"],"confidence":0.8,"notify":true}`
	for _, input := range []string{raw, "  " + raw + "  ", "```json\n" + raw + "\n```", "```\n" + raw + "\n```"} {
		got, err := parseAssessment(input)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != "degraded" || !got.Notify || got.Confidence != 0.8 || len(got.Evidence) != 1 {
			t.Errorf("assessment = %#v", got)
		}
	}
}

func TestParseAssessmentRejectsInvalid(t *testing.T) {
	for _, input := range []string{"not json", `{"notify":"yes"}`, "null", "{}", `{"status":"invented","confidence":2}`} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseAssessment(input); err == nil {
				t.Error("accepted invalid assessment")
			}
		})
	}
}

func TestTruncateToolResult(t *testing.T) {
	for _, input := range []string{"", "abc", "abcd"} {
		got := truncateToolResult(input, 3)
		if len(input) <= 3 && got != input {
			t.Errorf("changed short input %q", input)
		}
		if len(input) > 3 && (!strings.HasPrefix(got, "abc") || !strings.Contains(got, "truncated")) {
			t.Errorf("missing prefix or marker: %q", got)
		}
	}
}

func TestToOpenAIParameters(t *testing.T) {
	for _, schema := range []any{nil, map[string]any{"type": "object", "properties": map[string]any{}}} {
		got, err := toOpenAIParameters(schema)
		if err != nil || got["type"] != "object" {
			t.Fatalf("parameters=%v error=%v", got, err)
		}
	}
	if _, err := toOpenAIParameters(make(chan int)); err == nil {
		t.Error("accepted unserializable schema")
	}
}
