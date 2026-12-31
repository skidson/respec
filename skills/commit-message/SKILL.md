---
name: commit-message
description: >-
  Drafts clear Conventional Commit messages from staged or unstaged changes.
  Use when preparing a git commit message.
license: MIT
---

# Conventional Commit Message

Inspect the staged diff and write a concise Conventional Commit message:

```text
<type>(<scope>): <imperative summary under 72 chars>

<optional body explaining why the change was made>
```

Allowed types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `perf`, `ci`.
