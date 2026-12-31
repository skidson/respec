---
name: 06-filesystem-write
description: Skill requiring filesystem-write capability to update local files.
metadata:
  portable.version: "1"
  portable.type: "workflow"
  portable.capabilities: "filesystem-read,filesystem-write"
  portable.side-effects: "local"
  portable.idempotency: "idempotent"
---

# Filesystem Write

Create or update the requested output file in the workspace.
