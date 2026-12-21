package internal

import (
	"fmt"
	"os"

	"github.com/yuce/go-tkl"
)

func LoadFromPath(path string) (map[string]any, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	m := map[string]any{}
	if err := tkl.Parse(content, m); err != nil {
		return nil, fmt.Errorf("failed to parse tickle file: %w", err)
	}
	return m, nil
}
