package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dennydu0621/aegis-mcp/internal/api"
	"github.com/dennydu0621/aegis-mcp/internal/mcp/agent"
	"github.com/dennydu0621/aegis-mcp/internal/notifier/slack"
	envCfg "github.com/sethvargo/go-envconfig"
	log "github.com/sirupsen/logrus"
)

type Config struct {
	MCPURL        string `env:"MCP_URL"`
	LLMBaseURL    string `env:"LLM_BASE_URL"`
	LLMModel      string `env:"LLM_MODEL"`
	LLMAPIKey     string `env:"LLM_API_KEY"`
	HTTPAddr      string `env:"HTTP_ADDR"`
	MaxIterations int    `env:"MAX_ITERATIONS,default=20"`
	SlackWebhook  string `env:"SLACK_WEBHOOK_URL"`
}

func main() {
	var cfg Config
	if err := envCfg.Process(context.Background(), &cfg); err != nil {
		log.Fatalf("failed to process config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mcpGateway, err := agent.NewMCPGateway(ctx, cfg.MCPURL)
	if err != nil {
		log.Fatalf("failed to create MCP gateway: %v", err)
	}
	defer mcpGateway.Close()

	err = mcpGateway.ShowTools(ctx)
	if err != nil {
		log.Fatalf("failed to show MCP tools: %v", err)
	}

	llmClient := agent.NewLLMClient(
		cfg.LLMBaseURL,
		cfg.LLMModel,
		cfg.LLMAPIKey,
	)

	aegisAgent := agent.NewAgent(
		llmClient,
		mcpGateway,
		cfg.MaxIterations,
	)
	slack := slack.NewSlackNotifier(cfg.SlackWebhook)

	apiServer := api.NewAPI(
		&api.Config{
			Port: cfg.HTTPAddr,
		},
		aegisAgent,
		slack,
	)

	if err := apiServer.Run(); err != nil {
		log.Fatalf("API server failed: %v", err)
	}

}
