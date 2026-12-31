# Canonical Skill Format

`respec` adopts the [Agent Skills specification](https://agentskills.io/specification) as its canonical representation without inventing a new instruction language.

## Directory Layout

```text
skills/
  code-review/
    SKILL.md                 # Required: YAML frontmatter + Markdown instructions
    scripts/                 # Optional: Executable helper scripts
      review.sh
    references/              # Optional: Detailed reference docs (progressive disclosure)
      checklist.md
      security.md
    assets/                  # Optional: Templates, schemas, static assets
      review-template.md
    adapters/                # Optional: Harness-specific additive overrides
      claude-code.yaml
      codex.yaml
      antigravity.yaml
      kiro.yaml
```

- The parent directory name must match the frontmatter `name` field.
- `adapters/*.yaml` files are consumed by `respec` during `build` and `install` and are **not** copied into generated harness skill directories.
- All files under `scripts/`, `references/`, `assets/`, and other subdirectories are preserved intact (including executable file permissions on scripts).

## Frontmatter Fields

| Field | Required | Constraints |
| :--- | :--- | :--- |
| `name` | Yes | 1–64 chars, lowercase alphanumeric and single hyphens (`^[a-z0-9]+(-[a-z0-9]+)*$`), matches directory name. |
| `description` | Yes | 1–1024 chars, non-empty. Describes what the skill does and when to trigger it. |
| `license` | No | SPDX license identifier or bundled license reference. |
| `compatibility` | No | Max 500 chars. Environment/runtime notes. |
| `metadata` | No | String-to-string map. Hosts `portable.*` keys alongside custom keys like `version` and `author`. |
| `allowed-tools` | No | Experimental Agent Skills field; preserved if explicitly authored in canonical source. |

## Example

```markdown
---
name: code-review
description: >-
  Reviews code changes for correctness, security,
  performance and maintainability.
license: MIT
compatibility: Requires repository read access, git, and shell access.
metadata:
  version: "1.0.0"
  author: "example-org"
  portable.version: "1"
  portable.type: "workflow"
  portable.invocation: "auto,explicit"
  portable.argument-mode: "trailing-text"
  portable.context: "shared"
  portable.execution: "foreground"
  portable.inputs: "diff,repository"
  portable.outputs: "review-report"
  portable.capabilities: "filesystem-read,shell,git"
  portable.confirmation: "before-destructive-actions"
  portable.side-effects: "none"
  portable.network: "none"
  portable.os: "linux,macos,windows"
---

# Code Review

1. Run `scripts/review.sh`.
2. Check changes against [checklist.md](./references/checklist.md).
```
