package infra

import (
	"context"
	"fmt"

	"github.com/dennydu0621/aegis-mcp/internal/mcp/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	log "github.com/sirupsen/logrus"
)

func (m *MCPServer) listPods(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input models.PodListInput,
) (*mcp.CallToolResult, models.PodList, error) {

	pods, err := m.kube.ListPods(input.Namespace)

	if err != nil {
		log.Errorf("Failed to list pods in namespace %q: %v", input.Namespace, err)
		return nil, models.PodList{}, fmt.Errorf(
			"list pods in namespace %q: %w",
			input.Namespace,
			err,
		)
	}
	listPodOutput := models.ToPodList(pods)
	return nil, listPodOutput, nil
}

func (m *MCPServer) getPod(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input models.PodInfoInput,
) (*mcp.CallToolResult, models.PodInfo, error) {

	pod, err := m.kube.GetPod(input.Name, input.Namespace)

	if err != nil {
		return nil, models.PodInfo{}, fmt.Errorf(
			"get pod %s/%s: %w",
			input.Namespace,
			input.Name,
			err,
		)
	}

	return nil, models.ToPodInfo(pod), nil
}

func (m *MCPServer) getPodStatus(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input models.PodInfoInput,
) (*mcp.CallToolResult, models.PodStatus, error) {

	pod, err := m.kube.GetPod(input.Name, input.Namespace)

	if err != nil {
		return nil, models.PodStatus{}, fmt.Errorf(
			"get pod %s/%s: %w",
			input.Namespace,
			input.Name,
			err,
		)
	}

	return nil, models.ToPodStatus(pod), nil
}
