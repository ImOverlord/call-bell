package main

import (
	"bytes"
	"strings"
	"testing"

	"ImOverlord/call-bell/internal/config"
)

const failedText = "Your call could not be sent, please try again"

func render(t *testing.T, name string, state State) string {
	t.Helper()
	var out bytes.Buffer
	if err := newTemplates().Render(nil, &out, name, state); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestMessageFailed(t *testing.T) {
	t.Parallel()
	got := render(t, "message", State{Failed: true})
	for _, want := range []string{failedText, `class="center error"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}

func TestMessageSuccess(t *testing.T) {
	t.Parallel()
	got := render(t, "message", State{Message: "a joke"})
	if !strings.Contains(got, "a joke") {
		t.Errorf("missing the response in %q", got)
	}
	if strings.Contains(got, "error") {
		t.Errorf("success is styled as an error: %q", got)
	}
}

// The page needs its own copy of the error for when the server is unreachable.
func TestIndexHoldsFailedTemplate(t *testing.T) {
	t.Parallel()
	got := render(t, "index", State{Buttons: []config.Buttons{{Type: "own", Text: "Own"}}})
	_, after, found := strings.Cut(got, `<template id="call-failed">`)
	if !found {
		t.Fatalf("no call-failed template in %q", got)
	}
	content, _, _ := strings.Cut(after, "</template>")
	if !strings.Contains(content, failedText) {
		t.Errorf("missing %q in %q", failedText, content)
	}
	if strings.Count(got, failedText) != 1 {
		t.Error("the error is visible before any call")
	}
}

func TestMessageFragmentIsInnerContent(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		state State
		want  string
	}{
		"success": {State{Message: "a joke"}, `<p class="center">a joke</p>`},
		"failed":  {State{Failed: true}, `<p class="center error">` + failedText + `</p>`},
		"empty":   {State{}, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := strings.TrimSpace(render(t, "message", tt.state)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIndexHasSingleLiveRegion(t *testing.T) {
	t.Parallel()
	got := render(t, "index", State{Buttons: []config.Buttons{{Type: "own", Text: "Own"}}})
	if !strings.Contains(got, `<div id="message" aria-live="polite"></div>`) {
		t.Errorf("no empty live region in %q", got)
	}
	if strings.Count(got, "aria-live=") != 1 || strings.Contains(got, "role=") {
		t.Errorf("more than one live region, a message would be announced twice: %q", got)
	}
}
