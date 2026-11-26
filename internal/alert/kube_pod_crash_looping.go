package alert

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dennydu0621/aegis-mcp/internal/notifier"
	log "github.com/sirupsen/logrus"

	alertModels "github.com/dennydu0621/aegis-mcp/internal/alert/models"
	aegisAgent "github.com/dennydu0621/aegis-mcp/internal/mcp/agent"
)

func init() {
	AlertHandlers["KubePodCrashLooping"] = &KubePodCrashLoopingHandler{}
	AlertHandlers["PodNotReady"] = &KubePodCrashLoopingHandler{}
	AlertHandlers["PodCrashLooping"] = &KubePodCrashLoopingHandler{}

}

type KubePodCrashLoopingHandler struct {
	agent    *aegisAgent.Agent
	notifier notifier.Notifier
}

func (h KubePodCrashLoopingHandler) New(agent *aegisAgent.Agent, notifier notifier.Notifier) AlertHandler {
	return &KubePodCrashLoopingHandler{
		agent:    agent,
		notifier: notifier,
	}
}

func (h *KubePodCrashLoopingHandler) Handle(ctx context.Context, alert *alertModels.AlertmanagerAlert) error {

	formattedAlert := alertModels.ToKubePodCrashLoopingAlert(alert)

	log.Infof(
		"starting investigation alert=%s namespace=%s pod=%s container=%s reason=%s description=%s summary=%s",
		formattedAlert.AlertName,
		formattedAlert.Namespace,
		formattedAlert.Pod,
		formattedAlert.Container,
		formattedAlert.Reason,
		formattedAlert.Description,
		formattedAlert.Summary,
	)

	alertJSON, err := json.MarshalIndent(formattedAlert, "", "  ")
	if err != nil {
		return fmt.Errorf(
			"failed to marshal alert: %w",
			err,
		)
	}

	assessment, err := h.agent.Investigate(ctx, string(alertJSON))
	if err != nil {
		return fmt.Errorf(
			"investigation failed: %w",
			err,
		)
	}

	data, _ := json.MarshalIndent(assessment, "", "  ")
	log.Infof(
		"investigation complete:\n%s",
		string(data),
	)
	log.Infof("assessment.Notify: %t", assessment.Notify)
	if assessment.Notify {
		err := h.notifier.SendInvestigationResult(ctx, ToAssessmentSummary(assessment))
		if err != nil {
			log.Printf("notification failed: %v", err)
		}
		log.Infof(
			"slack notification sent",
		)
	}

	return nil
}
