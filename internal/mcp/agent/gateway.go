package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/openai/openai-go/v3"
	log "github.com/sirupsen/logrus"
)

type MCPGateway struct {
	session *mcp.ClientSession
}

func NewMCPGateway(ctx context.Context, endpoint string) (*MCPGateway, error) {
	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "aegis-agent",
			Version: "0.1.0",
		},
		nil,
	)

	transport := &mcp.StreamableClientTransport{
		Endpoint:             endpoint,
		DisableStandaloneSSE: true,
	}

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect MCP server %s: %w", endpoint, err)
	}
	log.Infof("connecting MCP server: %s", endpoint)
	return &MCPGateway{session: session}, nil
}

func (m *MCPGateway) Close() error {
	return m.session.Close()
}

func (m *MCPGateway) GetTools(
	ctx context.Context,
) ([]openai.ChatCompletionToolUnionParam, error) {
	var result []openai.ChatCompletionToolUnionParam

	for tool, err := range m.session.Tools(ctx, nil) {
		if err != nil {
			return nil, fmt.Errorf("list MCP tools: %w", err)
		}

		parameters, err := toOpenAIParameters(tool.InputSchema)
		if err != nil {
			return nil, fmt.Errorf(
				"convert input schema for tool %s: %w",
				tool.Name,
				err,
			)
		}

		result = append(
			result,
			openai.ChatCompletionFunctionTool(
				openai.FunctionDefinitionParam{
					Name:        tool.Name,
					Description: openai.String(tool.Description),
					Parameters:  parameters,
				},
			),
		)
	}

	return result, nil
}

func toOpenAIParameters(schema any) (openai.FunctionParameters, error) {
	if schema == nil {
		return openai.FunctionParameters{
			"type":       "object",
			"properties": map[string]any{},
		}, nil
	}

	raw, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}

	var parameters openai.FunctionParameters
	if err := json.Unmarshal(raw, &parameters); err != nil {
		return nil, err
	}

	if parameters == nil {
		parameters = openai.FunctionParameters{
			"type":       "object",
			"properties": map[string]any{},
		}
	}

	return parameters, nil
}

func (m *MCPGateway) CallTool(
	ctx context.Context,
	name string,
	argumentsJSON string,
) (string, error) {
	args := map[string]any{}

	if argumentsJSON != "" {
		if err := json.Unmarshal([]byte(argumentsJSON), &args); err != nil {
			return "", fmt.Errorf(
				"invalid arguments for tool %s: %w",
				name,
				err,
			)
		}
	}

	result, err := m.session.CallTool(
		ctx,
		&mcp.CallToolParams{
			Name:      name,
			Arguments: args,
		},
	)
	if err != nil {
		return "", fmt.Errorf("call MCP tool %s: %w", name, err)
	}

	raw, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("marshal MCP result: %w", err)
	}

	return string(raw), nil
}

func (m *MCPGateway) ShowTools(ctx context.Context) error {
	tools, err := m.GetTools(ctx)
	if err != nil {
		return fmt.Errorf("failed to get MCP tools: %v", err)
	}
	log.Infof("discovered %d MCP tools", len(tools))
	for _, tool := range tools {
		log.Infof("MCP tool: %s", tool.GetFunction().Name)
	}

	return nil
}
