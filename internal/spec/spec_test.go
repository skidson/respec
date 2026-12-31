package spec

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestParseAndValidateValidSkill(t *testing.T) {
	tmp := t.TempDir()
	skillDir := filepath.Join(tmp, "code-review")
	writeTestFile(t, filepath.Join(skillDir, "SKILL.md"), `---
name: code-review
description: >-
  Reviews code changes for correctness, security, and maintainability.
license: MIT
metadata:
  version: "1.0.0"
  portable.version: "1"
  portable.type: "workflow"
  portable.invocation: "auto,explicit"
  portable.argument-mode: "trailing-text"
  portable.context: "shared"
  portable.execution: "foreground"
  portable.capabilities: "filesystem-read,shell,git"
  portable.confirmation: "before-destructive-actions"
  portable.network: "optional"
  portable.os: "linux,macos,windows"
---

# Code Review

Follow [checklist.md](./references/checklist.md) and run `+"`scripts/review.sh`"+`.
`, 0o644)
	writeTestFile(t, filepath.Join(skillDir, "references/checklist.md"), "# Checklist\n", 0o644)
	writeTestFile(t, filepath.Join(skillDir, "scripts/review.sh"), "#!/usr/bin/env bash\necho ok\n", 0o755)

	sk, err := ParseDir(skillDir)
	if err != nil {
		t.Fatalf("ParseDir failed: %v", err)
	}
	res := Validate(sk)
	if !res.Valid() {
		t.Fatalf("expected valid skill, got issues: %+v", res.Issues)
	}
	if res.WarningCount() != 0 {
		t.Fatalf("expected 0 warnings, got: %+v", res.Issues)
	}
	if !sk.Portable.HasCapability("git") {
		t.Fatalf("expected git capability")
	}
}

func TestValidateConflictsAndErrors(t *testing.T) {
	tmp := t.TempDir()
	skillDir := filepath.Join(tmp, "bad-skill")
	writeTestFile(t, filepath.Join(skillDir, "SKILL.md"), `---
name: wrong-name
description: Tests conflicting portable metadata.
metadata:
  portable.invocation: "disabled,explicit"
  portable.network: "none"
  portable.capabilities: "network,filesystem-write"
  portable.side-effects: "none"
  portable.unknown-key: "foo"
---

See [missing.md](./references/missing.md).
`, 0o644)

	sk, err := ParseDir(skillDir)
	if err != nil {
		t.Fatalf("ParseDir failed: %v", err)
	}
	res := Validate(sk)
	if res.Valid() {
		t.Fatalf("expected invalid skill")
	}
	wantCodes := map[string]bool{
		"AS004":  true, // dir name mismatch
		"PM001":  true, // missing portable.version
		"PM002":  true, // unknown portable key
		"PM010":  true, // disabled + explicit conflict
		"PM011":  true, // network=none + capability=network
		"PM012":  true, // side-effects=none + filesystem-write
		"RES002": true, // missing referenced file
	}
	gotCodes := map[string]bool{}
	for _, iss := range res.Issues {
		gotCodes[iss.Code] = true
	}
	for code := range wantCodes {
		if !gotCodes[code] {
			t.Errorf("expected issue code %s, got issues: %+v", code, res.Issues)
		}
	}
}

func TestPureAgentSkillWithoutPortableMetadata(t *testing.T) {
	tmp := t.TempDir()
	skillDir := filepath.Join(tmp, "simple-skill")
	writeTestFile(t, filepath.Join(skillDir, "SKILL.md"), `---
name: simple-skill
description: A pure Agent Skills spec skill with no portable metadata.
---

# Simple Skill

Just follow these steps.
`, 0o644)

	sk, err := ParseDir(skillDir)
	if err != nil {
		t.Fatalf("ParseDir failed: %v", err)
	}
	if sk.Portable.Present {
		t.Fatalf("expected Portable.Present == false")
	}
	res := Validate(sk)
	if !res.Valid() {
		t.Fatalf("expected pure skill to be valid, got: %+v", res.Issues)
	}
}
