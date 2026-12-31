// Package adapter defines the HarnessAdapter interface and shared build,
// install, and compatibility reporting primitives.
package adapter

import (
	"os"

	"github.com/skidson/respec/internal/spec"
)

// CompatibilityStatus classifies how faithfully a harness supports a feature.
type CompatibilityStatus string

const (
	StatusNative      CompatibilityStatus = "native"
	StatusTranslated  CompatibilityStatus = "translated"
	StatusApproximate CompatibilityStatus = "approximate"
	StatusUnsupported CompatibilityStatus = "unsupported"
)

// FeatureAssessment documents how a single portable feature maps to a harness.
type FeatureAssessment struct {
	Feature    string              `json:"feature"`
	Value      string              `json:"value,omitempty"`
	Status     CompatibilityStatus `json:"status"`
	NativeKey  string              `json:"native_key,omitempty"`
	Detail     string              `json:"detail"`
	ManualStep string              `json:"manual_step,omitempty"`
}

// CapabilityMapping describes how an abstract portable capability maps to a harness.
type CapabilityMapping struct {
	Capability string              `json:"capability"`
	Status     CompatibilityStatus `json:"status"`
	NativeTool string              `json:"native_tool,omitempty"`
	Notes      string              `json:"notes"`
}

// CompatibilityReport summarizes how well a canonical skill translates to a harness.
type CompatibilityReport struct {
	Harness             string              `json:"harness"`
	SkillName           string              `json:"skill_name"`
	Features            []FeatureAssessment `json:"features"`
	MissingCapabilities []string            `json:"missing_capabilities,omitempty"`
	ManualSteps         []string            `json:"manual_steps,omitempty"`
	Notes               []string            `json:"notes,omitempty"`
}

// GeneratedFile represents a deterministic file emitted by Build.
type GeneratedFile struct {
	RelPath string // slash-separated path relative to the installed skill root
	Content []byte
	Mode    os.FileMode
}

// BuildResult is the deterministic output of building a skill for a harness.
type BuildResult struct {
	Harness       string
	SkillName     string
	Files         []GeneratedFile
	Compatibility CompatibilityReport
	Warnings      []string
}

// InstallScope controls where a skill is installed.
type InstallScope string

const (
	ScopeProject InstallScope = "project"
	ScopeUser    InstallScope = "user"
	ScopeCustom  InstallScope = "custom"
)

// InstallTarget specifies the destination and options for installation.
type InstallTarget struct {
	Scope     InstallScope
	BaseDir   string // project root for ScopeProject, or explicit skills dir for ScopeCustom
	Symlink   bool
	Force     bool
	DryRun    bool
}

// InstallResult summarizes an install operation.
type InstallResult struct {
	Harness       string
	SkillName     string
	DestDir       string
	Symlinked     bool
	FilesWritten  []string
	Compatibility CompatibilityReport
	Warnings      []string
}

// HarnessAdapter translates canonical Agent Skills for a specific AI coding harness.
type HarnessAdapter interface {
	// Name returns the canonical CLI identifier (e.g., "claude", "codex", "antigravity", "kiro").
	Name() string
	// DisplayName returns the human-readable harness name.
	DisplayName() string
	// DefaultProjectDir returns the relative project skills directory (e.g., ".claude/skills").
	DefaultProjectDir() string
	// DefaultUserDir returns the absolute user-level skills directory.
	DefaultUserDir() (string, error)

	// Validate performs harness-specific validation on top of canonical validation.
	Validate(skill *spec.Skill) spec.ValidationResult
	// Build deterministically generates the harness-specific skill package in memory.
	Build(skill *spec.Skill) (BuildResult, error)
	// Install writes or symlinks the built skill into the target harness directory.
	Install(skill *spec.Skill, target InstallTarget) (InstallResult, error)
	// Uninstall removes a previously installed skill without touching canonical source.
	Uninstall(skillName string, target InstallTarget) error
	// Compatibility evaluates how each portable feature maps to this harness.
	Compatibility(skill *spec.Skill) CompatibilityReport
	// GetCapabilities returns the static mapping of abstract capabilities for this harness.
	GetCapabilities() []CapabilityMapping
}
