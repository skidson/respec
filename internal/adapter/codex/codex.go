// Package codex implements the HarnessAdapter for OpenAI Codex (.codex/skills/).
package codex

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/spec"
	"github.com/skidson/respec/internal/yamlutil"
)

// Adapter translates canonical Agent Skills for OpenAI Codex.
type Adapter struct{}

// New returns a new OpenAI Codex adapter.
func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string              { return "codex" }
func (a *Adapter) DisplayName() string       { return "OpenAI Codex" }
func (a *Adapter) DefaultProjectDir() string { return ".codex/skills" }

func (a *Adapter) DefaultUserDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codex", "skills"), nil
}

func (a *Adapter) Validate(skill *spec.Skill) spec.ValidationResult {
	return spec.Validate(skill)
}

func (a *Adapter) Build(skill *spec.Skill) (adapter.BuildResult, error) {
	report := a.Compatibility(skill)
	var warnings []string

	// Codex uses standard SKILL.md without proprietary frontmatter keys.
	// Preserve canonical SKILL.md bytes directly.
	origSkillMD, err := os.ReadFile(filepath.Join(skill.Dir, "SKILL.md"))
	if err != nil {
		return adapter.BuildResult{}, err
	}
	files := []adapter.GeneratedFile{
		{
			RelPath: "SKILL.md",
			Content: origSkillMD,
			Mode:    0o644,
		},
	}

	p := skill.Portable
	cfg := adapterOverride(skill)

	// Generate agents/openai.yaml when portable metadata or adapters/codex.yaml is present.
	if p.Present || cfg != nil {
		openaiYAML := buildOpenAIYAML(skill, cfg)
		files = append(files, adapter.GeneratedFile{
			RelPath: "agents/openai.yaml",
			Content: []byte(yamlutil.Marshal(openaiYAML)),
			Mode:    0o644,
		})
	}

	if p.Present {
		inv := p.InvocationMode()
		if inv == "auto" {
			warnings = append(warnings, "OpenAI Codex cannot disable explicit $"+skill.Frontmatter.Name+" invocation; allow_implicit_invocation remains true")
		}
		if inv == "disabled" {
			warnings = append(warnings, "OpenAI Codex has no native disabled state; set allow_implicit_invocation: false (explicit invocation still possible)")
		}
		if p.Context == "isolated" {
			warnings = append(warnings, "OpenAI Codex does not support isolated skill context in SKILL.md or agents/openai.yaml")
		}
	}

	resources, err := adapter.CollectResourceFiles(skill)
	if err != nil {
		return adapter.BuildResult{}, err
	}
	files = append(files, resources...)
	sort.Slice(files, func(i, j int) bool {
		return files[i].RelPath < files[j].RelPath
	})

	return adapter.BuildResult{
		Harness:       a.Name(),
		SkillName:     skill.Frontmatter.Name,
		Files:         files,
		Compatibility: report,
		Warnings:      warnings,
	}, nil
}

func buildOpenAIYAML(skill *spec.Skill, cfg *yamlutil.OrderedMap) *yamlutil.OrderedMap {
	root := yamlutil.NewOrderedMap()

	// interface block
	iface := yamlutil.NewOrderedMap()
	iface.Set("display_name", titleCaseSlug(skill.Frontmatter.Name))
	iface.Set("short_description", truncate(skill.Frontmatter.Description, 64))
	iface.Set("default_prompt", fmt.Sprintf("Use $%s to %s", skill.Frontmatter.Name, lowercaseFirst(truncate(skill.Frontmatter.Description, 100))))

	if cfg != nil {
		if rawIface, ok := cfg.Get("interface"); ok {
			if ov, ok := rawIface.(*yamlutil.OrderedMap); ok {
				for _, k := range ov.Keys {
					iface.Set(k, ov.Values[k])
				}
			}
		}
	}
	root.Set("interface", iface)

	// policy block
	policy := yamlutil.NewOrderedMap()
	allowImplicit := true
	if skill.Portable.Present {
		inv := skill.Portable.InvocationMode()
		if inv == "explicit" || inv == "disabled" {
			allowImplicit = false
		}
	}
	policy.Set("allow_implicit_invocation", allowImplicit)
	if cfg != nil {
		if rawPol, ok := cfg.Get("policy"); ok {
			if ov, ok := rawPol.(*yamlutil.OrderedMap); ok {
				for _, k := range ov.Keys {
					policy.Set(k, ov.Values[k])
				}
			}
		}
	}
	root.Set("policy", policy)

	// dependencies block (only if configured in adapters/codex.yaml)
	if cfg != nil {
		if rawDeps, ok := cfg.Get("dependencies"); ok {
			root.Set("dependencies", rawDeps)
		}
	}

	return root
}

func (a *Adapter) Install(skill *spec.Skill, target adapter.InstallTarget) (adapter.InstallResult, error) {
	return adapter.StandardInstall(a, skill, target)
}

func (a *Adapter) Uninstall(skillName string, target adapter.InstallTarget) error {
	return adapter.StandardUninstall(a, skillName, target)
}

