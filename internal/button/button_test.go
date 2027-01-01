package button_test

import (
	"os"
	"path/filepath"
	"testing"

	"ImOverlord/call-bell/internal/button"
	"ImOverlord/call-bell/internal/config"
	"ImOverlord/call-bell/internal/responses"
)

func loadLine(t *testing.T, line string) (string, *responses.Responses) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lines.yaml")
	if err := os.WriteFile(path, []byte("responses: ["+line+"]"), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := responses.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return path, loaded
}

func TestNewMap(t *testing.T) {
	t.Parallel()
	_, fallback := loadLine(t, "default")
	custom, _ := loadLine(t, "custom")

	buttons, err := button.NewMap([]config.Buttons{
		{Type: "own", Message: "first", Responses: custom},
		{Type: "none"},
		{Type: "own", Message: "second"},
	}, fallback)
	if err != nil {
		t.Fatal(err)
	}

	if got := buttons["own"].Message; got != "first" {
		t.Errorf("duplicate type: got message %q, want %q", got, "first")
	}

	for buttonType, want := range map[string]string{"own": "custom", "none": "default"} {
		got, responseErr := buttons[buttonType].Response()
		if responseErr != nil {
			t.Fatal(responseErr)
		}
		if got != want {
			t.Errorf("button %q: got %q, want %q", buttonType, got, want)
		}
	}
}

func TestNewMissingFile(t *testing.T) {
	t.Parallel()
	_, fallback := loadLine(t, "default")
	missing := filepath.Join(t.TempDir(), "missing.yaml")

	if _, err := button.New(config.Buttons{Type: "own", Responses: missing}, fallback); err == nil {
		t.Error("expected an error")
	}
}
