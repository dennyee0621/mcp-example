package models

import "testing"

func TestToKubePodCrashLoopingAlert(t *testing.T) {
	got := ToKubePodCrashLoopingAlert(&AlertmanagerAlert{Labels: map[string]string{"alertname": "KubePodCrashLooping", "namespace": "apps", "pod": "api", "container": "web"}, Annotations: map[string]string{"reason": "crash", "description": "restarting", "summary": "unavailable"}})
	if got.AlertName != "KubePodCrashLooping" || got.Namespace != "apps" || got.Pod != "api" || got.Container != "web" || got.Reason != "crash" || got.Description != "restarting" || got.Summary != "unavailable" {
		t.Fatalf("alert=%#v", got)
	}
}
