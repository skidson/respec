---
name: code-change
description: >-
  Implements requested code changes and automatically prepares a local git
  commit using the commit-message skill for small, self-contained changes.
  Use when the user asks for a code modification, bug fix, or small feature.
license: MIT
compatibility: Requires workspace read/write access and git.
metadata:
  version: "1.0.0"
  author: "respec-examples"
  portable.version: "1"
  portable.type: "workflow"
  portable.invocation: "auto,explicit"
  portable.argument-mode: "trailing-text"
  portable.context: "shared"
  portable.execution: "foreground"
  portable.inputs: "change-request"
  portable.outputs: "code-diff,local-commit"
  portable.capabilities: "filesystem-read,filesystem-write,shell,git"
  portable.confirmation: "before-destructive-actions"
  portable.side-effects: "local"
  portable.network: "none"
---

# Code Change

## Workflow

1. **Assess Scope**
   - Assume the user's request is a small, self-contained change by default (e.g., a localized bug fix, small feature, refactor, config tweak, or test update).
   - Treat it as part of a larger change only when there are clear indicators (e.g., the user mentions it is one step of a multi-part task, there are already unrelated in-progress edits in the working tree, or the change spans an incomplete multi-step plan).

2. **Implement and Verify**
   - Make the requested code changes cleanly and minimally.
   - Run relevant tests or checks to verify the change works as expected.

3. **Create a Local Commit (Small Changes)**
   - If the change is small and self-contained:
     1. Stage only the files modified for this request (`git add <files>`).
     2. Use the `commit-message` skill to draft a Conventional Commit message from the staged diff.
     3. Create a local commit (`git commit -m "..."`). Do **not** push to any remote unless explicitly asked.

4. **Follow Up on Larger Changes**
   - If the request appears to be part of a larger change, leave the changes uncommitted and ask the user as a follow-up whether they would like you to create a local commit (using the `commit-message` skill) for this step.
