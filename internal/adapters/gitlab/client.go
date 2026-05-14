package gitlab

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

func NewClient(baseURL, token string, httpClient *http.Client) *Client {
	return &Client{baseURL: baseURL, token: token, httpClient: httpClient}
}

func (c *Client) GetMRDiff(projectID, mrIID int) (string, error) {
	url := fmt.Sprintf("%s/api/v4/projects/%d/merge_requests/%d/diffs", c.baseURL, projectID, mrIID)
	req, _ := http.NewRequest("GET", url, nil)
	if c.token != "" {
		req.Header.Set("PRIVATE-TOKEN", c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitLab API returned %d", resp.StatusCode)
	}

	var diffs []struct {
		Diff    string `json:"diff"`
		OldPath string `json:"old_path"`
		NewPath string `json:"new_path"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&diffs); err != nil {
		return "", err
	}

	var buf bytes.Buffer
	for _, d := range diffs {
		fmt.Fprintf(&buf, "--- %s\n+++ %s\n%s\n", d.OldPath, d.NewPath, d.Diff)
	}
	return buf.String(), nil
}
