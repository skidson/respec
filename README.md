# respec

**Cross-Agent Skills Portability Framework** — author an Agent Skill once in canonical `SKILL.md` format and validate, build, and deploy it across multiple AI coding agent harnesses.

## Supported Harnesses

| Harness | Project Target | User Target | Adapter |
| :--- | :--- | :--- | :--- |
| **Claude Code** | `.claude/skills/` | `~/.claude/skills/` | `claude` |
| **OpenAI Codex** | `.codex/skills/` | `~/.codex/skills/` | `codex` |
| **Google Antigravity** | `.agents/skills/` | `~/.gemini/config/skills/` | `antigravity` |
| **Amazon Kiro** | `.kiro/skills/` | `~/.kiro/skills/` | `kiro` |

## Principles

- **Built on Agent Skills**: Uses the [Agent Skills specification](https://agentskills.io/specification) (`SKILL.md`) as the canonical source of truth. Standard skills work in all four harnesses with zero proprietary metadata.
- **Portable Metadata v1**: Extends `metadata:` with versioned, string-valued `portable.*` keys for invocation, context, capabilities, and safety constraints.
- **Semantic Transparency**: Reports `native`, `translated`, `approximate`, and `unsupported` statuses rather than silently dropping requirements.
- **Security by Default**: Capability declarations express requirements, not automatic permission grants. `respec` never auto-grants shell or write permissions.
- **Deterministic & Non-Destructive**: Builds are byte-for-byte deterministic, canonical sources are never mutated, and installs track managed files via `.respec-manifest.json`.

## Quick Start

```bash
# Build the CLI (zero external dependencies; requires Go 1.24+)
go build -o bin/respec ./cmd/respec

# List example skills
./bin/respec list

# Validate all canonical skills
./bin/respec validate

# Inspect cross-harness compatibility for a skill
./bin/respec compatibility code-review

# Build deterministic packages for all harnesses into ./dist
./bin/respec build --target all

# Install skills into project harness directories
./bin/respec install all
```

## Documentation

- [Getting Started](docs/getting-started.md)
- [Architecture & Design](docs/architecture.md)
- [Canonical Skill Format](docs/canonical-format.md)
- [Portable Metadata v1 Specification](docs/portable-metadata.md)
- [Harness Adapters](docs/adapters.md)
- [Compatibility Matrix](docs/compatibility-matrix.md)
- [CLI Reference](docs/cli.md)
- [Conformance Testing](docs/conformance-testing.md)
- [Contributing](CONTRIBUTING.md)

## License

See [LICENSE](LICENSE).
