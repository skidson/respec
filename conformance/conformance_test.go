package conformance

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/adapter/antigravity"
	"github.com/skidson/respec/internal/adapter/claude"
	"github.com/skidson/respec/internal/adapter/codex"
	"github.com/skidson/respec/internal/adapter/kiro"
	"github.com/skidson/respec/internal/spec"
)

func allAdapters() []adapter.HarnessAdapter {
	return []adapter.HarnessAdapter{
		claude.New(),
		codex.New(),
		antigravity.New(),
		kiro.New(),
	}
}

func TestConformanceSuite(t *testing.T) {
	fixturesRoot := filepath.Join("..", "testdata", "conformance")
	skills, err := spec.DiscoverSkills(fixturesRoot)
	if err != nil {
		t.Fatalf("DiscoverSkills(%s): %v", fixturesRoot, err)
	}
	if len(skills) < 12 {
		t.Fatalf("expected at least 12 conformance fixtures, got %d", len(skills))
	}

	adapters := allAdapters()

	for _, sk := range skills {
		t.Run(sk.Frontmatter.Name, func(t *testing.T) {
			// 1. Canonical validation must pass with zero errors.
			vr := spec.Validate(sk)
			if !vr.Valid() {
				t.Fatalf("canonical validation failed: %+v", vr.Issues)
			}

			origSkillMD, err := os.ReadFile(filepath.Join(sk.Dir, "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}

			projectDir := t.TempDir()

			for _, ad := range adapters {
				t.Run(ad.Name(), func(t *testing.T) {
					// 2. Harness-specific validation must pass.
					hvr := ad.Validate(sk)
					if !hvr.Valid() {
						t.Fatalf("adapter %s validation failed: %+v", ad.Name(), hvr.Issues)
					}

					// 3. Build must be deterministic.
					b1, err := ad.Build(sk)
					if err != nil {
						t.Fatalf("Build 1 failed: %v", err)
					}
					b2, err := ad.Build(sk)
					if err != nil {
						t.Fatalf("Build 2 failed: %v", err)
					}
					if len(b1.Files) != len(b2.Files) {
						t.Fatalf("non-deterministic file count: %d vs %d", len(b1.Files), len(b2.Files))
					}
					for i := range b1.Files {
						if b1.Files[i].RelPath != b2.Files[i].RelPath || !bytes.Equal(b1.Files[i].Content, b2.Files[i].Content) {
							t.Fatalf("non-deterministic build output for %s", b1.Files[i].RelPath)
						}
					}

					// 4. Supporting resources must be preserved intact.
					builtByPath := make(map[string]adapter.GeneratedFile, len(b1.Files))
					for _, f := range b1.Files {
						builtByPath[f.RelPath] = f
					}
					if _, ok := builtByPath["SKILL.md"]; !ok {
						t.Fatalf("built package missing SKILL.md")
					}
					for _, r := range sk.Resources {
						gf, ok := builtByPath[r.RelPath]
						if !ok {
							t.Errorf("built package missing resource %s", r.RelPath)
							continue
						}
						if r.Executable && gf.Mode&0o111 == 0 {
							t.Errorf("resource %s lost executable mode", r.RelPath)
						}
					}

					// 5. Security invariant: never auto-grant allowed-tools.
					skillOut := string(builtByPath["SKILL.md"].Content)
					if strings.Contains(skillOut, "\nallowed-tools:") && sk.Frontmatter.AllowedTools == "" {
						t.Errorf("adapter %s auto-granted allowed-tools without explicit opt-in", ad.Name())
					}

					// 6. Install and verify files on disk.
					target := adapter.InstallTarget{
						Scope:   adapter.ScopeProject,
						BaseDir: projectDir,
					}
					inst, err := ad.Install(sk, target)
					if err != nil {
						t.Fatalf("Install failed: %v", err)
					}
					if _, err := os.Stat(filepath.Join(inst.DestDir, "SKILL.md")); err != nil {
						t.Fatalf("installed SKILL.md missing: %v", err)
					}

					// 7. Uninstall cleanly without modifying canonical source.
					if err := ad.Uninstall(sk.Frontmatter.Name, target); err != nil {
						t.Fatalf("Uninstall failed: %v", err)
					}
					afterOrig, err := os.ReadFile(filepath.Join(sk.Dir, "SKILL.md"))
					if err != nil || !bytes.Equal(origSkillMD, afterOrig) {
						t.Fatalf("canonical SKILL.md was mutated during build/install/uninstall")
					}
				})
			}
		})
	}
}

func TestExampleSkillsValidAndBuildable(t *testing.T) {
	skillsRoot := filepath.Join("..", "skills")
	skills, err := spec.DiscoverSkills(skillsRoot)
	if err != nil {
		t.Fatalf("DiscoverSkills(%s): %v", skillsRoot, err)
	}
	if len(skills) == 0 {
		t.Fatalf("expected at least 1 example skill in %s, got 0", skillsRoot)
	}
	for _, sk := range skills {
		vr := spec.Validate(sk)
		if !vr.Valid() {
			t.Errorf("example skill %s invalid: %+v", sk.Frontmatter.Name, vr.Issues)
		}
		if vr.WarningCount() > 0 {
			t.Errorf("example skill %s has unexpected warnings: %+v", sk.Frontmatter.Name, vr.Issues)
		}
		for _, ad := range allAdapters() {
			if _, err := ad.Build(sk); err != nil {
				t.Errorf("example skill %s build for %s failed: %v", sk.Frontmatter.Name, ad.Name(), err)
			}
		}
	}
}
