package antigravity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/spec"
)

func TestAntigravityAutoOnlyTranslatesDisableSlashCommand(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "bg-policy")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(`---
name: bg-policy
description: Background security guidelines for autonomous review.
metadata:
  portable.version: "1"
  portable.invocation: "auto"
---

# Background Policy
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
	out := string(res.Files[0].Content)
	if !strings.Contains(out, "disable-slash-command: true") {
		t.Errorf("expected disable-slash-command: true in:\n%s", out)
	}
	foundTranslated := false
	for _, f := range res.Compatibility.Features {
		if f.Feature == "portable.invocation" && f.Status == adapter.StatusTranslated {
			foundTranslated = true
		}
	}
	if !foundTranslated {
		t.Errorf("expected portable.invocation=auto to be translated")
	}
}

func TestAntigravityExplicitOnlyReportedUnsupported(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "manual-deploy")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(`---
name: manual-deploy
description: Deploy only on explicit request.
metadata:
  portable.version: "1"
  portable.invocation: "explicit"
---

# Manual Deploy
`), 0o644); err != nil {
		t.Fatal(err)
	}

	sk, err := spec.ParseDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	report := New().Compatibility(sk)
	foundUnsupported := false
	for _, f := range report.Features {
		if f.Feature == "portable.invocation" && f.Status == adapter.StatusUnsupported {
			foundUnsupported = true
		}
	}
	if !foundUnsupported {
		t.Errorf("expected portable.invocation=explicit to be unsupported in Antigravity")
	}
}
