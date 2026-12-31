# Portable Metadata Specification (v1)

Portable metadata extends the standard Agent Skills `metadata:` mapping with namespaced `portable.*` string keys. Because all values are strings inside `metadata:`, canonical skills remain 100% compliant with the base [Agent Skills specification](https://agentskills.io/specification).

## Versioning Policy

- `portable.version` is versioned independently from the Agent Skills specification.
- Current version: `"1"`.
- Major versions (`"2"`, `"3"`, ...) are incremented only for breaking schema changes (removing or renaming keys, or changing allowed enum semantics).
- Additive keys or new enum values within v1 remain backwards-compatible.
- If a skill uses **no** `portable.*` keys, `portable.version` is not required. If **any** `portable.*` key is present, `portable.version` is **mandatory**.

## Requirement Levels

- **Mandatory**: Required whenever any `portable.*` key is present.
- **Optional**: Directly influences adapter translation and compatibility reporting when specified.
- **Advisory**: Informational metadata for users, tooling, and runtime guidance; not translated into hard harness controls.

## Schema Reference

### Identity

| Key | Level | Values / Format | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `portable.version` | Mandatory | `"1"` | — | Portable metadata specification version. |
| `portable.type` | Optional | `instruction`, `workflow`, `reference`, `automation` | `instruction` | High-level behavioral category of the skill. |

### Invocation

| Key | Level | Values / Format | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `portable.invocation` | Optional | Comma-separated: `auto`, `explicit`, `auto-only`, `explicit-only`, `both`, `disabled` | `auto,explicit` | Allowed invocation modes. `disabled` cannot be combined with other values. |
| `portable.argument-mode` | Optional | `none`, `trailing-text`, `positional`, `structured` | `none` | How user-supplied arguments are expected to be provided. |

### Context and Execution

| Key | Level | Values / Format | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `portable.context` | Optional | `shared`, `isolated` | `shared` | Shared conversation context vs. isolated subagent context. |
| `portable.execution` | Optional | `foreground`, `background`, `delegated` | `foreground` | Preferred execution model. |
| `portable.timeout` | Advisory | Positive Go duration (`30s`, `5m`, `1h`) | — | Advisory execution time budget. |
| `portable.concurrency` | Advisory | `single`, `parallel`, `serialized` | `single` | Advisory concurrency policy. |

### Inputs and Outputs

| Key | Level | Values / Format | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `portable.inputs` | Advisory | Comma-separated kebab-case identifiers (e.g. `diff,repository`) | — | Expected abstract inputs. Used by adapters like Claude Code to synthesize `argument-hint`. |
| `portable.outputs` | Advisory | Comma-separated kebab-case identifiers (e.g. `review-report`) | — | Expected output artifacts. |

### Capabilities

| Key | Level | Values / Format | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `portable.capabilities` | Optional | Comma-separated: `filesystem-read`, `filesystem-write`, `shell`, `search`, `git`, `network`, `browser`, `code-execution` | — | Abstract capability requirements (never harness-specific tool names, never auto-granted). |

### Safety and Execution Constraints

| Key | Level | Values / Format | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `portable.confirmation` | Optional | `none`, `before-destructive-actions`, `before-external-actions`, `always` | `none` | When explicit user confirmation is required. |
| `portable.side-effects` | Optional | `none`, `local`, `external`, `destructive` | `none` | Expected side-effect class. |
| `portable.idempotency` | Advisory | `idempotent`, `non-idempotent`, `best-effort` | — | Safe repeatability indicator. |
| `portable.failure-policy` | Advisory | `fail-fast`, `continue`, `rollback`, `ask-user` | `ask-user` | Guidance on handling step failures. |
| `portable.security` | Advisory | `untrusted-input`, `workspace-trusted`, `privileged` | `workspace-trusted` | Execution trust boundary assumption. |
| `portable.network` | Optional | `none`, `optional`, `required` | `none` | Network requirement level. |
| `portable.os` | Advisory | Comma-separated: `linux`, `macos`, `windows` | — | Supported operating systems. |

## Validation & Conflict Rules

`respec validate` enforces the following rules:

- `PM001` (Error): `portable.version` is missing when other `portable.*` keys are present.
- `PM002` (Error): Unknown `portable.*` key (catches typos).
- `PM003` (Error): Empty `portable.*` value.
- `PM004` (Warning): Duplicate entry in a comma-separated list.
- `PM005` (Error): Value outside the allowed enumeration.
- `PM006` (Error): Input/output identifier is not lowercase kebab-case.
- `PM007` (Error): Invalid or non-positive `portable.timeout` duration.
- `PM010` (Error): `portable.invocation` combines `disabled` with another mode.
- `PM011` (Error): `portable.network: none` conflicts with `network` or `browser` in `portable.capabilities`.
- `PM012` (Error): `portable.side-effects: none` conflicts with `filesystem-write` in `portable.capabilities`.
- `PM013` (Warning): `portable.execution: delegated` combined with `portable.context: shared`.
- `PM014` (Warning): `portable.side-effects: destructive` without a confirmation policy.
