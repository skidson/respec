---
name: audit-api
description: >-
  Audits HTTP API handlers for authentication, input validation, and OWASP API
  Security risks in an isolated read-only pass.
license: MIT
metadata:
  version: "1.0.0"
  portable.version: "1"
  portable.type: "workflow"
  portable.invocation: "auto,explicit"
  portable.argument-mode: "trailing-text"
  portable.context: "isolated"
  portable.execution: "delegated"
  portable.inputs: "directory"
  portable.outputs: "audit-report"
  portable.capabilities: "filesystem-read,search"
  portable.side-effects: "none"
  portable.security: "workspace-trusted"
  portable.network: "none"
---

# API Security Audit

1. Review [owasp-api.md](./references/owasp-api.md).
2. Scan route definitions and middleware in the target directory.
3. Report findings with file paths and remediation steps without modifying code.
