// Package responses loads the lines that can be displayed when a button is clicked.
package responses

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Responses is a non-empty, read-only set of lines.
type Responses struct {
	lines []string
}

type file struct {
	Responses []string `json:"responses" yaml:"responses"`
}

// Load reads a YAML or JSON file, the format being chosen by its extension.
func Load(path string) (*Responses, error) {
	var unmarshal func([]byte, any) error
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".yaml", ".yml":
		unmarshal = yaml.Unmarshal
	case ".json":
		unmarshal = json.Unmarshal
	default:
		return nil, fmt.Errorf("responses file %q: unsupported extension %q", path, ext)
	}

	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("reading responses file: %w", err)
	}

	content := file{}
	if err = unmarshal(data, &content); err != nil {
		return nil, fmt.Errorf("parsing responses file %q: %w", path, err)
	}

	if err = validate(content.Responses); err != nil {
		return nil, fmt.Errorf("responses file %q: %w", path, err)
	}

	return &Responses{lines: content.Responses}, nil
}

// GetRandom returns one of the lines, picked at random.
func (r *Responses) GetRandom() (string, error) {
	random, err := rand.Int(rand.Reader, big.NewInt(int64(len(r.lines))))
	if err != nil {
		return "", fmt.Errorf("generating a random number: %w", err)
	}

	return r.lines[random.Int64()], nil
}

func validate(lines []string) error {
	if len(lines) == 0 {
		return errors.New("no responses found")
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			return fmt.Errorf("response %d is blank", i+1)
		}
	}
	return nil
}
