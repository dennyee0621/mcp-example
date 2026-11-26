package alert

import (
	"reflect"
	"testing"

	m "github.com/dennydu0621/aegis-mcp/internal/mcp/models"
)

func TestToAssessmentSummary(t *testing.T) {
	a := &m.IncidentAssessment{Status: "critical", Severity: "critical", Summary: "offline", RootCause: "crash", Impact: "errors", Evidence: []string{"pod failed"}}
	got := ToAssessmentSummary(a)
	if got.Status != a.Status || got.Severity != a.Severity || got.Summary != a.Summary || got.RootCause != a.RootCause || !reflect.DeepEqual(got.Evidence, a.Evidence) {
		t.Fatalf("summary=%#v", got)
	}
}

func TestCrashLoopHandlerRegistered(t *testing.T) {
	if _, ok := AlertHandlers["KubePodCrashLooping"].(*KubePodCrashLoopingHandler); !ok {
		t.Fatal("crash loop handler not registered")
	}
}
