package models

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestToNodeStatus(t *testing.T) {
	for _, tc := range []struct {
		name       string
		conditions []corev1.NodeCondition
		want       string
	}{
		{"missing readiness", nil, "not_ready"},
		{"ready", []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}}, "healthy"},
		{"pressure", []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}, {Type: corev1.NodeMemoryPressure, Status: corev1.ConditionTrue}}, "memory_pressure"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ToNodeStatus(&corev1.Node{Status: corev1.NodeStatus{Conditions: tc.conditions}})
			if got.HealthStatus != tc.want {
				t.Errorf("HealthStatus = %q, want %q", got.HealthStatus, tc.want)
			}
		})
	}
}

func TestNodeConditionsPreserved(t *testing.T) {
	node := &corev1.Node{Status: corev1.NodeStatus{Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionUnknown, Reason: "NodeStatusUnknown"}}}}
	got := ToNodeInfo(node)
	if len(got.Conditions) != 1 {
		t.Fatalf("conditions = %#v, want one condition", got.Conditions)
	}
	if got.Conditions[0].Status != "Unknown" {
		t.Errorf("condition = %#v", got.Conditions[0])
	}
}
