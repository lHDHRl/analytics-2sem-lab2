package ports

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"gitlab-mr-review/internal/domain"
)

type gitLabWebhookPayload struct {
	ObjectKind       string `json:"object_kind"`
	ObjectAttributes struct {
		IID          int    `json:"iid"`
		Title        string `json:"title"`
		Description  string `json:"description"`
		State        string `json:"state"`
		Action       string `json:"action"`
		SourceBranch string `json:"source_branch"`
		TargetBranch string `json:"target_branch"`
		URL          string `json:"url"`
	} `json:"object_attributes"`
	Project struct {
		ID                int    `json:"id"`
		Name              string `json:"name"`
		PathWithNamespace string `json:"path_with_namespace"`
		WebURL            string `json:"web_url"`
	} `json:"project"`
}

type WebhookHandler struct {
	secret    string
	gitlab    GitLabClient
	llm       LLMClient
	store     ReviewStore
}

func NewWebhookHandler(secret string, gitlab GitLabClient, llm LLMClient, store ReviewStore) *WebhookHandler {
	return &WebhookHandler{secret: secret, gitlab: gitlab, llm: llm, store: store}
}

func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.secret != "" && r.Header.Get("X-Gitlab-Token") != h.secret {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	var payload gitLabWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if payload.ObjectKind != "merge_request" {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ignored"}`))
		return
	}
	action := payload.ObjectAttributes.Action
	if action != "open" && action != "update" && action != "reopen" {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ignored"}`))
		return
	}

	event := domain.MREvent{
		ProjectID:     payload.Project.ID,
		ProjectPath:   payload.Project.PathWithNamespace,
		ProjectURL:    payload.Project.WebURL,
		MRIID:         payload.ObjectAttributes.IID,
		MRTitle:       payload.ObjectAttributes.Title,
		MRDescription: payload.ObjectAttributes.Description,
		MRUrl:         payload.ObjectAttributes.URL,
		SourceBranch:  payload.ObjectAttributes.SourceBranch,
		TargetBranch:  payload.ObjectAttributes.TargetBranch,
		Action:        action,
	}

	log.Printf("Processing MR !%d: %s", event.MRIID, event.MRTitle)

	diff, err := h.gitlab.GetMRDiff(event.ProjectID, event.MRIID)
	if err != nil {
		log.Printf("Error fetching diff: %v", err)
		diff = "(could not fetch diff: " + err.Error() + ")"
	}

	review, err := h.llm.Review(event, diff)
	if err != nil {
		log.Printf("Error calling LLM: %v", err)
		http.Error(w, "LLM error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	result := domain.ReviewResult{
		ReviewedAt:   time.Now().UTC(),
		Project:      event.ProjectPath,
		MRIID:        event.MRIID,
		MRTitle:      event.MRTitle,
		MRUrl:        event.MRUrl,
		SourceBranch: event.SourceBranch,
		TargetBranch: event.TargetBranch,
		Diff:         diff,
		Review:       review,
	}

	if err := h.store.Save(result); err != nil {
		log.Printf("Error saving result: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
