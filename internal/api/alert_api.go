package api

import (
	"context"

	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

	alertHandler "github.com/dennydu0621/aegis-mcp/internal/alert"
	alertModels "github.com/dennydu0621/aegis-mcp/internal/alert/models"
)

// Only return errors when the request body is invalid. Otherwise, return 200 OK to acknowledge the alert.
// Since Alertmanager will retry sending the alert if it receives a non-200 response, we don't want to trigger retries for valid alerts that are being processed asynchronously.
// If the error is due to a failure in processing the investigation by the angent, we tend to log the error and continue processing other alerts, but we don't return an error to Alertmanager.
func (a *API) HandleAlertAPI(c *gin.Context) {

	var reqBody alertModels.AlertmanagerReqBody

	if err := c.ShouldBindJSON(&reqBody); err != nil {
		log.Errorf("failed to bind request data for HandleAlertAPI: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to bind request data"})
		return
	}

	log.Infof(
		"received Alertmanager webhook status=%s alerts=%d",
		reqBody.Status,
		len(reqBody.Alerts),
	)
	// Process each alert in the request body asynchronously.
	for _, alert := range reqBody.Alerts {
		if alert.Status != "firing" {
			continue
		}

		go a.investigateAlert(&alert)
	}

}

func (a *API) investigateAlert(alert *alertModels.AlertmanagerAlert) {
	var err error

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	handler, exists := alertHandler.AlertHandlers[alert.Labels["alertname"]]
	if !exists {
		log.Infof("no handler found for alert=%s", alert.Labels["alertname"])
		return
	}
	handler = handler.New(a.agent, a.notifier)

	err = handler.Handle(ctx, alert)

	if err != nil {
		log.Errorf(
			"failed to handle alert=%s: %v",
			alert.Labels["alertname"],
			err,
		)
	}
}
