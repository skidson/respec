// Package claude implements the HarnessAdapter for Claude Code (.claude/skills/).
package claude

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

// Adapter translates canonical Agent Skills for Claude Code.
type Adapter struct{}

// New returns a new Claude Code adapter.
func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string              { return "claude" }
func (a *Adapter) DisplayName() string       { return "Claude Code" }
func (a *Adapter) DefaultProjectDir() string { return ".claude/skills" }

func (a *Adapter) DefaultUserDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "skills"), nil
}

func (a *Adapter) Validate(skill *spec.Skill) spec.ValidationResult {
	res := spec.Validate(skill)
	if cfg := adapterOverride(skill); cfg != nil {
		if effort, ok := cfg.GetString("effort"); ok && effort != "" {
			switch effort {
			case "low", "medium", "high", "xhigh", "max":
			default:
				res.Issues = append(res.Issues, spec.ValidationIssue{
					Severity: spec.SeverityError,
					Code:     "CC001",
					Field:    "adapters/claude-code.yaml:effort",
					Message:  fmt.Sprintf("unsupported Claude Code effort level %q", effort),
				})
			}
		}
	}
	return res
}

func (a *Adapter) Build(skill *spec.Skill) (adapter.BuildResult, error) {
	fm := adapter.BaseFrontmatter(skill)
	report := a.Compatibility(skill)
	var warnings []string

	p := skill.Portable
	if p.Present {
		// Invocation mapping
		switch p.InvocationMode() {
		case "explicit":
			fm.Set("disable-model-invocation", true)
			fm.Set("user-invocable", true)
		case "auto":
			fm.Set("user-invocable", false)
		case "disabled":
			fm.Set("disable-model-invocation", true)
			fm.Set("user-invocable", false)
			warnings = append(warnings, "Claude Code has no native 'disabled' skill state; emitted disable-model-invocation: true and user-invocable: false")
		}

		// Context and execution mapping
		if p.Context == "isolated" || p.Execution == "delegated" {
			fm.Set("context", "fork")
		}
		if p.Execution == "background" {
			warnings = append(warnings, "Claude Code skills do not support portable.execution=background natively")
		}

		// Argument hint from portable.inputs when arguments are expected
		if p.ArgumentMode == "trailing-text" || p.ArgumentMode == "positional" || p.ArgumentMode == "structured" {
			if len(p.Inputs) > 0 {
				hints := make([]string, 0, len(p.Inputs))
				for _, in := range p.Inputs {
					hints = append(hints, "<"+in+">")
				}
				fm.Set("argument-hint", strings.Join(hints, " "))
			}
		}

		// Security-preserving capability translation:
		// Never auto-grant Bash/Write/WebFetch via allowed-tools.
		// If the skill explicitly declares side-effects: none and no write/shell capabilities,
		// emit disallowed-tools to reinforce read-only safety.
		if p.SideEffects == "none" && !p.HasCapability("filesystem-write") && !p.HasCapability("shell") && !p.HasCapability("code-execution") {
			fm.Set("disallowed-tools", []string{"Write", "Edit"})
		}
	}

	// Preserve standard allowed-tools only if already declared in canonical frontmatter
	if skill.Frontmatter.AllowedTools != "" {
		fm.Set("allowed-tools", skill.Frontmatter.AllowedTools)
	}

	// Apply explicit Claude Code adapter overrides from adapters/claude-code.yaml (if present)
	if cfg := adapterOverride(skill); cfg != nil {
		for _, key := range []string{
			"disable-model-invocation",
			"user-invocable",
			"context",
			"agent",
			"model",
			"effort",
			"argument-hint",
			"allowed-tools",
			"disallowed-tools",
			"hooks",
		} {
			if val, ok := cfg.Get(key); ok {
				fm.Set(key, val)
			}
		}
	}

	var files []adapter.GeneratedFile
	if !p.Present && adapterOverride(skill) == nil {
		// Pure Agent Skill: preserve original SKILL.md byte-for-byte for backwards compatibility.
		orig, err := os.ReadFile(filepath.Join(skill.Dir, "SKILL.md"))
		if err != nil {
			return adapter.BuildResult{}, err
		}
		files = append(files, adapter.GeneratedFile{
			RelPath: "SKILL.md",
			Content: orig,
			Mode:    0o644,
		})
	} else {
		files = append(files, adapter.GeneratedFile{
			RelPath: "SKILL.md",
			Content: adapter.RenderSkillMD(fm, skill.Body),
			Mode:    0o644,
		})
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
		Detail:  "SKILL.md frontmatter, progressive disclosure, and supporting directories are natively supported in .claude/skills/.",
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
			NativeKey: "disable-model-invocation / user-invocable",
			Detail:    "Default Claude Code behavior allows both automatic model selection and /skill-name invocation.",
		})
	case "explicit":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.invocation",
			Value:     inv,
			Status:    adapter.StatusTranslated,
			NativeKey: "disable-model-invocation: true",
			Detail:    "Translated to disable-model-invocation: true and user-invocable: true.",
		})
	case "auto":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.invocation",
			Value:     inv,
			Status:    adapter.StatusTranslated,
			NativeKey: "user-invocable: false",
			Detail:    "Translated to user-invocable: false so only the model can trigger the skill.",
		})
	case "disabled":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.invocation",
			Value:     inv,
			Status:    adapter.StatusApproximate,
			NativeKey: "disable-model-invocation: true, user-invocable: false",
			Detail:    "Skill remains discovered on disk, but both model and user invocation are disabled.",
		})
	}

	// Argument mode
	if p.ArgumentMode != "" && p.ArgumentMode != "none" {
		switch p.ArgumentMode {
		case "trailing-text", "positional":
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature:   "portable.argument-mode",
				Value:     p.ArgumentMode,
				Status:    adapter.StatusNative,
				NativeKey: "$ARGUMENTS / argument-hint",
				Detail:    "Claude Code supports $ARGUMENTS substitution and argument-hint in frontmatter.",
			})
		case "structured":
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature:   "portable.argument-mode",
				Value:     p.ArgumentMode,
				Status:    adapter.StatusApproximate,
				NativeKey: "$ARGUMENTS / argument-hint",
				Detail:    "Arguments are passed as raw text via $ARGUMENTS; structured parsing relies on prompt instructions.",
			})
		}
	}

	// Context
	if p.Context != "" {
		if p.Context == "isolated" {
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature:   "portable.context",
				Value:     p.Context,
				Status:    adapter.StatusTranslated,
				NativeKey: "context: fork",
				Detail:    "Translated to context: fork to execute inside an isolated subagent.",
			})
		} else {
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature: "portable.context",
				Value:   p.Context,
				Status:  adapter.StatusNative,
				Detail:  "Default Claude Code skill execution shares the main conversation context.",
			})
		}
	}

	// Execution
	if p.Execution != "" {
		switch p.Execution {
		case "foreground":
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature: "portable.execution",
				Value:   p.Execution,
				Status:  adapter.StatusNative,
				Detail:  "Skills execute synchronously in the foreground by default.",
			})
		case "delegated":
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature:   "portable.execution",
				Value:     p.Execution,
				Status:    adapter.StatusApproximate,
				NativeKey: "context: fork (+ optional agent)",
				Detail:    "Approximated via context: fork; set 'agent' in adapters/claude-code.yaml to bind a specific subagent.",
			})
		case "background":
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature:    "portable.execution",
				Value:      p.Execution,
				Status:     adapter.StatusUnsupported,
				Detail:     "Claude Code skill frontmatter has no declarative background execution mode.",
				ManualStep: "Invoke the skill inside a background subagent or task manually if background execution is required.",
			})
			report.ManualSteps = append(report.ManualSteps, "Claude Code does not support portable.execution=background in SKILL.md.")
		}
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
			status := cm.Status
			if status == adapter.StatusUnsupported {
				report.MissingCapabilities = append(report.MissingCapabilities, c)
			}
			report.Features = append(report.Features, adapter.FeatureAssessment{
				Feature:   "portable.capabilities:" + c,
				Value:     c,
				Status:    status,
				NativeKey: cm.NativeTool,
				Detail:    cm.Notes,
			})
		}
		report.ManualSteps = append(report.ManualSteps, "Capabilities are not auto-granted in allowed-tools; configure explicit tool approvals in adapters/claude-code.yaml or Claude Code settings if needed.")
	}

	safetyFeats, safetyManual := adapter.CommonSafetyAssessments(p)
	report.Features = append(report.Features, safetyFeats...)
	report.ManualSteps = append(report.ManualSteps, safetyManual...)

	return report
}

