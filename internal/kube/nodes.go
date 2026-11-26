package kube

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (k *KubeClient) ListNodes() ([]corev1.Node, error) {
	nodes, err := k.kube.CoreV1().Nodes().List(
		k.ctx,
		metav1.ListOptions{},
	)
	if err != nil {
		return nil, err
	}

	result := make([]corev1.Node, 0, len(nodes.Items))
	for _, node := range nodes.Items {
		result = append(result, node)
	}

	return result, nil
}

func (k *KubeClient) GetNode(name string) (*corev1.Node, error) {
	node, err := k.kube.CoreV1().Nodes().Get(
		k.ctx,
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, err
	}

	return node, nil
}
