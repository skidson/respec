// Package spec defines the canonical Agent Skills model, Portable Metadata v1
// schema, parser, and validator.
package spec

import (
	"github.com/skidson/respec/internal/yamlutil"
)

// Skill represents a canonical Agent Skill loaded from disk.
type Skill struct {
	// Dir is the absolute or workspace path to the skill directory.
	Dir string
	// DirName is the base name of Dir.
	DirName string
	// Frontmatter holds the parsed Agent Skills standard frontmatter fields.
	Frontmatter Frontmatter
	// Portable holds the parsed portable.* metadata (from Frontmatter.Metadata).
	Portable PortableMetadata
	// RawFrontmatter preserves all original frontmatter key/value pairs in order.
	RawFrontmatter *yamlutil.OrderedMap
	// Body is the Markdown instruction body following the YAML frontmatter.
	Body string
	// Resources lists supporting files discovered in scripts/, references/, assets/, etc.
	Resources []ResourceFile
	// ReferencedPaths lists relative file paths referenced from SKILL.md body.
	ReferencedPaths []string
	// AdapterConfigs maps adapter filename stem (e.g., "claude-code", "codex",
	// "antigravity", "kiro") to its parsed YAML configuration from adapters/<name>.yaml.
	AdapterConfigs map[string]*yamlutil.OrderedMap
}

// Frontmatter represents the standard Agent Skills SKILL.md frontmatter.
type Frontmatter struct {
	Name          string
	Description   string
	License       string
	Compatibility string
	AllowedTools  string
	Metadata      map[string]string
}

// PortableMetadata represents the versioned portable.* metadata extension.
type PortableMetadata struct {
	Present bool // true if any portable.* key was specified

	// Identity
	Version string // portable.version (e.g. "1")
	Type    string // portable.type (instruction, workflow, reference, automation)

	// Invocation
	Invocation   []string // portable.invocation (auto, explicit, disabled)
	ArgumentMode string   // portable.argument-mode (none, trailing-text, positional, structured)

	// Context and execution
	Context     string // portable.context (shared, isolated)
	Execution   string // portable.execution (foreground, background, delegated)
	Timeout     string // portable.timeout (duration, e.g., 5m)
	Concurrency string // portable.concurrency (single, parallel, serialized)

	// Inputs and outputs
	Inputs  []string // portable.inputs
	Outputs []string // portable.outputs

	// Capabilities
	Capabilities []string // portable.capabilities

	// Safety and execution constraints
	Confirmation  string   // portable.confirmation
	SideEffects   string   // portable.side-effects
	Idempotency   string   // portable.idempotency
	FailurePolicy string   // portable.failure-policy
	Security      string   // portable.security
	Network       string   // portable.network
	OS            []string // portable.os

	// Raw preserves the exact string value of each portable.* key found.
	Raw map[string]string
}

// InvocationMode returns a canonical normalized string for invocation:
// "auto,explicit", "auto", "explicit", or "disabled".
func (p PortableMetadata) InvocationMode() string {
	if len(p.Invocation) == 0 {
		return "auto,explicit"
	}
	hasAuto := false
	hasExplicit := false
	hasDisabled := false
	for _, v := range p.Invocation {
		switch v {
		case "auto", "auto-only":
			hasAuto = true
		case "explicit", "explicit-only":
			hasExplicit = true
		case "both":
			hasAuto = true
			hasExplicit = true
		case "disabled":
			hasDisabled = true
		}
	}
	if hasDisabled {
		return "disabled"
	}
	if hasAuto && hasExplicit {
		return "auto,explicit"
	}
	if hasAuto {
		return "auto"
	}
	if hasExplicit {
		return "explicit"
	}
	return "auto,explicit"
}

// HasCapability reports whether the skill declares the given abstract capability.
func (p PortableMetadata) HasCapability(capName string) bool {
	for _, c := range p.Capabilities {
		if c == capName {
			return true
		}
	}
	return false
}

// ResourceFile represents a supporting file inside a skill directory.
type ResourceFile struct {
	RelPath    string // slash-separated path relative to skill directory
	Category   string // "scripts", "references", "assets", "other"
	Executable bool
	Size       int64
}

// Severity classifies a validation finding.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// ValidationIssue represents a single diagnostic finding.
type ValidationIssue struct {
	Severity Severity `json:"severity"`
	Code     string   `json:"code"`
	Field    string   `json:"field,omitempty"`
	Message  string   `json:"message"`
}

// ValidationResult aggregates validation issues for a skill.
type ValidationResult struct {
	SkillName string            `json:"skill_name"`
	SkillDir  string            `json:"skill_dir"`
	Issues    []ValidationIssue `json:"issues"`
}

// Valid returns true if there are no error-severity issues.
func (r ValidationResult) Valid() bool {
	for _, iss := range r.Issues {
		if iss.Severity == SeverityError {
			return false
		}
	}
	return true
}

// ErrorCount returns the number of error-severity issues.
func (r ValidationResult) ErrorCount() int {
	n := 0
	for _, iss := range r.Issues {
		if iss.Severity == SeverityError {
			n++
		}
	}
	return n
}

// WarningCount returns the number of warning-severity issues.
func (r ValidationResult) WarningCount() int {
	n := 0
	for _, iss := range r.Issues {
		if iss.Severity == SeverityWarning {
			n++
		}
	}
	return n
}
