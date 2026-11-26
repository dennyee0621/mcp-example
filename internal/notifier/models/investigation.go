package models

type AssessmentSummary struct {
	Status    string   `json:"status"`
	Severity  string   `json:"severity"`
	Summary   string   `json:"summary"`
	RootCause string   `json:"rootCause"`
	Evidence  []string `json:"evidence"`
}
