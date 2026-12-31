# Architecture & Design

## Overview

`respec` is a portability and compatibility layer built on top of the open [Agent Skills specification](https://agentskills.io/specification). It separates canonical skill authoring from harness-specific packaging and runtime semantics.

```text
skills/<name>/SKILL.md (+ resources + optional adapters/*.yaml)
        │
        ▼
  internal/spec        (Parser + Portable Metadata v1 Schema + Validator)
        │
        ▼
  internal/adapter     (HarnessAdapter interface + Registry + Safe Install)
   ├── claude          -> .claude/skills/<name>/SKILL.md
   ├── codex           -> .codex/skills/<name>/SKILL.md + agents/openai.yaml
   ├── antigravity     -> .agents/skills/<name>/SKILL.md
   └── kiro            -> .kiro/skills/<name>/SKILL.md (+ optional template)
        │
        ▼
  internal/cli         (validate, build, install, uninstall, list, inspect, compatibility)
```

## Technology Stack

- **Language**: Go (standard library only, zero third-party dependencies).
- **YAML Handling**: `internal/yamlutil` provides a deterministic, order-preserving YAML subset parser and serializer tailored for frontmatter and harness configs.
- **Packaging**: Single static binary (`cmd/respec`).

## Key Architectural Decisions

1. **Pure Agent Skills Pass-Through**: When a skill has no `portable.*` metadata and no harness override file, adapters emit the canonical `SKILL.md` byte-for-byte. Standard skills never require proprietary metadata.
2. **Capabilities Are Requirements, Not Grants**: `portable.capabilities` declares what a skill *needs*. Adapters never auto-populate `allowed-tools` or auto-allow shell/write rules. Where a harness supports denylists (e.g., Claude Code `disallowed-tools`) and the skill explicitly declares `portable.side-effects: none` without write/shell capabilities, adapters may emit conservative read-only guardrails.
3. **Explicit Lossy Translation Reporting**: Every adapter evaluates every portable feature and classifies it as `native`, `translated`, `approximate`, or `unsupported`, alongside missing capabilities and required manual steps.
4. **Managed Installs & Canonical Protection**: `StandardInstall` refuses to write over a skill's own canonical directory and records a `.respec-manifest.json` in copied target directories so updates and `respec uninstall` never destructively remove unmanaged user files.
5. **Separation of Concerns for Future Extensibility**: Skills, tool/MCP integrations, and harness configuration remain decoupled. MCP server dependencies are intentionally optional and kept in harness-specific overrides (e.g., `adapters/codex.yaml`) rather than mandated in the core portable metadata v1 schema.

## Identified Ambiguities & Resolutions

- **Invocation combinations**: Harnesses expose asymmetric invocation controls (Claude has both `disable-model-invocation` and `user-invocable`; Codex has `allow_implicit_invocation`; Antigravity has `disable-slash-command`; Kiro has neither in `SKILL.md`). Resolution: normalize `portable.invocation` to four canonical states (`auto,explicit`, `auto`, `explicit`, `disabled`) and report exact per-harness gaps honestly.
- **Argument passing**: Claude Code and Kiro CLI expand `$ARGUMENTS`, whereas Codex, Antigravity, and Kiro IDE pass trailing prompt text without variable expansion. Resolution: recommend writing instructions that work with both `$ARGUMENTS` and trailing prompt context, and mark non-substituting harnesses as `approximate`.
- **Kiro Skills vs. Steering vs. Powers**: Kiro's `.kiro/steering/` (ambient rules) and Powers (bundled MCP + skills) serve different roles than `.kiro/skills/`. Resolution: the Kiro adapter targets `.kiro/skills/` exclusively and never generates steering files or Powers.
