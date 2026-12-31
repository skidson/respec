// Package kiro implements the HarnessAdapter for Amazon Kiro (.kiro/skills/).
package kiro

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/skidson/respec/internal/adapter"
	"github.com/skidson/respec/internal/spec"
	"github.com/skidson/respec/internal/yamlutil"
)

// Adapter translates canonical Agent Skills for Amazon Kiro.
// Skills are installed strictly under .kiro/skills/ and are kept separate from
// Kiro steering files (.kiro/steering/) and Powers.
type Adapter struct{}

// New returns a new Amazon Kiro adapter.
func New() *Adapter { return &Adapter{} }

func (a *Adapter) Name() string              { return "kiro" }
func (a *Adapter) DisplayName() string       { return "Amazon Kiro" }
func (a *Adapter) DefaultProjectDir() string { return ".kiro/skills" }

func (a *Adapter) DefaultUserDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".kiro", "skills"), nil
}

func (a *Adapter) Validate(skill *spec.Skill) spec.ValidationResult {
	return spec.Validate(skill)
}

func (a *Adapter) Build(skill *spec.Skill) (adapter.BuildResult, error) {
	report := a.Compatibility(skill)
	var warnings []string

	// Kiro consumes standard Agent Skills SKILL.md directly.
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
	if p.Present {
		inv := p.InvocationMode()
		if inv != "auto,explicit" {
			warnings = append(warnings, fmt.Sprintf("Kiro SKILL.md does not support portable.invocation=%s; skills remain both auto-matched and slash-invocable", inv))
		}
		if p.ArgumentMode == "trailing-text" || p.ArgumentMode == "positional" {
			warnings = append(warnings, "Kiro CLI supports $ARGUMENTS/${N} substitution, but Kiro IDE passes trailing text without placeholder expansion")
		}
	}

	// If adapters/kiro.yaml explicitly requests a custom agent template, emit it
	// inside the skill bundle as a non-invasive reference file (never overwriting
	// user-managed .kiro/agents/ or auto-granting permissions).
	if cfg := adapterOverride(skill); cfg != nil {
		if gen, ok := cfg.Get("generate-agent-template"); ok && gen == true {
			tmpl, err := buildAgentTemplate(skill, cfg)
			if err != nil {
				return adapter.BuildResult{}, err
			}
			files = append(files, adapter.GeneratedFile{
				RelPath: "kiro-agent-template.json",
				Content: tmpl,
				Mode:    0o644,
			})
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

func buildAgentTemplate(skill *spec.Skill, cfg *yamlutil.OrderedMap) ([]byte, error) {
	agentName := skill.Frontmatter.Name + "-agent"
	if n, ok := cfg.GetString("agent-name"); ok && n != "" {
		agentName = n
	}
	// Map abstract capabilities to advisory Kiro tool names (no auto-allow permission rules).
	tools := mapCapabilitiesToKiroTools(skill.Portable.Capabilities)
	doc := map[string]any{
		"name":        agentName,
		"description": skill.Frontmatter.Description,
		"tools":       tools,
		"resources": []string{
			fmt.Sprintf("skill://.kiro/skills/%s/SKILL.md", skill.Frontmatter.Name),
		},
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func mapCapabilitiesToKiroTools(caps []string) []string {
	seen := make(map[string]bool)
	add := func(t string) { seen[t] = true }
	for _, c := range caps {
		switch c {
		case "filesystem-read", "search":
			add("read")
		case "filesystem-write":
			add("write")
		case "shell", "git", "code-execution":
			add("shell")
		}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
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
		Detail:  "SKILL.md, progressive disclosure, scripts/, references/, and assets/ are natively supported in .kiro/skills/ (separate from .kiro/steering/ and Powers).",
	})

	report.Notes = append(report.Notes,
		"Custom agents in .kiro/agents/ do not load skills automatically; bind this skill explicitly via skill://.kiro/skills/"+skill.Frontmatter.Name+"/SKILL.md in the agent's resources array.",
	)

	p := skill.Portable
	if !p.Present {
		return report
	}

	// Invocation
	inv := p.InvocationMode()
	if inv == "auto,explicit" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.invocation",
			Value:   inv,
			Status:  adapter.StatusNative,
			Detail:  "Kiro supports both prompt-matched activation and /skill-name slash commands.",
		})
	} else {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:    "portable.invocation",
			Value:      inv,
			Status:     adapter.StatusUnsupported,
			Detail:     fmt.Sprintf("Kiro SKILL.md does not support restricting invocation mode to %q.", inv),
			ManualStep: "Control skill visibility via custom agent skill:// resource bindings if restricted invocation is required.",
		})
		report.ManualSteps = append(report.ManualSteps, fmt.Sprintf("Kiro does not enforce portable.invocation=%s in SKILL.md.", inv))
	}

	// Argument mode
	if p.ArgumentMode != "" && p.ArgumentMode != "none" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.argument-mode",
			Value:     p.ArgumentMode,
			Status:    adapter.StatusApproximate,
			NativeKey: "$ARGUMENTS / ${N} (CLI only)",
			Detail:    "Kiro CLI expands $ARGUMENTS and ${N}; Kiro IDE appends trailing text without variable substitution.",
		})
	}

	// Context
	if p.Context == "isolated" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:    "portable.context",
			Value:      p.Context,
			Status:     adapter.StatusApproximate,
			NativeKey:  ".kiro/agents/<agent>.json (skill:// resource)",
			Detail:     "Kiro skills do not fork context automatically, but can be bound to an isolated custom agent in .kiro/agents/.",
			ManualStep: fmt.Sprintf("Create a custom agent in .kiro/agents/ referencing skill://.kiro/skills/%s/SKILL.md.", skill.Frontmatter.Name),
		})
		report.ManualSteps = append(report.ManualSteps, "Bind this skill to a dedicated Kiro custom agent (.kiro/agents/) for isolated context.")
	} else if p.Context == "shared" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.context",
			Value:   p.Context,
			Status:  adapter.StatusNative,
			Detail:  "Default Kiro skills run in the active session context.",
		})
	}

	// Execution
	if p.Execution == "delegated" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature:   "portable.execution",
			Value:     p.Execution,
			Status:    adapter.StatusApproximate,
			NativeKey: ".kiro/agents/",
			Detail:    "Delegation is approximated by binding the skill to a custom agent in .kiro/agents/.",
		})
	} else if p.Execution == "background" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.execution",
			Value:   p.Execution,
			Status:  adapter.StatusUnsupported,
			Detail:  "Kiro skills do not support declarative background execution.",
		})
	} else if p.Execution == "foreground" {
		report.Features = append(report.Features, adapter.FeatureAssessment{
			Feature: "portable.execution",
			Value:   p.Execution,
			Status:  adapter.StatusNative,
			Detail:  "Foreground execution is the default Kiro behavior.",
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
		report.ManualSteps = append(report.ManualSteps, "Kiro enforces capability permissions (fs_read, fs_write, shell) in custom agent configs (.kiro/agents/), not in SKILL.md.")
	}

	safetyFeats, safetyManual := adapter.CommonSafetyAssessments(p)
	report.Features = append(report.Features, safetyFeats...)
	report.ManualSteps = append(report.ManualSteps, safetyManual...)

	return report
}

func (a *Adapter) GetCapabilities() []adapter.CapabilityMapping {
	return []adapter.CapabilityMapping{
		{Capability: "filesystem-read", Status: adapter.StatusApproximate, NativeTool: "fs_read (custom agent)", Notes: "Declarable via custom agent permissions.rules, not in SKILL.md."},
		{Capability: "filesystem-write", Status: adapter.StatusApproximate, NativeTool: "fs_write (custom agent)", Notes: "Declarable via custom agent permissions.rules; requires approval."},
		{Capability: "shell", Status: adapter.StatusApproximate, NativeTool: "shell (custom agent)", Notes: "Declarable via custom agent permissions.rules with command match patterns."},
		{Capability: "search", Status: adapter.StatusApproximate, NativeTool: "fs_read / shell", Notes: "Available through workspace read/search tools."},
		{Capability: "git", Status: adapter.StatusApproximate, NativeTool: "shell (git *)", Notes: "Executed via shell capability."},
		{Capability: "network", Status: adapter.StatusUnsupported, NativeTool: "", Notes: "Requires MCP integration or Kiro Power; not a built-in skill capability."},
		{Capability: "browser", Status: adapter.StatusUnsupported, NativeTool: "", Notes: "Requires external MCP server or Kiro Power."},
		{Capability: "code-execution", Status: adapter.StatusApproximate, NativeTool: "shell", Notes: "Executed via shell capability."},
	}
}

func adapterOverride(skill *spec.Skill) *yamlutil.OrderedMap {
	if cfg, ok := skill.AdapterConfigs["kiro"]; ok {
		return cfg
	}
	if cfg, ok := skill.AdapterConfigs["amazon-kiro"]; ok {
		return cfg
	}
	return nil
}
