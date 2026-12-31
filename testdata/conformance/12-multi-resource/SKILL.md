---
name: 12-multi-resource
description: Skill combining scripts, references, and asset templates.
metadata:
  portable.version: "1"
  portable.type: "workflow"
  portable.capabilities: "filesystem-read,shell"
  portable.inputs: "workspace"
  portable.outputs: "status-report"
---

# Multi-Resource Skill

1. Run `scripts/collect.sh`.
2. Apply rules from [policy.md](./references/policy.md).
3. Format output using [report-template.md](./assets/report-template.md).
