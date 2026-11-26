package models

import (
	corev1 "k8s.io/api/core/v1"
)

type PodListInput struct {
	Namespace string `json:"namespace"`
}

type PodInfoInput struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

type PodStatusInput struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

type PodInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`

	NodeName string `json:"nodeName,omitempty"`

	PodIP  string `json:"podIp,omitempty"`
	HostIP string `json:"hostIp,omitempty"`

	ServiceAccount    string `json:"serviceAccount,omitempty"`
	PriorityClassName string `json:"priorityClassName,omitempty"`
	RestartPolicy     string `json:"restartPolicy,omitempty"`

	StartTime string `json:"startTime,omitempty"`

	Containers []PodContainerInfo `json:"containers,omitempty"`

	Conditions []PodCondition `json:"conditions,omitempty"`

	Labels map[string]string `json:"labels,omitempty"`

	Status PodStatus `json:"podStatus"`
}

type PodSummary struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`

	NodeName string `json:"nodeName,omitempty"`
	PodIP    string `json:"podIp,omitempty"`

	Status PodStatus `json:"podStatus"`
}

type PodStatus struct {
	Phase string `json:"phase"`

	Ready           bool `json:"ready"`
	Initialized     bool `json:"initialized"`
	ContainersReady bool `json:"containersReady"`
	PodScheduled    bool `json:"podScheduled"`

	RestartCount int32 `json:"restartCount"`

	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`

	HealthStatus string `json:"healthStatus"`

	Containers []PodContainerStatus `json:"containers,omitempty"`
}

type PodCondition struct {
	Type               string `json:"type"`
	Status             string `json:"status"`
	Reason             string `json:"reason,omitempty"`
	Message            string `json:"message,omitempty"`
	LastTransitionTime string `json:"lastTransitionTime,omitempty"`
}

type PodContainerInfo struct {
	Name  string `json:"name"`
	Image string `json:"image"`

	CPURequest    string `json:"cpuRequest,omitempty"`
	CPULimit      string `json:"cpuLimit,omitempty"`
	MemoryRequest string `json:"memoryRequest,omitempty"`
	MemoryLimit   string `json:"memoryLimit,omitempty"`

	Status PodContainerStatus `json:"status"`
}

type PodContainerStatus struct {
	Name string `json:"name"`

	Ready   bool `json:"ready"`
	Started bool `json:"started"`

	RestartCount int32 `json:"restartCount"`

	State string `json:"state"`

	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`

	ExitCode *int32 `json:"exitCode,omitempty"`
}

type PodList struct {
	Pods []PodSummary `json:"pods"`
}

func ToPodStatus(
	pod *corev1.Pod,
) PodStatus {
	podStatus := PodStatus{
		Phase:        string(pod.Status.Phase),
		Reason:       pod.Status.Reason,
		Message:      pod.Status.Message,
		Containers:   make([]PodContainerStatus, 0),
		RestartCount: 0,
	}

	for _, condition := range pod.Status.Conditions {
		applyPodConditionToStatus(
			&podStatus,
			condition,
		)
	}

	for _, container := range pod.Status.ContainerStatuses {
		status := ToPodContainerStatus(container)

		podStatus.RestartCount += container.RestartCount

		podStatus.Containers = append(
			podStatus.Containers,
			status,
		)
	}

	podStatus.HealthStatus =
		calculatePodHealthStatus(
			pod,
			podStatus,
		)

	return podStatus
}
func ToPodList(
	pods []corev1.Pod,
) PodList {
	result := PodList{
		Pods: make([]PodSummary, 0, len(pods)),
	}

	for _, pod := range pods {
		result.Pods = append(
			result.Pods,
			ToPodSummary(&pod),
		)
	}

	return result
}
func ToPodSummary(
	pod *corev1.Pod,
) PodSummary {
	return PodSummary{
		Name:      pod.Name,
		Namespace: pod.Namespace,

		NodeName: pod.Spec.NodeName,
		PodIP:    pod.Status.PodIP,

		Status: ToPodStatus(pod),
	}
}

