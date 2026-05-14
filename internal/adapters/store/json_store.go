package store

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"gitlab-mr-review/internal/domain"
)

type JSONStore struct {
	dir string
}

func NewJSONStore(dir string) *JSONStore {
	os.MkdirAll(dir, 0755)
	return &JSONStore{dir: dir}
}

func (s *JSONStore) Save(result domain.ReviewResult) error {
	filename := fmt.Sprintf("%s/review_mr%d_%d.json", s.dir, result.MRIID, time.Now().Unix())
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}
