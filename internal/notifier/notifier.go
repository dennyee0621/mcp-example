package notifier

import (
	"context"

	"github.com/dennydu0621/aegis-mcp/internal/notifier/models"
)

type Notifier interface {
	SendInvestigationResult(ctx context.Context, result *models.AssessmentSummary) error
}
