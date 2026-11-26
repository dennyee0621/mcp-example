package infra

import (
	"fmt"

	"github.com/dennydu0621/aegis-mcp/internal/kube"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type MCPServer struct {
	kube *kube.KubeClient
}

func NewMCPServer() (*mcp.Server, error) {

	kubeClient, err := kube.NewKubeClient()
	if err != nil {
		return nil, fmt.Errorf("create Kubernetes client: %v", err)
	}

	mcpServer := &MCPServer{
		kube: kubeClient,
	}
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "aegis-infra",
			Version: "0.1.0",
		},
		nil,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_node_info",
			Description: "Get information about a specific Kubernetes node.",
		},
		mcpServer.getNode,
	)
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "list_nodes",
			Description: "List all nodes in the Kubernetes cluster.",
		},
		mcpServer.listNodes,
	)
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_node_status",
			Description: "Get the status of a specific Kubernetes node.",
		},
		mcpServer.getNodeStatus,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "list_pods",
			Description: "List pods in a Kubernetes namespace.",
		},
		mcpServer.listPods,
	)
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_pod_status",
			Description: "Get the status of a specific Kubernetes pod.",
		},
		mcpServer.getPodStatus,
	)
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_pod",
			Description: "Get information about a specific Kubernetes pod.",
		},
		mcpServer.getPod,
	)
	return server, nil
}
