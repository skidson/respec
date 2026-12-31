# Harness Adapters

Each target harness is implemented as an independent Go package under `internal/adapter/<harness>/` implementing `adapter.HarnessAdapter`:

```go
type HarnessAdapter interface {
    Name() string
    DisplayName() string
    DefaultProjectDir() string
    DefaultUserDir() (string, error)

    Validate(skill *spec.Skill) spec.ValidationResult
    Build(skill *spec.Skill) (BuildResult, error)
    Install(skill *spec.Skill, target InstallTarget) (InstallResult, error)
    Uninstall(skillName string, target InstallTarget) error
    Compatibility(skill *spec.Skill) CompatibilityReport
    GetCapabilities() []CapabilityMapping
}
```

## Optional Harness Override Files (`adapters/*.yaml`)

Canonical skills do not require adapter files. When harness-specific enhancements are desired, place an optional YAML file under `skills/<name>/adapters/`:

### Claude Code (`adapters/claude-code.yaml`)

Supported additive keys merged into generated `SKILL.md` frontmatter:
`disable-model-invocation`, `user-invocable`, `context`, `agent`, `model`, `effort`, `argument-hint`, `allowed-tools`, `disallowed-tools`, `hooks`.

```yaml
model: sonnet
effort: high
hooks:
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: "./scripts/preflight.sh"
```

### OpenAI Codex (`adapters/codex.yaml`)

Merged into generated `agents/openai.yaml`:

```yaml
interface:
  display_name: "API Contract Reviewer"
  short_description: "Review HTTP API changes for contract breaks."
policy:
  allow_implicit_invocation: false
dependencies:
  tools:
    - type: "mcp"
      value: "docs-server"
      description: "Internal API schema docs"
      transport: "streamable_http"
      url: "https://example.internal/mcp"
```

### Google Antigravity (`adapters/antigravity.yaml`)

```yaml
disable-slash-command: true
```

### Amazon Kiro (`adapters/kiro.yaml`)

Kiro skills live in `.kiro/skills/` and are kept separate from `.kiro/steering/` and Powers. Optionally emit a non-invasive `kiro-agent-template.json` reference file inside the built skill bundle (with `skill://` binding and advisory tool names, never auto-allowing permissions):

```yaml
generate-agent-template: true
agent-name: code-review-agent
```
