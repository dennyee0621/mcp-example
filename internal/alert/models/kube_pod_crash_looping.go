package models

type KubePodCrashLoopingAlert struct {
	AlertName   string
	Namespace   string
	Pod         string
	Container   string
	Reason      string
	Description string
	Summary     string
}

func ToKubePodCrashLoopingAlert(alert *AlertmanagerAlert) *KubePodCrashLoopingAlert {
	return &KubePodCrashLoopingAlert{
		AlertName:   alert.Labels["alertname"],
		Namespace:   alert.Labels["namespace"],
		Pod:         alert.Labels["pod"],
		Container:   alert.Labels["container"],
		Reason:      alert.Annotations["reason"],
		Description: alert.Annotations["description"],
		Summary:     alert.Annotations["summary"],
	}
}
