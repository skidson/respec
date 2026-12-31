# Compatibility Matrix

This matrix documents verified capabilities across all four initial target harnesses based on official documentation (Agent Skills, Claude Code, OpenAI Codex, Google Antigravity, Amazon Kiro) and `respec`'s automated conformance suite.

## Status Definitions

- **`native`**: Supported directly by the harness with matching default semantics.
- **`translated`**: Faithfully translated by the adapter into harness-specific frontmatter or companion files.
- **`approximate`**: Partially supported or achieved via a different mechanism; behavioral nuances exist and are reported.
- **`unsupported`**: Not supported by the harness skill format; requires manual configuration or runtime workarounds.

## Core Agent Skills Compatibility

| Feature | Claude Code | OpenAI Codex | Google Antigravity | Amazon Kiro |
| :--- | :--- | :--- | :--- | :--- |
| Project discovery path | `.claude/skills/` | `.codex/skills/` | `.agents/skills/` | `.kiro/skills/` |
| User discovery path | `~/.claude/skills/` | `~/.codex/skills/` | `~/.gemini/config/skills/` | `~/.kiro/skills/` |
| `SKILL.md` frontmatter (`name`, `description`) | `native` | `native` | `native` | `native` |
| Progressive disclosure | `native` | `native` | `native` | `native` |
| Supporting `scripts/`, `references/`, `assets/` | `native` | `native` | `native` | `native` |
| Explicit invocation syntax | `/<skill-name>` | `$<skill-name>` | `/<skill-name>` | `/<skill-name>` |

## Portable Metadata v1 Translation Matrix

| Portable Feature | Value | Claude Code | OpenAI Codex | Google Antigravity | Amazon Kiro |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `portable.invocation` | `auto,explicit` | `native` | `native` | `native` | `native` |
| `portable.invocation` | `explicit` | `translated` (`disable-model-invocation: true`) | `translated` (`agents/openai.yaml` `allow_implicit_invocation: false`) | `unsupported` | `unsupported` |
| `portable.invocation` | `auto` | `translated` (`user-invocable: false`) | `approximate` (explicit `$name` still active) | `translated` (`disable-slash-command: true`) | `unsupported` |
| `portable.invocation` | `disabled` | `approximate` (both flags disabled; still discovered) | `approximate` (implicit off; remove to fully disable) | `approximate` (`disable-slash-command: true` + `.agents/skills.json` exclude) | `unsupported` |
| `portable.argument-mode` | `trailing-text` / `positional` | `native` (`$ARGUMENTS` + `argument-hint`) | `approximate` (trailing prompt text) | `approximate` (trailing prompt text) | `approximate` (CLI: `$ARGUMENTS`/`${N}`; IDE: trailing text only) |
| `portable.argument-mode` | `structured` | `approximate` | `approximate` | `approximate` | `approximate` |
| `portable.context` | `shared` | `native` | `native` | `native` | `native` |
| `portable.context` | `isolated` | `translated` (`context: fork`) | `unsupported` | `unsupported` | `approximate` (bind via `.kiro/agents/` `skill://` URI) |
| `portable.execution` | `foreground` | `native` | `native` | `native` | `native` |
| `portable.execution` | `delegated` | `approximate` (`context: fork` + optional `agent`) | `unsupported` | `unsupported` | `approximate` (custom agent in `.kiro/agents/`) |
| `portable.execution` | `background` | `unsupported` | `unsupported` | `unsupported` | `unsupported` |
| `portable.capabilities` | `filesystem-read`, `search` | `translated` (`Read, Glob, Grep`, advisory) | `approximate` (sandbox-level) | `approximate` (runtime-level) | `approximate` (`fs_read` in `.kiro/agents/`) |
| `portable.capabilities` | `filesystem-write` | `translated` (`Write, Edit`, not auto-granted) | `approximate` (workspace-write sandbox) | `approximate` (workspace write tools) | `approximate` (`fs_write` in `.kiro/agents/`) |
| `portable.capabilities` | `shell`, `git`, `code-execution` | `translated`/`approximate` (`Bash`, not auto-granted) | `approximate` (shell + approval policy) | `approximate` (terminal sandbox) | `approximate` (`shell` in `.kiro/agents/`) |
| `portable.capabilities` | `network` | `translated` (`WebFetch, WebSearch`) | `unsupported` (sandbox-governed) | `approximate` (search_web / sandbox bypass) | `unsupported` (MCP / Power required) |
| `portable.capabilities` | `browser` | `unsupported` (MCP required) | `unsupported` (MCP in `openai.yaml`) | `approximate` (browser subagent) | `unsupported` (MCP / Power required) |
| `portable.confirmation` | non-`none` | `approximate` (instructions + approvals) | `approximate` (instructions + approvals) | `approximate` (instructions + approvals) | `approximate` (instructions + approvals) |
| `portable.network` | `none` | `unsupported` (manifest cannot disable network) | `unsupported` | `unsupported` | `unsupported` |
| `portable.timeout` / `concurrency` | any | `unsupported` | `unsupported` | `unsupported` | `unsupported` |

## Harness-Specific Notes & Discrepancies

- **Google Antigravity IDE vs. CLI**: Antigravity CLI walks upward from CWD to the repository root discovering `.agents/skills/`, whereas the IDE scans workspace root skills one level deep unless additional paths are declared in `.agents/skills.json`.
- **Amazon Kiro Custom Agents**: Custom agents in `.kiro/agents/` do **not** automatically load `.kiro/skills/`. Skills must be explicitly attached via `skill://.kiro/skills/<name>/SKILL.md` in the agent's `resources` array. Skills remain distinct from `.kiro/steering/` (ambient rules) and Powers (bundled MCP + skills).
- **OpenAI Codex `agents/openai.yaml`**: Supports `interface` (`display_name`, `short_description`, `default_prompt`), `policy.allow_implicit_invocation`, and `dependencies.tools` (currently `type: mcp`).

## Tested vs. Theoretical Conformance

| Verification Layer | Claude Code | OpenAI Codex | Google Antigravity | Amazon Kiro |
| :--- | :--- | :--- | :--- | :--- |
| Automated packaging, determinism & schema conformance (`go test ./conformance`) | **Tested (12/12 pass)** | **Tested (12/12 pass)** | **Tested (12/12 pass)** | **Tested (12/12 pass)** |
| Live harness CLI runtime verification | Manual procedure documented | Manual procedure documented | Manual procedure documented | Manual procedure documented |

See [Conformance Testing](conformance-testing.md) for the manual live-harness verification checklist.
