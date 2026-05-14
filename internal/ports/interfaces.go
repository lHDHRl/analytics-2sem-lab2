package ports

import "gitlab-mr-review/internal/domain"

type GitLabClient interface {
	GetMRDiff(projectID, mrIID int) (string, error)
}

type LLMClient interface {
	Review(event domain.MREvent, diff string) (map[string]any, error)
}

type ReviewStore interface {
	Save(result domain.ReviewResult) error
}
