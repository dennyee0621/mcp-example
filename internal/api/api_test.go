package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	handlers "github.com/dennydu0621/aegis-mcp/internal/alert"
	models "github.com/dennydu0621/aegis-mcp/internal/alert/models"
	"github.com/dennydu0621/aegis-mcp/internal/mcp/agent"
	"github.com/dennydu0621/aegis-mcp/internal/notifier"
	"github.com/gin-gonic/gin"
)

type recordingHandler struct{ calls chan string }

func (h *recordingHandler) New(*agent.Agent, notifier.Notifier) handlers.AlertHandler { return h }

func (h *recordingHandler) Handle(ctx context.Context, a *models.AlertmanagerAlert) error {
	h.calls <- a.Fingerprint
	return nil
}

func TestRoutes(t *testing.T) {
	a := NewAPI(&Config{}, nil, nil)
	router := gin.New()
	a.RegisterRoutes(router)
	for _, tc := range []struct {
		method, path, body string
		code               int
	}{{"GET", "/health", "", 200}, {"POST", "/alerts", "{", 400}, {"POST", "/alerts", `{"alerts":[]}`, 200}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Errorf("%s: status=%d want=%d", tc.path, w.Code, tc.code)
		}
	}
}

func TestDispatchFiringAlert(t *testing.T) {
	h := &recordingHandler{calls: make(chan string, 2)}
	const name = "test-dispatch"
	handlers.AlertHandlers[name] = h
	t.Cleanup(func() { delete(handlers.AlertHandlers, name) })
	a := NewAPI(&Config{}, nil, nil)
	router := gin.New()
	a.RegisterRoutes(router)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/alerts", strings.NewReader(`{"alerts":[{"status":"firing","labels":{"alertname":"test-dispatch"},"fingerprint":"first"}]}`)))
	if w.Code != 200 {
		t.Fatalf("status=%d", w.Code)
	}
	select {
	case got := <-h.calls:
		if got != "first" {
			t.Errorf("fingerprint=%q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("alert was not dispatched")
	}
}

// Blocking the handler proves acknowledgement does not wait for investigation.
func TestAcknowledgesWhileInvestigationRuns(t *testing.T) {
	h := &blockingHandler{started: make(chan context.Context, 2), release: make(chan struct{}), finished: make(chan struct{}, 2)}
	const name = "test-blocking"
	handlers.AlertHandlers[name] = h
	defer delete(handlers.AlertHandlers, name)
	defer func() {
		close(h.release)
		select {
		case <-h.finished:
		case <-time.After(3 * time.Second):
			t.Error("handler did not finish")
		}
	}()
	a := NewAPI(&Config{}, nil, nil)
	router := gin.New()
	a.RegisterRoutes(router)
	response := make(chan int, 1)
	go func() {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/alerts", strings.NewReader(`{"alerts":[{"status":"firing","labels":{"alertname":"test-blocking"}}]}`)))
		response <- w.Code
	}()
	select {
	case code := <-response:
		if code != http.StatusOK {
			t.Errorf("status=%d", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("acknowledgement blocked on investigation")
	}
	select {
	case ctx := <-h.started:
		if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) <= 0 {
			t.Error("investigation needs a live bounded context")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("investigation did not start")
	}
}

type blockingHandler struct {
	started  chan context.Context
	release  chan struct{}
	finished chan struct{}
}

func (h *blockingHandler) New(*agent.Agent, notifier.Notifier) handlers.AlertHandler { return h }
func (h *blockingHandler) Handle(ctx context.Context, _ *models.AlertmanagerAlert) error {
	h.started <- ctx
	select {
	case <-h.release:
	case <-ctx.Done():
	}
	h.finished <- struct{}{}
	return nil
}
