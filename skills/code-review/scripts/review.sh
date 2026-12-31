#!/usr/bin/env bash
set -euo pipefail

echo "=== Git Status ==="
git status --short

echo "=== Diff Stat ==="
git diff --stat
