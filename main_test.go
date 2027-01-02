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
	for _, want := range []string{failedText, `class="center error"`, `role="alert"`} {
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
