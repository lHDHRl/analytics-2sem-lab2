package domain

import "time"

type MREvent struct {
	ProjectID    int
	ProjectPath  string
	ProjectURL   string
	MRIID        int
	MRTitle      string
	MRDescription string
	MRUrl        string
	SourceBranch string
	TargetBranch string
	Action       string
}

type ReviewResult struct {
	ReviewedAt   time.Time      `json:"reviewed_at"`
	Project      string         `json:"project"`
	MRIID        int            `json:"mr_iid"`
	MRTitle      string         `json:"mr_title"`
	MRUrl        string         `json:"mr_url"`
	SourceBranch string         `json:"source_branch"`
	TargetBranch string         `json:"target_branch"`
	Diff         string         `json:"diff"`
	Review       map[string]any `json:"review"`
}
