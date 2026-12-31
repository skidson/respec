---
name: code-review
description: >-
  Reviews code changes for correctness, security,
  performance and maintainability. Use when reviewing diffs,
  pull requests, or staged changes.
license: MIT
compatibility: >-
  Requires repository read access, git, and shell access.
metadata:
  version: "1.0.0"
  author: "respec-examples"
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

Review the requested changes thoroughly and report findings using [review-template.md](./assets/review-template.md).

## Workflow

1. Run `scripts/review.sh` to inspect the current git diff and changed files.
2. Evaluate correctness and maintainability using [checklist.md](./references/checklist.md).
3. Check for security issues using [security.md](./references/security.md).
4. Summarize findings grouped by severity (Blocker, Major, Minor, Nit) without modifying files.
