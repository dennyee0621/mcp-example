package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

	aegisAgent "github.com/dennydu0621/aegis-mcp/internal/mcp/agent"
	"github.com/dennydu0621/aegis-mcp/internal/notifier"
)

type Config struct {
	Port string
}

type API struct {
	cfg      *Config
	agent    *aegisAgent.Agent
	notifier notifier.Notifier
}

func NewAPI(
	cfg *Config,
	agent *aegisAgent.Agent,
	notifier notifier.Notifier,
) *API {
	return &API{
		cfg:      cfg,
		agent:    agent,
		notifier: notifier,
	}
}

func (a *API) Run() error {
	router := gin.Default()
	a.RegisterRoutes(router)

	server := &http.Server{
		Addr:              a.cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// SIGINT: Ctrl+C
	// SIGTERM: Kubernetes pod termination
	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 1)

	go func() {
		log.Infof("API server listening on %s", a.cfg.Port)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}

		serverErr <- nil
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			return err
		}

	case <-signalCtx.Done():
		log.Info("shutdown signal received")
	}

	// Stop receiving additional SIGINT/SIGTERM through signalCtx.
	stop()

	// Give existing HTTP requests time to complete.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	log.Info("shutting down API server")

	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}

	log.Info("API server stopped gracefully")

	return nil
}

func (a *API) RegisterRoutes(router *gin.Engine) {
	router.GET("/health", a.HealthCheck)
	router.POST("/alerts", a.HandleAlertAPI)
}

func (a *API) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
