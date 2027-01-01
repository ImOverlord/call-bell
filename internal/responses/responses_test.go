package responses_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"ImOverlord/call-bell/internal/responses"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"lines.yaml": "responses:\n  - one\n  - two\n",
		"lines.yml":  "responses: [one, two]\n",
		"lines.json": `{"responses": ["one", "two"]}`,
		"lines.JSON": `{"responses": ["one", "two"]}`,
	}
	for name, content := range files {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			loaded, err := responses.Load(writeFile(t, name, content))
			if err != nil {
				t.Fatal(err)
			}
			got, err := loaded.GetRandom()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains([]string{"one", "two"}, got) {
				t.Errorf("unexpected response %q", got)
			}
		})
	}
}

func TestLoadErrors(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, file, content string }{
		{"unsupported extension", "lines.txt", "one"},
		{"invalid yaml", "lines.yaml", "responses: ["},
		{"invalid json", "lines.json", "{"},
		{"empty file", "lines.yaml", ""},
		{"no responses key", "lines.json", `{"lines": ["one"]}`},
		{"empty list", "lines.yaml", "responses: []"},
		{"blank line", "lines.yaml", `responses: [one, "  "]`},
		{"not a list", "lines.yaml", "responses: one"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if _, err := responses.Load(writeFile(t, test.file, test.content)); err == nil {
				t.Error("expected an error")
			}
		})
	}

	t.Run("missing file", func(t *testing.T) {
		t.Parallel()
		if _, err := responses.Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
			t.Error("expected an error")
		}
	})
}

func TestLoadDefaultFile(t *testing.T) {
	t.Parallel()
	if _, err := responses.Load("../../responses/jokes.yaml"); err != nil {
		t.Fatal(err)
	}
}
