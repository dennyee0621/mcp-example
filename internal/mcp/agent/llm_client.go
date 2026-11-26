package agent

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"

	log "github.com/sirupsen/logrus"
)

type LLMClient struct {
	client openai.Client
	model  string
}

func NewLLMClient(
	baseURL string,
	model string,
	apiKey string,
) *LLMClient {
	opts := []option.RequestOption{
		option.WithBaseURL(baseURL),
	}

	if apiKey != "" {
		opts = append(opts, option.WithAPIKey(apiKey))
	}

	client := openai.NewClient(opts...)

	return &LLMClient{
		client: client,
		model:  model,
	}
}

func (c *LLMClient) Chat(
	ctx context.Context,
	messages []openai.ChatCompletionMessageParamUnion,
	tools []openai.ChatCompletionToolUnionParam,
) (*openai.ChatCompletionMessage, error) {
	resp, err := c.client.Chat.Completions.New(
		ctx,
		openai.ChatCompletionNewParams{
			Model:               shared.ChatModel(c.model),
			Messages:            messages,
			Tools:               tools,
			MaxCompletionTokens: openai.Int(512),
			Temperature:         openai.Float(0.1),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("LLM returned no choices")
	}

	log.Infof(
		"[LLM Token] prompt=%d completion=%d total=%d\n",
		resp.Usage.PromptTokens,
		resp.Usage.CompletionTokens,
		resp.Usage.TotalTokens,
	)

	return &resp.Choices[0].Message, nil
}