func (a *Adapter) Compatibility(skill *spec.Skill) adapter.CompatibilityReport {
	report := adapter.CompatibilityReport{
		Harness:   a.Name(),
		SkillName: skill.Frontmatter.Name,
	}

	report.Features = append(report.Features, adapter.FeatureAssessment{
		Feature: "agent-skills.core",
		Status:  adapter.StatusNative,
		Detail:  "SKILL.md, progressive disclosure, scripts/, references/, and assets/ are natively supported in .codex/skills/.",
	})

	p := skill.Portable
	if !p.Present {
		return report
	}

	// Invocation
	inv := p.InvocationMode()
	switch inv {
	case "auto,explicit":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.invocation",
			Value:     inv,
			Status:    adapter.StatusNative,
			NativeKey: "agents/openai.yaml:policy.allow_implicit_invocation=true",
			Detail:    "Codex supports both implicit routing and explicit $skill-name invocation.",
		})
	case "explicit":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.invocation",
			Value:     inv,
			Status:    adapter.StatusTranslated,
			NativeKey: "agents/openai.yaml:policy.allow_implicit_invocation=false",
			Detail:    "Translated to policy.allow_implicit_invocation: false in agents/openai.yaml.",
		})
	case "auto":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.invocation",
			Value:     inv,
			Status:    adapter.StatusApproximate,
			NativeKey: "agents/openai.yaml:policy.allow_implicit_invocation=true",
			Detail:    "Codex allows implicit invocation, but cannot prevent explicit $skill-name invocation.",
		})
	case "disabled":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:    "portable.invocation",
			Value:      inv,
			Status:     adapter.StatusApproximate,
			NativeKey:  "agents/openai.yaml:policy.allow_implicit_invocation=false",
			Detail:     "Implicit invocation is disabled, but the skill remains explicitly invocable unless removed from .codex/skills/.",
			ManualStep: "Remove or do not install the skill into .codex/skills/ to fully disable it.",
		})
	}

	// Argument mode
	if p.ArgumentMode != "" && p.ArgumentMode != "none" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.argument-mode",
			Value:   p.ArgumentMode,
			Status:  adapter.StatusApproximate,
			Detail:  "Codex passes surrounding user prompt text after $skill-name without template variable substitution.",
		})
	}

	// Context
	if p.Context == "isolated" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:    "portable.context",
			Value:      p.Context,
			Status:     adapter.StatusUnsupported,
			Detail:     "Codex skills run in the active session context and do not declare isolated subagent forks.",
			ManualStep: "Invoke the skill in a separate Codex session or task if context isolation is required.",
		})
		report.ManualSteps = append(report.ManualSteps, "Codex does not support isolated skill context.")
	} else if p.Context == "shared" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.context",
			Value:   p.Context,
			Status:  adapter.StatusNative,
			Detail:  "Codex skills execute in the shared session context.",
		})
	}

	// Execution
	if p.Execution != "" && p.Execution != "foreground" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.execution",
			Value:   p.Execution,
			Status:  adapter.StatusUnsupported,
			Detail:  fmt.Sprintf("Codex skill manifests do not support portable.execution=%s.", p.Execution),
		})
	} else if p.Execution == "foreground" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.execution",
			Value:   p.Execution,
			Status:  adapter.StatusNative,
			Detail:  "Foreground execution is the default Codex behavior.",
		})
	}

	// Capabilities
	if len(p.Capabilities) > 0 {
		capMap := make(map[string]adapter.CapabilityMapping)
		for _, cm := range a.GetCapabilities() {
			capMap[cm.Capability] = cm
		}
		for _, c := range p.Capabilities {
			cm, ok := capMap[c]
			if !ok {
				report.MissingCapabilities = append(report.MissingCapabilities, c)
				continue
			}
			if cm.Status == adapter.StatusUnsupported {
				report.MissingCapabilities = append(report.MissingCapabilities, c)
			}
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature:   "portable.capabilities:" + c,
				Value:     c,
				Status:    cm.Status,
				NativeKey: cm.NativeTool,
				Detail:    cm.Notes,
			})
		}
		report.ManualSteps = append(report.ManualSteps, "Codex enforces tool/sandbox permissions at the session level; declare any required MCP servers in adapters/codex.yaml under dependencies.tools.")
	}

	safetyFeats, safetyManual := adapter.CommonSafetyAssessments(p)
	report.Features = append(report.Features, safetyFeats...)
	report.ManualSteps = append(report.ManualSteps, safetyManual...)

	return report
}

func (a *Adapter) GetCapabilities() []adapter.CapabilityMapping {
	return []adapter.CapabilityMapping{
		{Capability: "filesystem-read", Status: adapter.StatusApproximate, NativeTool: "sandbox:read-only", Notes: "Available via Codex workspace sandbox; not declarable per-skill."},
		{Capability: "filesystem-write", Status: adapter.StatusApproximate, NativeTool: "sandbox:workspace-write", Notes: "Requires workspace-write sandbox mode in Codex."},
		{Capability: "shell", Status: adapter.StatusApproximate, NativeTool: "shell", Notes: "Available through Codex shell tool subject to approval policy."},
		{Capability: "search", Status: adapter.StatusApproximate, NativeTool: "shell (rg/find)", Notes: "Performed via workspace shell utilities."},
		{Capability: "git", Status: adapter.StatusApproximate, NativeTool: "shell (git)", Notes: "Executed via shell tool."},
		{Capability: "network", Status: adapter.StatusUnsupported, NativeTool: "", Notes: "Network access is governed by Codex sandbox configuration, not per-skill declarations."},
		{Capability: "browser", Status: adapter.StatusUnsupported, NativeTool: "dependencies.tools (mcp)", Notes: "Requires an external MCP tool configured in agents/openai.yaml."},
		{Capability: "code-execution", Status: adapter.StatusApproximate, NativeTool: "shell", Notes: "Executed via shell tool within Codex sandbox."},
	}
}

func adapterOverride(skill *spec.Skill) *yamlutil.OrderedMap {
	if cfg, ok := skill.AdapterConfigs["codex"]; ok {
		return cfg
	}
	if cfg, ok := skill.AdapterConfigs["openai-codex"]; ok {
		return cfg
	}
	return nil
}

func titleCaseSlug(slug string) string {
	parts := strings.Split(slug, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func truncate(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return strings.TrimSpace(s[:maxLen-3]) + "..."
}

func lowercaseFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}
