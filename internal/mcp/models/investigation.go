package models

type IncidentAssessment struct {
	Status     string   `json:"status"`
	Severity   string   `json:"severity"`
	Summary    string   `json:"summary"`
	RootCause  string   `json:"rootCause"`
	Impact     string   `json:"impact"`
	Evidence   []string `json:"evidence"`
	Confidence float64  `json:"confidence"`
	Notify     bool     `json:"notify"`
}
