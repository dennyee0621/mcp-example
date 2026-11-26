package kube

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type KubeClient struct {
	kube kubernetes.Interface
	ctx  context.Context
}

func NewKubeClient() (*KubeClient, error) {
	// 1. If running inside Kubernetes, use the Pod's ServiceAccount.
	if config, err := rest.InClusterConfig(); err == nil {
		client, err := kubernetes.NewForConfig(config)
		if err != nil {
			return nil, fmt.Errorf("create in-cluster kubernetes client: %w", err)
		}

		return &KubeClient{
			kube: client,
			ctx:  context.Background(),
		}, nil
	}

	// 2. Fallback for local development.
	// Local development:
	// use KUBECONFIG or ~/.kube/config.
	kubeconfig := os.Getenv("KUBECONFIG")

	if kubeconfig == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("get home directory: %w", err)
		}

		kubeconfig = filepath.Join(home, ".kube", "config")
	}

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("load kubeconfig %q: %w", kubeconfig, err)
	}

	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("create kubernetes client: %w", err)
	}

	return &KubeClient{
		kube: client,
		ctx:  context.Background(),
	}, nil
}
