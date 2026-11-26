package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
	log "github.com/sirupsen/logrus"

	mcpModels "github.com/dennydu0621/aegis-mcp/internal/mcp/models"
	"github.com/dennydu0621/aegis-mcp/internal/utils"
)

type Agent struct {
	llm           *LLMClient
	mcp           *MCPGateway
	MaxIterations int
}

func NewAgent(llm *LLMClient, mcp *MCPGateway, maxIterations int) *Agent {
	return &Agent{
		llm:           llm,
		mcp:           mcp,
		MaxIterations: maxIterations,
	}
}

func (a *Agent) Investigate(
	ctx context.Context,
	alert string,
) (*mcpModels.IncidentAssessment, error) {
	tools, err := a.mcp.GetTools(ctx)
	if err != nil {
		return nil, err
	}

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(systemPrompt),
		openai.UserMessage(
			fmt.Sprintf(
				"Investigate this alert:\n\n%s",
				alert,
			),
		),
	}

	for iteration := 0; iteration < a.MaxIterations; iteration++ {
		log.Infof("===== Agent iteration %d =====", iteration+1)
		response, err := a.llm.Chat(ctx, messages, tools)
		if err != nil {
			return nil, err
		}

		if len(response.ToolCalls) == 0 {
			log.Infof("[AGENT] final response: %s", response.Content)

			assessment, err := parseAssessment(response.Content)
			if err != nil {
				return nil, fmt.Errorf(
					"invalid final assessment: %w",
					err,
				)
			}

			return assessment, nil
		}

		messages = append(messages, response.ToParam())

		for _, call := range response.ToolCalls {
			log.Infof(
				"[AGENT -> MCP] %s %s",
				call.Function.Name,
				call.Function.Arguments,
			)

			toolCtx, cancel := context.WithTimeout(ctx, 10*time.Second)

			result, err := a.mcp.CallTool(
				toolCtx,
				call.Function.Name,
				call.Function.Arguments,
			)

			cancel()

			if err != nil {
				result = fmt.Sprintf(`{"error":%q}`, err.Error())
			}

			result = truncateToolResult(result, 6000)

			log.Infof("[MCP -> AGENT] %s", result)

			messages = append(
				messages,
				openai.ToolMessage(result, call.ID),
			)
		}
	}

	return nil, fmt.Errorf(
		"agent exceeded maximum investigation iterations: %d",
		a.MaxIterations,
	)
}

func truncateToolResult(value string, max int) string {
	if len(value) <= max {
		return value
	}

	return value[:max] + "\n...[tool result truncated]"
}

func parseAssessment(value string) (*mcpModels.IncidentAssessment, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "```json")
	value = strings.TrimPrefix(value, "```")
	value = strings.TrimSuffix(value, "```")
	value = strings.TrimSpace(value)

	var assessment mcpModels.IncidentAssessment

	if err := json.Unmarshal([]byte(value), &assessment); err != nil {
		return nil, err
	}
	if assessment.Confidence < 0 || assessment.Confidence > 1 {
		return nil, fmt.Errorf("invalid assessment: %s", value)
	}
	if utils.HasEmptyStringField(assessment) {
		return nil, fmt.Errorf("invalid assessment: %s", value)
	}
	return &assessment, nil
}
