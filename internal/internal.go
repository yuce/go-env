package internal

import (
	"fmt"
	"os"

	"codeberg.org/yuce/go-tickle"
)

func LoadFromPath(path string) (map[string]any, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	m := map[string]any{}
	if err := tickle.Parse(content, m); err != nil {
		return nil, fmt.Errorf("failed to parse tickle file: %w", err)
	}
	return m, nil
}
