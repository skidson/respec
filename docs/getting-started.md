# Getting Started

## Prerequisites

- Go 1.24 or newer.

## Install / Build

```bash
go build -o bin/respec ./cmd/respec
```

## Author Your First Canonical Skill

Create a directory under `skills/` matching your skill's `name`:

```text
skills/my-skill/
├── SKILL.md
└── references/
    └── notes.md
```

A minimal pure Agent Skill requires only `name` and `description`:

```markdown
---
name: my-skill
description: Summarize repository architecture and entry points.
---

# My Skill

Read the repository layout and summarize the main packages.
```

To express cross-harness invocation, isolation, or capability requirements, add `portable.*` keys under `metadata:`:

```yaml
metadata:
  version: "1.0.0"
  portable.version: "1"
  portable.type: "workflow"
  portable.invocation: "explicit"
  portable.context: "isolated"
  portable.capabilities: "filesystem-read,search"
  portable.side-effects: "none"
```

## Validate, Inspect, and Check Compatibility

```bash
./bin/respec validate skills/my-skill
./bin/respec inspect my-skill
./bin/respec compatibility my-skill
```

## Build and Install

Build deterministic artifacts into `./dist/<harness>/<skill>/`:

```bash
./bin/respec build --target all skills/my-skill
```

Install into project harness directories (`.claude/skills/`, `.codex/skills/`, `.agents/skills/`, `.kiro/skills/`):

```bash
./bin/respec install all skills/my-skill
```

Install into user-level global directories:

```bash
./bin/respec install claude --scope user skills/my-skill
```

Remove managed installs without touching your canonical `skills/` directory:

```bash
./bin/respec uninstall all my-skill
```
