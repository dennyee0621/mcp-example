package kube

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (k *KubeClient) ListPods(namespace string) ([]corev1.Pod, error) {
	pods, err := k.kube.CoreV1().Pods(namespace).List(
		k.ctx,
		metav1.ListOptions{},
	)
	if err != nil {
		return nil, err
	}

	result := make([]corev1.Pod, 0, len(pods.Items))
	for _, pod := range pods.Items {
		result = append(result, pod)
	}

	return result, nil
}

func (k *KubeClient) GetPod(name string, namespace string) (*corev1.Pod, error) {
	pod, err := k.kube.CoreV1().Pods(namespace).Get(
		k.ctx,
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, err
	}

	return pod, nil
}
