package kiro

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/spec"
)

func TestKiroBuildAndOptionalAgentTemplate(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "code-review")
	if err := os.MkdirAll(filepath.Join(dir, "adapters"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(`---
name: code-review
description: Reviews code changes for correctness and security.
metadata:
  portable.version: "1"
  portable.context: "isolated"
  portable.argument-mode: "trailing-text"
  portable.capabilities: "filesystem-read,git"
---

# Code Review
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "adapters/kiro.yaml"), []byte("generate-agent-template: true\n"), 0o644); err != nil {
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
	var tmpl string
	for _, f := range res.Files {
		if f.RelPath == "kiro-agent-template.json" {
			tmpl = string(f.Content)
		}
	}
	if tmpl == "" {
		t.Fatalf("expected kiro-agent-template.json when opted in")
	}
	if !strings.Contains(tmpl, "skill://.kiro/skills/code-review/SKILL.md") {
		t.Errorf("expected skill:// URI in template:\n%s", tmpl)
	}
	// Verify approximate status for isolated context and argument mode
	statuses := map[string]adapter.CompatibilityStatus{}
	for _, f := range res.Compatibility.Features {
		statuses[f.Feature] = f.Status
	}
	if statuses["portable.context"] != adapter.StatusApproximate {
		t.Errorf("expected portable.context=isolated to be approximate, got %q", statuses["portable.context"])
	}
	if statuses["portable.argument-mode"] != adapter.StatusApproximate {
		t.Errorf("expected portable.argument-mode to be approximate, got %q", statuses["portable.argument-mode"])
	}
}
