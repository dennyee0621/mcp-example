package infra

import (
	"context"

	"github.com/dennydu0621/aegis-mcp/internal/mcp/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	log "github.com/sirupsen/logrus"
)

func (m *MCPServer) listNodes(ctx context.Context,
	req *mcp.CallToolRequest,
	input models.ClusterInfoInput,
) (*mcp.CallToolResult, models.ListNodesOutput, error) {
	log.Infof("Query Node list")
	nodes, err := m.kube.ListNodes()
	if err != nil {
		log.Errorf("Failed to list nodes: %v", err)
		return nil, models.ListNodesOutput{}, err
	}

	var nodeSummaries []models.NodeSummary
	for _, node := range nodes {
		nodeSummaries = append(nodeSummaries, models.ToNodeSummary(&node))
	}

	return nil, models.ListNodesOutput{Nodes: nodeSummaries}, nil
}

func (m *MCPServer) getNode(ctx context.Context,
	req *mcp.CallToolRequest,
	input models.NodeInfoInput,
) (*mcp.CallToolResult, models.NodeInfo, error) {
	log.Infof("Query Node info: %s", input.Name)
	node, err := m.kube.GetNode(input.Name)
	if err != nil {
		log.Errorf("Failed to get node info for %s: %v", input.Name, err)
		return nil, models.NodeInfo{}, err
	}

	result := models.ToNodeInfo(node)
	return nil, result, nil
}

func (m *MCPServer) getNodeStatus(ctx context.Context,
	req *mcp.CallToolRequest,
	input models.NodeInfoInput,
) (*mcp.CallToolResult, models.NodeStatus, error) {
	log.Infof("Query Node status: %s", input.Name)
	node, err := m.kube.GetNode(input.Name)
	if err != nil {
		log.Errorf("Failed to get node status for %s: %v", input.Name, err)
		return nil, models.NodeStatus{}, err
	}

	result := models.ToNodeStatus(node)
	return nil, result, nil
}
