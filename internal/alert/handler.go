package alert

import (
	"context"

	alertModels "github.com/dennydu0621/aegis-mcp/internal/alert/models"
	aegisAgent "github.com/dennydu0621/aegis-mcp/internal/mcp/agent"
	mcpModels "github.com/dennydu0621/aegis-mcp/internal/mcp/models"
	"github.com/dennydu0621/aegis-mcp/internal/notifier"
	notifierModels "github.com/dennydu0621/aegis-mcp/internal/notifier/models"
)

var (
	AlertHandlers = map[string]AlertHandler{}
)

type AlertHandler interface {
	Handle(ctx context.Context, alert *alertModels.AlertmanagerAlert) error
	New(agent *aegisAgent.Agent, notifier notifier.Notifier) AlertHandler
}

func ToAssessmentSummary(assessment *mcpModels.IncidentAssessment) *notifierModels.AssessmentSummary {
	return &notifierModels.AssessmentSummary{
		Status:    assessment.Status,
		Severity:  assessment.Severity,
		Summary:   assessment.Summary,
		RootCause: assessment.RootCause,
		Evidence:  assessment.Evidence,
	}
}
