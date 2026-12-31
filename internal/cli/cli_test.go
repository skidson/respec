package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupWorkspace(t *testing.T) string {
	t.Helper()
	ws := t.TempDir()
	skillDir := filepath.Join(ws, "skills", "demo-skill")
	if err := os.MkdirAll(filepath.Join(skillDir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(`---
name: demo-skill
description: Demonstrates cross-harness skill portability.
license: MIT
metadata:
  version: "1.0.0"
  portable.version: "1"
  portable.type: "workflow"
  portable.invocation: "explicit"
  portable.context: "isolated"
  portable.capabilities: "filesystem-read,git"
---

# Demo Skill

Follow [guide.md](./references/guide.md).
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "references", "guide.md"), []byte("# Guide\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return ws
}

func runCLI(ws string, args ...string) (int, string, string) {
	var out, errBuf bytes.Buffer
	app := NewApp(&out, &errBuf)
	app.WorkDir = ws
	code := app.Run(args)
	return code, out.String(), errBuf.String()
}

func TestCLIEndToEndLifecycle(t *testing.T) {
	ws := setupWorkspace(t)

	// 1. validate
	code, out, errOut := runCLI(ws, "validate")
	if code != 0 {
		t.Fatalf("validate failed (%d): stdout=%s stderr=%s", code, out, errOut)
	}
	if !strings.Contains(out, "[OK] demo-skill") {
		t.Fatalf("unexpected validate output: %s", out)
	}

	// 2. list
	code, out, _ = runCLI(ws, "list")
	if code != 0 || !strings.Contains(out, "demo-skill") {
		t.Fatalf("list failed (%d): %s", code, out)
	}

	// 3. inspect
	code, out, _ = runCLI(ws, "inspect", "demo-skill")
	if code != 0 || !strings.Contains(out, "portable.invocation") {
		t.Fatalf("inspect failed (%d): %s", code, out)
	}

	// 4. compatibility
	code, out, _ = runCLI(ws, "compatibility", "demo-skill")
	if code != 0 {
		t.Fatalf("compatibility failed (%d): %s", code, out)
	}
	for _, h := range []string{"=== claude ===", "=== codex ===", "=== antigravity ===", "=== kiro ==="} {
		if !strings.Contains(out, h) {
			t.Errorf("compatibility missing section %s:\n%s", h, out)
		}
	}

	// 5. build all
	outDir := filepath.Join(ws, "dist")
	code, out, errOut = runCLI(ws, "build", "--target", "all", "--out", outDir)
	if code != 0 {
		t.Fatalf("build failed (%d): stdout=%s stderr=%s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(outDir, "codex", "demo-skill", "agents", "openai.yaml")); err != nil {
		t.Fatalf("missing codex openai.yaml: %v", err)
	}

	// 6. install all
	code, out, errOut = runCLI(ws, "install", "all")
	if code != 0 {
		t.Fatalf("install all failed (%d): stdout=%s stderr=%s", code, out, errOut)
	}
	for _, rel := range []string{
		".claude/skills/demo-skill/SKILL.md",
		".codex/skills/demo-skill/agents/openai.yaml",
		".agents/skills/demo-skill/SKILL.md",
		".kiro/skills/demo-skill/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(ws, filepath.FromSlash(rel))); err != nil {
			t.Errorf("expected installed file %s: %v", rel, err)
		}
	}

	// 7. uninstall all
	code, out, errOut = runCLI(ws, "uninstall", "all", "demo-skill")
	if code != 0 {
		t.Fatalf("uninstall failed (%d): stdout=%s stderr=%s", code, out, errOut)
	}
	// Canonical source must still exist
	if _, err := os.Stat(filepath.Join(ws, "skills", "demo-skill", "SKILL.md")); err != nil {
		t.Fatalf("canonical source deleted by uninstall!")
	}
}
