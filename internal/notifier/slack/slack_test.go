package slack

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/dennydu0621/aegis-mcp/internal/notifier/models"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSendInvestigationResult(t *testing.T) {
	assessment := &models.AssessmentSummary{Severity: "critical", Status: "degraded", Summary: "offline", RootCause: "crash", Evidence: []string{"evidence1", "evidence2"}}
	n := NewSlackNotifier("https://example.invalid/webhook")
	n.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected request: %s %v", r.Method, r.Header)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		want := "*Aegis Incident Investigation*\n*Severity:* critical\n*Status:* degraded\n*Summary:* offline\n*Root Cause:* crash\n*Impact:* requests fail\n"
		if body["text"] != want {
			t.Errorf("message = %q, want %q", body["text"], want)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}, nil
	})
	if err := n.SendInvestigationResult(context.Background(), assessment); err != nil {
		t.Fatal(err)
	}
}

func TestTransportError(t *testing.T) {
	want := errors.New("network unavailable")
	n := NewSlackNotifier("https://example.invalid/webhook")
	n.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, want })
	if err := n.SendInvestigationResult(context.Background(), &models.AssessmentSummary{}); !errors.Is(err, want) {
		t.Errorf("error=%v", err)
	}
}

func TestCancellationPropagates(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	n := NewSlackNotifier("https://example.invalid/webhook")
	n.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if !errors.Is(r.Context().Err(), context.Canceled) {
			t.Error("request context was not canceled")
		}
		return nil, r.Context().Err()
	})
	if err := n.SendInvestigationResult(ctx, &models.AssessmentSummary{}); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestWebhookHTTPResponses(t *testing.T) {
	for _, code := range []int{200, 204, 299, 300, 400, 429, 500} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
					t.Errorf("unexpected request: %s %v", r.Method, r.Header)
				}
				w.WriteHeader(code)
				if code != 204 {
					_, _ = io.WriteString(w, "webhook response")
				}
			}))
			defer server.Close()
			err := NewSlackNotifier(server.URL).SendInvestigationResult(t.Context(), &models.AssessmentSummary{})
			if code < 300 {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), strconv.Itoa(code)) || !strings.Contains(err.Error(), "webhook response") {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestInvalidWebhookURL(t *testing.T) {
	n := NewSlackNotifier("://invalid")
	if err := n.SendInvestigationResult(t.Context(), &models.AssessmentSummary{}); err == nil {
		t.Fatal("accepted invalid webhook URL")
	}
}
