// Package antigravity implements the HarnessAdapter for Google Antigravity (.agents/skills/).
package antigravity

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/spec"
	"github.com/skidson/respec/internal/yamlutil"
)

// Adapter translates canonical Agent Skills for Google Antigravity.
type Adapter struct{}

// New returns a new Google Antigravity adapter.
func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string              { return "antigravity" }
func (a *Adapter) DisplayName() string       { return "Google Antigravity" }
func (a *Adapter) DefaultProjectDir() string { return ".agents/skills" }

func (a *Adapter) DefaultUserDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gemini", "config", "skills"), nil
}

func (a *Adapter) Validate(skill *spec.Skill) spec.ValidationResult {
	return spec.Validate(skill)
}

func (a *Adapter) Build(skill *spec.Skill) (adapter.BuildResult, error) {
	fm := adapter.BaseFrontmatter(skill)
	report := a.Compatibility(skill)
	var warnings []string

	p := skill.Portable
	cfg := adapterOverride(skill)
	modifiedFM := false

	if p.Present {
		switch p.InvocationMode() {
		case "auto":
			fm.Set("disable-slash-command", true)
			modifiedFM = true
		case "explicit":
			warnings = append(warnings, "Antigravity does not support explicit-only invocation (no disable-model-invocation flag)")
		case "disabled":
			fm.Set("disable-slash-command", true)
			modifiedFM = true
			warnings = append(warnings, "Antigravity has no native disabled frontmatter flag; set disable-slash-command: true and exclude via .agents/skills.json to disable completely")
		}
		if p.Context == "isolated" {
			warnings = append(warnings, "Antigravity SKILL.md frontmatter does not support isolated subagent context")
		}
	}

	if cfg != nil {
		if v, ok := cfg.Get("disable-slash-command"); ok {
			fm.Set("disable-slash-command", v)
			modifiedFM = true
		}
	}

	var files []adapter.GeneratedFile
	if !modifiedFM {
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
		Detail:  "SKILL.md, progressive disclosure, and supporting directories are natively supported in .agents/skills/ and ~/.gemini/config/skills/.",
	})

	report.Notes = append(report.Notes,
		"IDE vs CLI discovery: Antigravity CLI walks upward from CWD to the repo root; IDE scans the workspace root one level deep unless registered in .agents/skills.json.",
	)

	p := skill.Portable
	if !p.Present {
		return report
	}

	// Invocation
	inv := p.InvocationMode()
	switch inv {
	case "auto,explicit":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.invocation",
			Value:   inv,
			Status:  adapter.StatusNative,
			Detail:  "Antigravity exposes skills for both autonomous model routing and /skill-name slash commands by default.",
		})
	case "auto":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.invocation",
			Value:     inv,
			Status:    adapter.StatusTranslated,
			NativeKey: "disable-slash-command: true",
			Detail:    "Translated to disable-slash-command: true to hide the slash command while keeping model discovery active.",
		})
	case "explicit":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:    "portable.invocation",
			Value:      inv,
			Status:     adapter.StatusUnsupported,
			Detail:     "Antigravity has no frontmatter flag to prevent automatic model activation while keeping slash-command invocation.",
			ManualStep: "Instruct the agent in SKILL.md description to only activate when explicitly requested by the user.",
		})
		report.ManualSteps = append(report.ManualSteps, "Antigravity does not enforce explicit-only invocation in frontmatter.")
	case "disabled":
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:    "portable.invocation",
			Value:      inv,
			Status:     adapter.StatusApproximate,
			NativeKey:  "disable-slash-command: true (+ .agents/skills.json exclude)",
			Detail:     "Slash command is disabled, but autonomous model discovery requires excluding the skill in .agents/skills.json.",
			ManualStep: fmt.Sprintf("Add %q to the exclude list in .agents/skills.json or omit installation.", skill.Frontmatter.Name),
		})
		report.ManualSteps = append(report.ManualSteps, fmt.Sprintf("Exclude %q in .agents/skills.json to disable model discovery in Antigravity.", skill.Frontmatter.Name))
	}

	// Argument mode
	if p.ArgumentMode != "" && p.ArgumentMode != "none" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.argument-mode",
			Value:   p.ArgumentMode,
			Status:  adapter.StatusApproximate,
			Detail:  "Trailing user text after /skill-name is provided in the conversation turn without template variable substitution.",
		})
	}

	// Context
	if p.Context == "isolated" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:    "portable.context",
			Value:      p.Context,
			Status:     adapter.StatusUnsupported,
			Detail:     "Antigravity skills do not declare isolated subagent execution in SKILL.md frontmatter.",
			ManualStep: "Instruct the agent in the skill body to delegate via invoke_subagent if isolation is desired.",
		})
		report.ManualSteps = append(report.ManualSteps, "Antigravity does not support declarative isolated context in SKILL.md.")
	} else if p.Context == "shared" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.context",
			Value:   p.Context,
			Status:  adapter.StatusNative,
			Detail:  "Skills execute in the active conversation context by default.",
		})
	}

	// Execution
	if p.Execution != "" && p.Execution != "foreground" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.execution",
			Value:   p.Execution,
			Status:  adapter.StatusUnsupported,
			Detail:  fmt.Sprintf("Antigravity SKILL.md does not declare portable.execution=%s.", p.Execution),
		})
	} else if p.Execution == "foreground" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.execution",
			Value:   p.Execution,
			Status:  adapter.StatusNative,
			Detail:  "Foreground execution is the default Antigravity behavior.",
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
		report.ManualSteps = append(report.ManualSteps, "Antigravity manages tool permissions at runtime via sandbox and user approval; skill frontmatter does not grant tool permissions.")
	}

	safetyFeats, safetyManual := adapter.CommonSafetyAssessments(p)
	report.Features = append(report.Features, safetyFeats...)
	report.ManualSteps = append(report.ManualSteps, safetyManual...)

	return report
}

func (a *Adapter) GetCapabilities() []adapter.CapabilityMapping {
	return []adapter.CapabilityMapping{
		{Capability: "filesystem-read", Status: adapter.StatusApproximate, NativeTool: "read_file", Notes: "Available at runtime; not declarable per-skill."},
		{Capability: "filesystem-write", Status: adapter.StatusApproximate, NativeTool: "write_file, edit_file", Notes: "Available at runtime within workspace boundaries."},
		{Capability: "shell", Status: adapter.StatusApproximate, NativeTool: "run_command", Notes: "Executed in Antigravity terminal sandbox; network/outside-workspace requires user approval."},
		{Capability: "search", Status: adapter.StatusApproximate, NativeTool: "run_command (rg/grep)", Notes: "Available via workspace search tools."},
		{Capability: "git", Status: adapter.StatusApproximate, NativeTool: "run_command (git)", Notes: "Executed via shell tool."},
		{Capability: "network", Status: adapter.StatusApproximate, NativeTool: "search_web / run_command", Notes: "Web search is available; arbitrary shell network requires sandbox bypass approval."},
		{Capability: "browser", Status: adapter.StatusApproximate, NativeTool: "browser subagent", Notes: "Available via built-in browser subagent; not declarable in SKILL.md."},
		{Capability: "code-execution", Status: adapter.StatusApproximate, NativeTool: "run_command", Notes: "Executed via terminal sandbox."},
	}
}

func adapterOverride(skill *spec.Skill) *yamlutil.OrderedMap {
	if cfg, ok := skill.AdapterConfigs["antigravity"]; ok {
		return cfg
	}
	if cfg, ok := skill.AdapterConfigs["agy"]; ok {
		return cfg
	}
	return nil
}
