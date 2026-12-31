package claude

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/spec"
)

func makeSkill(t *testing.T, dirName, skillMD string, extra map[string]string) *spec.Skill {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, dirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skillMD), 0o644); err != nil {
		t.Fatal(err)
	}
	for rel, content := range extra {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sk, err := spec.ParseDir(dir)
	if err != nil {
		t.Fatalf("ParseDir: %v", err)
	}
	return sk
}

func TestClaudeBuildTranslationAndDeterminism(t *testing.T) {
	sk := makeSkill(t, "secure-audit", `---
name: secure-audit
description: Read-only security audit of code changes.
metadata:
  portable.version: "1"
  portable.invocation: "explicit"
  portable.context: "isolated"
  portable.argument-mode: "trailing-text"
  portable.inputs: "directory"
  portable.capabilities: "filesystem-read,search"
  portable.side-effects: "none"
---

# Audit

Inspect $ARGUMENTS for vulnerabilities.
`, map[string]string{
		"adapters/claude-code.yaml": "model: sonnet\neffort: high\n",
	})

	a := New()
	res1, err := a.Build(sk)
	if err != nil {
		t.Fatalf("Build 1 failed: %v", err)
	}
	res2, err := a.Build(sk)
	if err != nil {
		t.Fatalf("Build 2 failed: %v", err)
	}
	if len(res1.Files) != 1 || res1.Files[0].RelPath != "SKILL.md" {
		t.Fatalf("unexpected files: %+v", res1.Files)
	}
	if !bytes.Equal(res1.Files[0].Content, res2.Files[0].Content) {
		t.Fatalf("build output is not deterministic")
	}
	out := string(res1.Files[0].Content)
	for _, want := range []string{
		"disable-model-invocation: true",
		"user-invocable: true",
		"context: fork",
		"argument-hint: \"<directory>\"",
		"model: sonnet",
		"effort: high",
		"disallowed-tools:",
		"- Write",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in generated SKILL.md:\n%s", want, out)
		}
	}
	// Security invariant: never auto-grant allowed-tools
	if strings.Contains(out, "\nallowed-tools:") {
		t.Errorf("unexpected auto-granted allowed-tools in:\n%s", out)
	}
}

func TestClaudeInstallAndUninstall(t *testing.T) {
	sk := makeSkill(t, "simple-review", `---
name: simple-review
description: Simple review skill.
---

# Simple Review
`, nil)

	a := New()
	projectDir := t.TempDir()
	target := adapter.InstallTarget{Scope: adapter.ScopeProject, BaseDir: projectDir}
	inst, err := a.Install(sk, target)
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	wantDest := filepath.Join(projectDir, ".claude", "skills", "simple-review")
	if inst.DestDir != wantDest {
		t.Fatalf("DestDir = %q, want %q", inst.DestDir, wantDest)
	}
	if _, err := os.Stat(filepath.Join(wantDest, "SKILL.md")); err != nil {
		t.Fatalf("installed SKILL.md missing: %v", err)
	}
	if err := a.Uninstall("simple-review", target); err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if _, err := os.Stat(wantDest); !os.IsNotExist(err) {
		t.Fatalf("expected installed dir to be removed")
	}
	// Canonical source must remain intact
	if _, err := os.Stat(filepath.Join(sk.Dir, "SKILL.md")); err != nil {
		t.Fatalf("canonical source SKILL.md was affected: %v", err)
	}
}
