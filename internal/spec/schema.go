package spec

// CurrentPortableVersion is the current Portable Metadata specification version.
const CurrentPortableVersion = "1"

// FieldRequirement classifies whether a portable metadata field is mandatory,
// optional, or advisory.
type FieldRequirement string

const (
	RequirementMandatory FieldRequirement = "mandatory" // required when portable.* is used
	RequirementOptional  FieldRequirement = "optional"  // affects adapter translation when set
	RequirementAdvisory  FieldRequirement = "advisory"  // informational / runtime guidance
)

// FieldSpec defines a single portable.* metadata key.
type FieldSpec struct {
	Key         string
	Category    string
	Requirement FieldRequirement
	MultiValue  bool
	Allowed     []string // empty means free-form / custom validated
	Default     string
	Description string
}

// PortableSchema lists all recognized portable.* metadata fields for v1.
var PortableSchema = []FieldSpec{
	// Identity
	{
		Key:         "portable.version",
		Category:    "identity",
		Requirement: RequirementMandatory,
		Allowed:     []string{"1"},
		Description: "Portable metadata specification version (required when any portable.* key is present).",
	},
	{
		Key:         "portable.type",
		Category:    "identity",
		Requirement: RequirementOptional,
		Allowed:     []string{"instruction", "workflow", "reference", "automation"},
		Default:     "instruction",
		Description: "High-level behavioral category of the skill.",
	},

	// Invocation
	{
		Key:         "portable.invocation",
		Category:    "invocation",
		Requirement: RequirementOptional,
		MultiValue:  true,
		Allowed:     []string{"auto", "explicit", "auto-only", "explicit-only", "both", "disabled"},
		Default:     "auto,explicit",
		Description: "Allowed invocation modes: automatic model selection, explicit user invocation, or disabled.",
	},
	{
		Key:         "portable.argument-mode",
		Category:    "invocation",
		Requirement: RequirementOptional,
		Allowed:     []string{"none", "trailing-text", "positional", "structured"},
		Default:     "none",
		Description: "How user-supplied arguments are expected to be passed to the skill.",
	},

	// Context and execution
	{
		Key:         "portable.context",
		Category:    "execution",
		Requirement: RequirementOptional,
		Allowed:     []string{"shared", "isolated"},
		Default:     "shared",
		Description: "Whether the skill runs in the shared conversation context or an isolated subagent context.",
	},
	{
		Key:         "portable.execution",
		Category:    "execution",
		Requirement: RequirementOptional,
		Allowed:     []string{"foreground", "background", "delegated"},
		Default:     "foreground",
		Description: "Preferred execution mode for the skill.",
	},
	{
		Key:         "portable.timeout",
		Category:    "execution",
		Requirement: RequirementAdvisory,
		Description: "Advisory execution time budget as a Go-style duration (e.g., 30s, 5m, 1h).",
	},
	{
		Key:         "portable.concurrency",
		Category:    "execution",
		Requirement: RequirementAdvisory,
		Allowed:     []string{"single", "parallel", "serialized"},
		Default:     "single",
		Description: "Advisory concurrency policy for multiple invocations.",
	},

	// Inputs and outputs
	{
		Key:         "portable.inputs",
		Category:    "io",
		Requirement: RequirementAdvisory,
		MultiValue:  true,
		Description: "Comma-separated abstract input identifiers expected by the skill (kebab-case).",
	},
	{
		Key:         "portable.outputs",
		Category:    "io",
		Requirement: RequirementAdvisory,
		MultiValue:  true,
		Description: "Comma-separated abstract output artifact identifiers produced by the skill (kebab-case).",
	},

	// Capabilities
	{
		Key:         "portable.capabilities",
		Category:    "capabilities",
		Requirement: RequirementOptional,
		MultiValue:  true,
		Allowed: []string{
			"filesystem-read",
			"filesystem-write",
			"shell",
			"search",
			"git",
			"network",
			"browser",
			"code-execution",
		},
		Description: "Abstract runtime capabilities required by the skill (requirements, not automatic grants).",
	},

	// Safety and execution constraints
	{
		Key:         "portable.confirmation",
		Category:    "safety",
		Requirement: RequirementOptional,
		Allowed:     []string{"none", "before-destructive-actions", "before-external-actions", "always"},
		Default:     "none",
		Description: "When the agent should request explicit user confirmation.",
	},
	{
		Key:         "portable.side-effects",
		Category:    "safety",
		Requirement: RequirementOptional,
		Allowed:     []string{"none", "local", "external", "destructive"},
		Default:     "none",
		Description: "Expected class of side effects caused by running the skill.",
	},
	{
		Key:         "portable.idempotency",
		Category:    "safety",
		Requirement: RequirementAdvisory,
		Allowed:     []string{"idempotent", "non-idempotent", "best-effort"},
		Description: "Whether repeating the skill produces the same state safely.",
	},
	{
		Key:         "portable.failure-policy",
		Category:    "safety",
		Requirement: RequirementAdvisory,
		Allowed:     []string{"fail-fast", "continue", "rollback", "ask-user"},
		Default:     "ask-user",
		Description: "Guidance on how the agent should respond to step failures.",
	},
	{
		Key:         "portable.security",
		Category:    "safety",
		Requirement: RequirementAdvisory,
		Allowed:     []string{"untrusted-input", "workspace-trusted", "privileged"},
		Default:     "workspace-trusted",
		Description: "Trust boundary assumption for the skill's execution environment.",
	},
	{
		Key:         "portable.network",
		Category:    "safety",
		Requirement: RequirementOptional,
		Allowed:     []string{"none", "optional", "required"},
		Default:     "none",
		Description: "Whether network access is prohibited, optional, or required.",
	},
	{
		Key:         "portable.os",
		Category:    "safety",
		Requirement: RequirementAdvisory,
		MultiValue:  true,
		Allowed:     []string{"linux", "macos", "windows"},
		Description: "Comma-separated list of supported operating systems.",
	},
}

// SchemaByKey returns a lookup map from portable.* key to its FieldSpec.
func SchemaByKey() map[string]FieldSpec {
	m := make(map[string]FieldSpec, len(PortableSchema))
	for _, f := range PortableSchema {
		m[f.Key] = f
	}
	return m
}
