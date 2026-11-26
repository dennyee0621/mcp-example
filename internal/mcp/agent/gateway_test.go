package agent

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func testGateway(t *testing.T) *MCPGateway {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "echo", Description: "Echo input"}, func(ctx context.Context, r *mcp.CallToolRequest, input struct {
		Value string `json:"value"`
	}) (*mcp.CallToolResult, struct {
		Value string `json:"value"`
	}, error) {
		return nil, input, nil
	})
	st, ct := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := &MCPGateway{session: cs}
	t.Cleanup(func() { g.Close() })
	return g
}

func TestGatewayTools(t *testing.T) {
	g := testGateway(t)
	tools, err := g.GetTools(context.Background())
	if err != nil || len(tools) != 1 {
		t.Fatalf("tools=%v error=%v", tools, err)
	}
	if tools[0].GetFunction().Name != "echo" {
		t.Fatalf("tool=%v", tools[0])
	}
	raw, err := g.CallTool(context.Background(), "echo", `{"value":"hello"}`)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		StructuredContent struct {
			Value string `json:"value"`
		} `json:"structuredContent"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatal(err)
	}
	if result.StructuredContent.Value != "hello" {
		t.Fatalf("result=%s", raw)
	}
	if _, err := g.CallTool(context.Background(), "echo", "{"); err == nil {
		t.Error("accepted malformed arguments")
	}
}

func TestGatewayCanceledContext(t *testing.T) {
	g := testGateway(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := g.GetTools(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("GetTools error=%v, want cancellation", err)
	}
	if _, err := g.CallTool(ctx, "echo", `{}`); !errors.Is(err, context.Canceled) {
		t.Errorf("CallTool error=%v, want cancellation", err)
	}
}
