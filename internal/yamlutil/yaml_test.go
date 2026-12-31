package yamlutil

import (
	"strings"
	"testing"
)

func TestParseAndMarshalFrontmatter(t *testing.T) {
	input := `
name: code-review
description: >-
  Reviews code changes for correctness, security,
  performance and maintainability.
license: MIT
metadata:
  version: "1.0.0"
  portable.version: "1"
  portable.invocation: "auto,explicit"
  portable.capabilities: "filesystem-read,shell,git"
allowed-tools: [Read, Grep, Glob]
`
	m, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if got, _ := m.GetString("name"); got != "code-review" {
		t.Fatalf("name = %q, want code-review", got)
	}
	wantDesc := "Reviews code changes for correctness, security, performance and maintainability."
	if got, _ := m.GetString("description"); got != wantDesc {
		t.Fatalf("description = %q, want %q", got, wantDesc)
	}
	metaRaw, ok := m.Get("metadata")
	if !ok {
		t.Fatalf("missing metadata")
	}
	meta := metaRaw.(*OrderedMap)
	if got, _ := meta.GetString("portable.version"); got != "1" {
		t.Fatalf("portable.version = %q, want 1", got)
	}
	toolsRaw, ok := m.Get("allowed-tools")
	if !ok {
		t.Fatalf("missing allowed-tools")
	}
	tools := toolsRaw.([]any)
	if len(tools) != 3 || tools[0] != "Read" || tools[2] != "Glob" {
		t.Fatalf("unexpected allowed-tools: %#v", tools)
	}

	out := Marshal(m)
	if !strings.Contains(out, "name: code-review") {
		t.Fatalf("marshaled YAML missing name:\n%s", out)
	}
	// Round-trip
	m2, err := Parse(out)
	if err != nil {
		t.Fatalf("round-trip Parse failed: %v\nYAML:\n%s", err, out)
	}
	if got, _ := m2.GetString("description"); got != wantDesc {
		t.Fatalf("round-trip description = %q, want %q", got, wantDesc)
	}
}

func TestParseNestedSequenceMaps(t *testing.T) {
	input := `
hooks:
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: "./scripts/check.sh"
`
	m, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	out := Marshal(m)
	if !strings.Contains(out, "matcher: Bash") || !strings.Contains(out, "command: ./scripts/check.sh") {
		t.Fatalf("unexpected marshaled hooks:\n%s", out)
	}
}
