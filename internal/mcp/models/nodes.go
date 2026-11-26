package models

import (
	corev1 "k8s.io/api/core/v1"
)

type NodeInfoInput struct {
	Name string `json:"name"`
}

type NodeInfo struct {
	Name string `json:"name"`

	InternalIP string `json:"internalIp"`
	Hostname   string `json:"hostname"`

	OS               string `json:"os"`
	OSImage          string `json:"osImage"`
	Architecture     string `json:"architecture"`
	KernelVersion    string `json:"kernelVersion"`
	ContainerRuntime string `json:"containerRuntime"`
	KubeletVersion   string `json:"kubeletVersion"`

	CPUCapacity       string `json:"cpuCapacity"`
	CPUAllocatable    string `json:"cpuAllocatable"`
	MemoryCapacity    string `json:"memoryCapacity"`
	MemoryAllocatable string `json:"memoryAllocatable"`

	PodCapacity    string `json:"podCapacity"`
	PodAllocatable string `json:"podAllocatable"`

	GPUCapacity    string `json:"gpuCapacity,omitempty"`
	GPUAllocatable string `json:"gpuAllocatable,omitempty"`

	Conditions []NodeCondition `json:"conditions,omitempty"`
	Taints     []NodeTaint     `json:"taints,omitempty"`

	// You may want to remove this later because NFD can generate
	// hundreds of labels and waste LLM context.
	Labels map[string]string `json:"labels,omitempty"`

	Status NodeStatus `json:"nodeStatus"`
}

type NodeCondition struct {
	Type               string `json:"type"`
	Status             string `json:"status"`
	Reason             string `json:"reason,omitempty"`
	Message            string `json:"message,omitempty"`
	LastTransitionTime string `json:"lastTransitionTime,omitempty"`
}

type NodeTaint struct {
	Key    string `json:"key"`
	Value  string `json:"value,omitempty"`
	Effect string `json:"effect"`
}

type NodeSummary struct {
	Name string `json:"name"`

	Status NodeStatus `json:"nodeStatus"`

	CPUCapacity    string `json:"cpuCapacity"`
	MemoryCapacity string `json:"memoryCapacity"`

	GPUCapacity    string `json:"gpuCapacity,omitempty"`
	GPUAllocatable string `json:"gpuAllocatable,omitempty"`
}

type NodeStatus struct {
	Ready              bool   `json:"ready"`
	Unschedulable      bool   `json:"unschedulable"`
	MemoryPressure     bool   `json:"memoryPressure"`
	DiskPressure       bool   `json:"diskPressure"`
	PIDPressure        bool   `json:"pidPressure"`
	NetworkUnavailable bool   `json:"networkUnavailable"`
	HealthStatus       string `json:"healthStatus"`
}

type ListNodesOutput struct {
	Nodes []NodeSummary `json:"nodes"`
}

func ToNodeStatus(node *corev1.Node) NodeStatus {
	nodeStatus := NodeStatus{
		Ready:         false,
		Unschedulable: node.Spec.Unschedulable,
	}

	for _, condition := range node.Status.Conditions {
		applyConditionToStatus(&nodeStatus, condition)
	}
	calculateNodeHealthStatus(nodeStatus)
	return nodeStatus
}
func ToNodeSummary(node *corev1.Node) NodeSummary {
	summary := NodeSummary{
		Name:           node.Name,
		CPUCapacity:    node.Status.Capacity.Cpu().String(),
		MemoryCapacity: node.Status.Capacity.Memory().String(),
		Status:         ToNodeStatus(node),
	}

	if gpu, ok := node.Status.Capacity["nvidia.com/gpu"]; ok {
		summary.GPUCapacity = gpu.String()
	}

	if gpu, ok := node.Status.Allocatable["nvidia.com/gpu"]; ok {
		summary.GPUAllocatable = gpu.String()
	}

	return summary
}

func ToNodeInfo(node *corev1.Node) NodeInfo {
	result := NodeInfo{
		Name: node.Name,

		OS:               node.Status.NodeInfo.OperatingSystem,
		OSImage:          node.Status.NodeInfo.OSImage,
		Architecture:     node.Status.NodeInfo.Architecture,
		KernelVersion:    node.Status.NodeInfo.KernelVersion,
		ContainerRuntime: node.Status.NodeInfo.ContainerRuntimeVersion,
		KubeletVersion:   node.Status.NodeInfo.KubeletVersion,

		CPUCapacity:       node.Status.Capacity.Cpu().String(),
		CPUAllocatable:    node.Status.Allocatable.Cpu().String(),
		MemoryCapacity:    node.Status.Capacity.Memory().String(),
		MemoryAllocatable: node.Status.Allocatable.Memory().String(),

		PodCapacity:    node.Status.Capacity.Pods().String(),
		PodAllocatable: node.Status.Allocatable.Pods().String(),

		Labels: node.Labels,
		Status: ToNodeStatus(node),
	}

	// GPU
	if gpu, ok := node.Status.Capacity["nvidia.com/gpu"]; ok {
		result.GPUCapacity = gpu.String()
	}

	if gpu, ok := node.Status.Allocatable["nvidia.com/gpu"]; ok {
		result.GPUAllocatable = gpu.String()
	}

	// Addresses
	for _, address := range node.Status.Addresses {
		switch address.Type {
		case corev1.NodeInternalIP:
			result.InternalIP = address.Address

		case corev1.NodeHostName:
			result.Hostname = address.Address
		}
	}

	// Taints
	for _, taint := range node.Spec.Taints {
		result.Taints = append(
			result.Taints,
			NodeTaint{
				Key:    taint.Key,
				Value:  taint.Value,
				Effect: string(taint.Effect),
			},
		)
	}

	return result
}

func applyConditionToStatus(
	status *NodeStatus,
	condition corev1.NodeCondition,
) {
	active := condition.Status == corev1.ConditionTrue

	switch condition.Type {
	case corev1.NodeReady:
		status.Ready = active

	case corev1.NodeMemoryPressure:
		status.MemoryPressure = active

	case corev1.NodeDiskPressure:
		status.DiskPressure = active

	case corev1.NodePIDPressure:
		status.PIDPressure = active

	case corev1.NodeNetworkUnavailable:
		status.NetworkUnavailable = active
	}
}

func calculateNodeHealthStatus(
	nodeStatus NodeStatus,
) string {
	switch {
	case !nodeStatus.Ready:
		return "not_ready"

	case nodeStatus.MemoryPressure:
		return "memory_pressure"

	case nodeStatus.DiskPressure:
		return "disk_pressure"

	case nodeStatus.PIDPressure:
		return "pid_pressure"

	case nodeStatus.NetworkUnavailable:
		return "network_unavailable"

	default:
		return "healthy"
	}
}
