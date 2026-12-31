---
name: 11-confirmation-required
description: Skill with destructive side effects requiring explicit user confirmation.
metadata:
  portable.version: "1"
  portable.type: "automation"
  portable.invocation: "explicit"
  portable.capabilities: "filesystem-write,shell"
  portable.confirmation: "before-destructive-actions"
  portable.side-effects: "destructive"
  portable.failure-policy: "ask-user"
---

# Confirmation Required

Before performing any destructive action, list the exact targets and ask the user for explicit confirmation.
