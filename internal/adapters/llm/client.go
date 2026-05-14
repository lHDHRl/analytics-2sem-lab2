package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gitlab-mr-review/internal/domain"
)

type Client struct {
	apiURL     string
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewClient(apiURL, apiKey, model string, httpClient *http.Client) *Client {
	return &Client{apiURL: apiURL, apiKey: apiKey, model: model, httpClient: httpClient}
}

func (c *Client) Review(event domain.MREvent, diff string) (map[string]any, error) {
	prompt := fmt.Sprintf(`Ты — опытный senior-разработчик с 10-летним стажем. Проведи code review следующего Merge Request и ответь ТОЛЬКО валидным JSON без markdown и пояснений вне JSON. Все текстовые поля — на русском языке.

Название MR: %s
Описание: %s
Ветка: %s → %s

Diff:
%s

Ответь строго в следующем формате JSON:
{
  "summary": "краткое описание изменений",
  "verdict": "approve" | "request_changes" | "needs_discussion",
  "score": <оценка от 1 до 10>,
  "issues": [
    {"severity": "critical|major|minor", "file": "имя файла", "line": "номер строки или диапазон", "description": "описание проблемы"}
  ],
  "positives": ["список того, что сделано хорошо"],
  "suggestions": ["список предложений по улучшению"]
}`,
		event.MRTitle, event.MRDescription,
		event.SourceBranch, event.TargetBranch,
		truncate(diff, 8000),
	)

	reqBody, _ := json.Marshal(map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	})

	req, _ := http.NewRequest("POST", c.apiURL, bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("LLM API returned %d: %s", resp.StatusCode, string(b))
	}

	var llmResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&llmResp); err != nil {
		return nil, err
	}
	if len(llmResp.Choices) == 0 {
		return nil, fmt.Errorf("empty LLM response")
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(llmResp.Choices[0].Message.Content), &result); err != nil {
		return map[string]any{"raw": llmResp.Choices[0].Message.Content}, nil
	}
	return result, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n... (truncated)"
}
