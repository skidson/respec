# Project: Cross-Agent Skills Portability Framework

## Objective

Build an open-source tool and specification that enables developers to author agent skills once and deploy them across multiple AI coding agent harnesses.

The initial targets are:

1. Claude Code
2. OpenAI Codex
3. Google Antigravity
4. Amazon Kiro

The project should use the existing [Agent Skills specification](https://agentskills.io/specification) as its foundation rather than inventing an entirely new skill format.

The goal is to create a **portable superset of Agent Skills** that preserves compatibility with the existing standard while supporting additional metadata and execution semantics required by individual harnesses.

The project should provide:

- A canonical skill format.
- A specification for portable metadata and conventions.
- Harness-specific adapters.
- A CLI for validating, building and installing skills.
- A compatibility and conformance test suite.

## 1. Research and requirements validation

Before implementation, independently investigate the latest official documentation for each target harness.

Do not assume the compatibility details below remain accurate. Verify current behavior and document discrepancies.

### Agent Skills

https://agentskills.io/specification

Investigate:
- Required and optional frontmatter.
- Directory conventions.
- Supporting files.
- Progressive disclosure.
- Metadata extension mechanisms.
- Validation requirements.

### Claude Code

https://code.claude.com/docs/en/skills

Investigate:
- Frontmatter extensions.
- Invocation policies.
- Context isolation and subagents.
- Tool permissions.
- Hooks.
- Dynamic context injection.
- Argument substitution.
- Project and personal skill discovery.

### OpenAI Codex

https://developers.openai.com/codex/skills/

Investigate:
- Skill discovery and locations.
- SKILL.md requirements.
- agents/openai.yaml.
- Invocation behavior.
- Tool dependencies.
- Argument passing.
- Agent delegation and execution semantics.

### Google Antigravity

Investigate the current official documentation for:
- Skill locations.
- Skill discovery.
- Frontmatter extensions.
- Slash command behavior.
- Agent configuration.
- Supporting resources.
- CLI versus IDE differences.

### Amazon Kiro

Investigate:
- Skill discovery and locations.
- SKILL.md compatibility.
- Argument substitution.
- Steering files.
- Custom agents.
- Powers.
- MCP integrations.
- Execution and permission mechanisms.

Produce a documentation-backed compatibility matrix identifying:
- Common capabilities.
- Harness-specific capabilities.
- Unsupported capabilities.
- Capabilities that can be approximated but not faithfully translated.

Do not silently treat approximate mappings as equivalent.

## 2. Canonical format

Use the existing Agent Skills SKILL.md format as the canonical representation.

Do not introduce a new instruction language.

A canonical skill should look approximately like:

```text
skills/
  code-review/
    SKILL.md
    scripts/
      review.sh
    references/
      checklist.md
      security.md
    assets/
      review-template.md
    adapters/
      claude-code.yaml
      codex.yaml
      antigravity.yaml
      kiro.yaml
```

The SKILL.md should remain directly usable by existing Agent Skills-compatible harnesses.

Harness-specific adapters are optional and should only be required when additional functionality needs to be translated.

### Canonical frontmatter example

```yaml
---
name: code-review
description: >-
  Reviews code changes for correctness, security,
  performance and maintainability.

license: MIT

compatibility: >-
  Requires repository read access and shell access.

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
  portable.network: "optional"
  portable.os: "linux,macos,windows"
---
```

All portable metadata must use namespaced keys under `portable.*`.

Use string values to remain compatible with Agent Skills frontmatter conventions.

The portable metadata specification must be versioned independently from the Agent Skills specification.

## 3. Portable metadata specification

Define a formal schema for the portable metadata.

Initially support the following categories.

### Identity

- `portable.version`
- `portable.type`

### Invocation

- `portable.invocation`
- `portable.argument-mode`

Support at least:
- Automatic invocation.
- Explicit invocation.
- Automatic-only invocation.
- Explicit-only invocation.
- Disabled invocation.

### Context and execution

- `portable.context`
- `portable.execution`
- `portable.timeout`
- `portable.concurrency`

Support concepts such as:
- Shared context.
- Isolated context.
- Foreground execution.
- Background execution.
- Delegated execution.

### Inputs and outputs

- `portable.inputs`
- `portable.outputs`

Define conventions for arguments, expected inputs and output artifacts.

### Capabilities

- `portable.capabilities`

Define abstract capability identifiers rather than harness-specific tool names.

Examples:
- filesystem-read
- filesystem-write
- shell
- search
- git
- network
- browser
- code-execution

Adapters should translate these abstract requirements into harness-specific mechanisms.

### Safety and execution constraints

- `portable.confirmation`
- `portable.side-effects`
- `portable.idempotency`
- `portable.failure-policy`
- `portable.security`
- `portable.network`
- `portable.os`

Define sensible enumerations and validation rules.

Avoid introducing fields that duplicate existing standard fields unnecessarily.

Document which fields are mandatory, optional and advisory.

## 4. Harness adapters

Implement an adapter architecture that translates canonical skills into native harness configurations.

Each adapter should:
1. Read the canonical SKILL.md.
2. Parse portable metadata.
3. Preserve the original instructions.
4. Generate native frontmatter and supporting configuration.
5. Map abstract capabilities to native capabilities where possible.
6. Report unsupported or lossy translations.
7. Avoid silently dropping important requirements.

### Claude Code adapter

Target:
- `.claude/skills/`

Translate supported concepts into:
- `disable-model-invocation`
- `user-invocable`
- `context`
- `agent`
- `model`
- `effort`
- `allowed-tools`
- `disallowed-tools`
- Hooks

Do not assume every portable execution mode has an exact Claude equivalent.

### Codex adapter

Target:
- `.codex/skills/`

Generate `agents/openai.yaml` where appropriate.

Support:
- Display metadata.
- Invocation policy.
- Default prompt.
- Tool dependencies where supported.

### Antigravity adapter

Target:
- `.agents/skills/`

Support:
- Standard skill discovery.
- `disable-slash-command`.
- Supported discovery configuration.

Account for differences between IDE and CLI discovery.

### Kiro adapter

Target:
- `.kiro/skills/`

Support:
- Standard skill discovery.
- Supported argument conventions.
- Integration with custom agents where appropriate.

Do not confuse skills with Kiro steering files or Powers. Preserve those as separate concepts.

### Adapter architecture

Adapters should be modular and independently testable.

Avoid hardcoding adapter behavior throughout the application.

Define a common adapter interface with methods conceptually equivalent to:

```typescript
interface HarnessAdapter {
  validate(skill: Skill): ValidationResult;

  build(skill: Skill): BuildResult;

  install(skill: Skill, target: InstallTarget): InstallResult;

  getCapabilities(): CapabilityMapping[];
}
```

Adapt this interface to the chosen implementation language.

## 5. CLI

Build a GoLang CLI named `respec`.

Proposed commands:

```bash
respec validate
respec validate skills/code-review

respec build
respec build --target claude
respec build --target codex

respec install claude
respec install codex
respec install antigravity
respec install kiro
respec install all

respec list
respec inspect code-review
respec compatibility code-review
```

### validate

Validate:
- Agent Skills specification compliance.
- Portable metadata schema compliance.
- Skill naming conventions.
- Required fields.
- Supporting resource references.
- Script existence and basic integrity.
- Invalid or conflicting metadata.
- Harness-specific constraints where applicable.

### build

Generate harness-specific skill packages.

Generated artifacts should be deterministic.

Building should never modify canonical source files.

### install

Install or symlink skills into the appropriate harness directories.

Support:
- Project-level installation.
- User-level installation.
- Installation into a custom directory.
- Updating previously installed skills.
- Removing generated artifacts without deleting canonical source.

Avoid destructive operations without appropriate safeguards.

### compatibility

Generate a compatibility report showing:
- Fully supported features.
- Approximate mappings.
- Unsupported features.
- Missing capabilities.
- Required manual configuration.

Use explicit statuses such as:

- `native`
- `translated`
- `approximate`
- `unsupported`

## 6. Conformance testing

This is a critical part of the project.

Build representative test skills that exercise different portability features.

At minimum:

1. Simple instruction-only skill.
2. Skill with supporting reference files.
3. Skill with scripts.
4. Skill with arguments.
5. Skill requiring filesystem read access.
6. Skill requiring filesystem write access.
7. Skill requiring shell access.
8. Skill requiring network access.
9. Skill with invocation restrictions.
10. Skill requiring isolated context or delegation.
11. Skill with confirmation requirements.
12. Skill with multiple supporting resources.

For each harness, test:
- Discovery.
- Explicit invocation.
- Automatic invocation where applicable.
- Argument handling.
- Resource loading.
- Script execution.
- Permission enforcement.
- Output consistency.

Where practical, automate these tests against installed harness CLIs.

Where automation is unavailable, provide a manual conformance test procedure.

Maintain a matrix documenting actual tested behavior versus theoretical compatibility.

## 7. Architecture principles

These principles are important and should guide implementation decisions.

### Single source of truth

Canonical SKILL.md files are authoritative.

Never require users to maintain four independent copies of a skill.

### Backwards compatibility

A basic canonical skill should remain directly usable in all four target harnesses without requiring the CLI.

### Progressive enhancement

Harness-specific functionality should be additive.

If a skill only uses standard Agent Skills features, it should not require adapter configuration.

### Semantic portability

Do not optimize for simply generating syntactically valid YAML.

Preserve the intended behavior of the skill.

If a target harness cannot reproduce a behavior, report the limitation.

### No harness-specific tool names in portable metadata

Use abstract capabilities and map them through adapters.

### Keep the format human-readable

Markdown and YAML should remain the primary authoring experience.

### Security

Treat scripts and supporting resources as potentially executable or untrusted.

Never automatically grant permissions just because a skill declares a capability.

Portable capability declarations express requirements, not authorization.

Do not silently weaken security policies when translating between harnesses.

## 8. Future extensibility

Do not overengineer the first release, but design for eventual support of:

- Additional coding agents.
- MCP server dependencies.
- Bundled tool integrations.
- Multi-skill packages.
- Skill dependency management.
- Version constraints.
- Skill registries.
- Remote skill distribution.
- Skill composition.
- Agent workflow orchestration.

Keep skills, tools/integrations and harness configuration as separate architectural concerns.

In particular, do not make MCP configuration a mandatory part of the initial skill specification.

## 9. Deliverables

Produce the following:

### A. Specification

A documented portable metadata specification, including:
- Schema.
- Enumerations.
- Required and optional fields.
- Examples.
- Compatibility rules.
- Versioning policy.

### B. Implementation

A working `respec` CLI with:
- Validation.
- Build.
- Installation.
- Compatibility reporting.

### C. Adapters

Working initial adapters for:
- Claude Code.
- Codex.
- Antigravity.
- Kiro.

### D. Examples

At least five example skills demonstrating different capabilities.

Include at least one skill that requires scripts and supporting references.

### E. Tests

Unit tests, integration tests and conformance fixtures.

### F. Documentation

Include:
- README.
- Getting started guide.
- Canonical format documentation.
- Portable metadata reference.
- Adapter documentation.
- CLI reference.
- Compatibility matrix.
- Contribution guide.

## 10. Implementation approach

Work incrementally.

Before writing substantial code:

1. Complete the documentation research.
2. Produce a concise architecture proposal.
3. Identify ambiguities in the portable metadata specification.
4. Propose the technology stack.
5. Establish a minimal viable implementation plan.

Then implement in phases:

**Phase 1 — Foundation**
- Project structure.
- Canonical format parser.
- Metadata schema.
- Validation.
- Example skills.

**Phase 2 — Adapters**
- Claude Code.
- Codex.
- Antigravity.
- Kiro.

**Phase 3 — CLI**
- Build.
- Install.
- Compatibility reporting.

**Phase 4 — Conformance**
- Test fixtures.
- Automated tests.
- Manual harness test procedures.

**Phase 5 — Documentation and polish**
- Complete documentation.
- Error handling.
- Packaging.
- Release readiness.

Prefer a small, maintainable implementation over a complicated framework.

Do not implement speculative features until the core portability model works.

## 11. Definition of done

The project is successful when:

1. A developer can create one canonical SKILL.md.
2. That skill can be installed into all four harnesses.
3. Supporting resources remain intact.
4. Standard skills work without requiring proprietary metadata.
5. Additional metadata is translated appropriately.
6. Unsupported features are explicitly reported.
7. The build process is deterministic.
8. Canonical files are never overwritten by generated output.
9. The compatibility matrix is backed by documentation or actual testing.
10. A developer can understand and extend the adapter architecture without needing to understand all four harnesses.

## Final instruction

Think of this project as a portability and compatibility layer for agent capabilities, not merely a YAML converter.

The existing Agent Skills standard should remain the foundation.

The value added by this project is a rigorously defined extension model, semantic translation between agent runtimes, and tooling that makes cross-harness skill development practical.

Prioritize correctness, simplicity, extensibility and transparency about compatibility limitations.