package models

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestPodHealth(t *testing.T) {
	for _, tc := range []struct {
		name   string
		phase  corev1.PodPhase
		reason string
		want   string
	}{
		{"pending", corev1.PodPending, "", "pending"}, {"completed", corev1.PodSucceeded, "", "completed"}, {"failed", corev1.PodFailed, "", "failed"}, {"crashing", corev1.PodRunning, "CrashLoopBackOff", "crash_loop"}, {"image", corev1.PodPending, "ImagePullBackOff", "image_pull_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pod := &corev1.Pod{Status: corev1.PodStatus{Phase: tc.phase}}
			if tc.reason != "" {
				pod.Status.ContainerStatuses = []corev1.ContainerStatus{{State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: tc.reason}}}}
			}
			if got := ToPodStatus(pod).HealthStatus; got != tc.want {
				t.Errorf("health = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestContainerTermination(t *testing.T) {
	got := ToPodContainerStatus(corev1.ContainerStatus{Name: "app", RestartCount: 3, State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 137, Reason: "OOMKilled"}}})
	if got.State != "terminated" || got.Reason != "OOMKilled" || got.ExitCode == nil || *got.ExitCode != 137 || got.RestartCount != 3 {
		t.Fatalf("unexpected status: %#v", got)
	}
}

func TestInitContainerCrash(t *testing.T) {
	pod := &corev1.Pod{Status: corev1.PodStatus{Phase: corev1.PodPending, InitContainerStatuses: []corev1.ContainerStatus{{Name: "init", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}}}}}}
	if got := ToPodStatus(pod).HealthStatus; got != "crash_loop" {
		t.Errorf("health = %q, want crash_loop", got)
	}
}