func (a *Adapter) GetCapabilities() []adapter.CapabilityMapping {
	return []adapter.CapabilityMapping{
		{Capability: "filesystem-read", Status: adapter.StatusTranslated, NativeTool: "Read, Glob, Grep", Notes: "Maps to Read/Glob/Grep tools (not auto-granted)."},
		{Capability: "filesystem-write", Status: adapter.StatusTranslated, NativeTool: "Write, Edit", Notes: "Maps to Write/Edit tools; requires user approval or explicit adapters/claude-code.yaml grant."},
		{Capability: "shell", Status: adapter.StatusTranslated, NativeTool: "Bash", Notes: "Maps to Bash tool; requires user approval or explicit scoped Bash(...) grant."},
		{Capability: "search", Status: adapter.StatusTranslated, NativeTool: "Grep, Glob", Notes: "Maps to Grep and Glob search tools."},
		{Capability: "git", Status: adapter.StatusApproximate, NativeTool: "Bash(git:*)", Notes: "No dedicated git tool; executed through Bash."},
		{Capability: "network", Status: adapter.StatusTranslated, NativeTool: "WebFetch, WebSearch", Notes: "Maps to WebFetch/WebSearch (or Bash curl); requires user approval."},
		{Capability: "browser", Status: adapter.StatusUnsupported, NativeTool: "", Notes: "Requires external browser MCP server; not a built-in Claude Code skill tool."},
		{Capability: "code-execution", Status: adapter.StatusApproximate, NativeTool: "Bash", Notes: "Executed via Bash shell commands."},
	}
}

func adapterOverride(skill *spec.Skill) *yamlutil.OrderedMap {
	if cfg, ok := skill.AdapterConfigs["claude-code"]; ok {
		return cfg
	}
	if cfg, ok := skill.AdapterConfigs["claude"]; ok {
		return cfg
	}
	return nil
}
