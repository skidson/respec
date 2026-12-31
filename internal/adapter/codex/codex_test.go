package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/spec"
)

func TestCodexBuildGeneratesOpenAIYAML(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "release-prep")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(`---
name: release-prep
description: Prepare release notes and verify version tags.
metadata:
  portable.version: "1"
  portable.invocation: "explicit"
  portable.context: "isolated"
---

# Release Prep
`), 0o644); err != nil {
		t.Fatal(err)
	}

	sk, err := spec.ParseDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := New()
	res, err := a.Build(sk)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	var openaiContent string
	for _, f := range res.Files {
		if f.RelPath == "agents/openai.yaml" {
			openaiContent = string(f.Content)
		}
	}
	if openaiContent == "" {
		t.Fatalf("expected agents/openai.yaml to be generated")
	}
	for _, want := range []string{
		"display_name: Release Prep",
		"allow_implicit_invocation: false",
		"$release-prep",
	} {
		if !strings.Contains(openaiContent, want) {
			t.Errorf("expected %q in agents/openai.yaml:\n%s", want, openaiContent)
		}
	}

	// Verify isolated context is reported as unsupported
	foundUnsupported := false
	for _, feat := range res.Compatibility.Features {
		if feat.Feature == "portable.context" && feat.Status == adapter.StatusUnsupported {
			foundUnsupported = true
		}
	}
	if !foundUnsupported {
		t.Errorf("expected portable.context=isolated to be unsupported in Codex")
	}
}