func ToPodInfo(
	pod *corev1.Pod,
) PodInfo {
	result := PodInfo{
		Name:      pod.Name,
		Namespace: pod.Namespace,

		NodeName: pod.Spec.NodeName,

		PodIP:  pod.Status.PodIP,
		HostIP: pod.Status.HostIP,

		ServiceAccount:    pod.Spec.ServiceAccountName,
		PriorityClassName: pod.Spec.PriorityClassName,
		RestartPolicy:     string(pod.Spec.RestartPolicy),

		Labels: pod.Labels,

		Status: ToPodStatus(pod),

		Containers: make(
			[]PodContainerInfo,
			0,
			len(pod.Spec.Containers),
		),

		Conditions: make(
			[]PodCondition,
			0,
			len(pod.Status.Conditions),
		),
	}

	if pod.Status.StartTime != nil {
		result.StartTime =
			pod.Status.StartTime.String()
	}

	// Container runtime status lookup
	containerStatusMap :=
		make(map[string]corev1.ContainerStatus)

	for _, status := range pod.Status.ContainerStatuses {

		containerStatusMap[status.Name] = status
	}

	// Containers
	for _, container := range pod.Spec.Containers {

		containerInfo := PodContainerInfo{
			Name:  container.Name,
			Image: container.Image,
		}

		if request :=
			container.Resources.Requests.Cpu(); request != nil {

			containerInfo.CPURequest =
				request.String()
		}

		if limit :=
			container.Resources.Limits.Cpu(); limit != nil {

			containerInfo.CPULimit =
				limit.String()
		}

		if request :=
			container.Resources.Requests.Memory(); request != nil {

			containerInfo.MemoryRequest =
				request.String()
		}

		if limit :=
			container.Resources.Limits.Memory(); limit != nil {

			containerInfo.MemoryLimit =
				limit.String()
		}

		if status, ok :=
			containerStatusMap[container.Name]; ok {

			containerInfo.Status =
				ToPodContainerStatus(status)
		}

		result.Containers = append(
			result.Containers,
			containerInfo,
		)
	}

	// Raw Kubernetes conditions
	for _, condition := range pod.Status.Conditions {

		result.Conditions = append(
			result.Conditions,
			PodCondition{
				Type: string(
					condition.Type,
				),

				Status: string(
					condition.Status,
				),

				Reason: condition.Reason,

				Message: condition.Message,

				LastTransitionTime: condition.
					LastTransitionTime.
					String(),
			},
		)
	}

	return result
}

func ToPodContainerStatus(
	container corev1.ContainerStatus,
) PodContainerStatus {
	result := PodContainerStatus{
		Name: container.Name,

		Ready: container.Ready,

		Started: container.Started != nil &&
			*container.Started,

		RestartCount: container.RestartCount,
	}

	switch {

	case container.State.Running != nil:
		result.State = "running"

	case container.State.Waiting != nil:
		result.State = "waiting"

		result.Reason =
			container.State.Waiting.Reason

		result.Message =
			container.State.Waiting.Message

	case container.State.Terminated != nil:
		result.State = "terminated"

		result.Reason =
			container.State.Terminated.Reason

		result.Message =
			container.State.Terminated.Message

		exitCode :=
			container.State.Terminated.ExitCode

		result.ExitCode = &exitCode

	default:
		result.State = "unknown"
	}

	return result
}

func applyPodConditionToStatus(
	status *PodStatus,
	condition corev1.PodCondition,
) {
	active :=
		condition.Status ==
			corev1.ConditionTrue

	switch condition.Type {

	case corev1.PodReady:
		status.Ready = active

	case corev1.PodInitialized:
		status.Initialized = active

	case corev1.ContainersReady:
		status.ContainersReady = active

	case corev1.PodScheduled:
		status.PodScheduled = active
	}
}

func calculatePodHealthStatus(
	pod *corev1.Pod,
	status PodStatus,
) string {
	if pod.DeletionTimestamp != nil {
		return "terminating"
	}

	if pod.Status.Reason == "Evicted" {
		return "evicted"
	}

	switch pod.Status.Phase {

	case corev1.PodPending:
		for _, container := range pod.Status.ContainerStatuses {

			if container.State.Waiting == nil {
				continue
			}

			switch container.State.Waiting.Reason {

			case "ImagePullBackOff",
				"ErrImagePull":

				return "image_pull_error"

			case "CreateContainerConfigError":
				return "container_config_error"

			case "CrashLoopBackOff":
				return "crash_loop"
			}
		}

		return "pending"

	case corev1.PodFailed:
		return "failed"

	case corev1.PodSucceeded:
		return "completed"
	}

	for _, container := range pod.Status.ContainerStatuses {

		if container.State.Waiting != nil {

			switch container.State.Waiting.Reason {

			case "CrashLoopBackOff":
				return "crash_loop"

			case "ImagePullBackOff",
				"ErrImagePull":

				return "image_pull_error"

			case "CreateContainerConfigError":
				return "container_config_error"
			}
		}

		if container.State.Terminated != nil {

			if container.State.Terminated.Reason ==
				"OOMKilled" {

				return "oom_killed"
			}
		}
	}

	if !status.Ready {
		return "not_ready"
	}

	return "healthy"
}
