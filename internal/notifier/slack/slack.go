package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/dennydu0621/aegis-mcp/internal/notifier/models"
)

type SlackNotifier struct {
	webhookURL string
	client     *http.Client
}

func NewSlackNotifier(webhookURL string) *SlackNotifier {
	if webhookURL == "" {
		return nil
	}

	return &SlackNotifier{
		webhookURL: webhookURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *SlackNotifier) SendInvestigationResult(
	ctx context.Context,
	assessment *models.AssessmentSummary,
) error {
	text := fmt.Sprintf(
		"*Aegis Incident Investigation*\n"+
			"*Severity:* %s\n"+
			"*Status:* %s\n"+
			"*Summary:* %s\n"+
			"*Root Cause:* %s\n"+
			"*Evidence:* %v\n",

		assessment.Severity,
		assessment.Status,
		assessment.Summary,
		assessment.RootCause,
		assessment.Evidence,
	)

	data, err := json.Marshal(map[string]string{
		"text":       text,
		"username":   "AI SRE",
		"icon_emoji": ":ghost:",
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		s.webhookURL,
		bytes.NewReader(data),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)

		return fmt.Errorf(
			"slack returned HTTP %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	return nil
}
