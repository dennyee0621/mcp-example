package kube

import (
	"context"
	"errors"
	"k8s.io/apimachinery/pkg/runtime"
	ktesting "k8s.io/client-go/testing"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestPodQueries(t *testing.T) {
	k := &KubeClient{ctx: context.Background(), kube: fake.NewClientset(&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "apps"}}, &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "other", Namespace: "other"}})}
	pods, err := k.ListPods("apps")
	if err != nil || len(pods) != 1 || pods[0].Name != "api" {
		t.Fatalf("pods=%v error=%v", pods, err)
	}
	pod, err := k.GetPod("api", "apps")
	if err != nil || pod.Name != "api" {
		t.Fatalf("pod=%v error=%v", pod, err)
	}
	if _, err := k.GetPod("missing", "apps"); !apierrors.IsNotFound(err) {
		t.Fatalf("error=%v, want NotFound", err)
	}
}

func TestNodeQueries(t *testing.T) {
	k := &KubeClient{ctx: context.Background(), kube: fake.NewClientset(&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "worker"}})}
	nodes, err := k.ListNodes()
	if err != nil || len(nodes) != 1 {
		t.Fatalf("nodes=%v error=%v", nodes, err)
	}
	node, err := k.GetNode("worker")
	if err != nil || node.Name != "worker" {
		t.Fatalf("node=%v error=%v", node, err)
	}
	if _, err := k.GetNode("missing"); !apierrors.IsNotFound(err) {
		t.Fatalf("error=%v, want NotFound", err)
	}
}

func TestQueryErrors(t *testing.T) {
	for _, tc := range []struct {
		name, verb, resource string
		query                func(*KubeClient) error
	}{
		{"list pods", "list", "pods", func(k *KubeClient) error { _, err := k.ListPods("apps"); return err }},
		{"get pod", "get", "pods", func(k *KubeClient) error { _, err := k.GetPod("api", "apps"); return err }},
		{"list nodes", "list", "nodes", func(k *KubeClient) error { _, err := k.ListNodes(); return err }},
		{"get node", "get", "nodes", func(k *KubeClient) error { _, err := k.GetNode("worker"); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := errors.New("API unavailable")
			client := fake.NewClientset()
			client.PrependReactor(tc.verb, tc.resource, func(ktesting.Action) (bool, runtime.Object, error) { return true, nil, want })
			if err := tc.query(&KubeClient{ctx: t.Context(), kube: client}); !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
		})
	}
}
