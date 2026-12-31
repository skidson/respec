# CLI Reference

```text
respec <command> [flags] [arguments]
```

## Commands

### `respec validate`

Validate canonical skills against the Agent Skills specification, Portable Metadata v1 schema, supporting resource references, script integrity, and optional harness-specific constraints.

```bash
respec validate
respec validate skills/code-review
respec validate --target claude skills/audit-api
respec validate --json
```

Flags:
- `--target <harness>`: Also run harness-specific validation (`claude`, `codex`, `antigravity`, `kiro`).
- `--json`: Emit structured JSON output.

### `respec build`

Deterministically build harness-specific skill packages without modifying canonical source files.

```bash
respec build
respec build --target claude
respec build --target codex --out ./dist skills/code-review
```

Flags:
- `--target <harness|all>`: Target harness (default: `all`).
- `--out <dir>`: Output root directory (default: `./dist`).

### `respec install`

Install built skills into project, user, or custom harness directories. Tracks managed files via `.respec-manifest.json` and refuses to overwrite unmanaged directories unless `--force` is passed.

```bash
respec install claude
respec install codex
respec install antigravity
respec install kiro
respec install all
respec install claude --scope user skills/code-review
respec install kiro --scope custom --dir /tmp/custom-skills skills/code-review
respec install all --symlink --dry-run
```

Flags:
- `--scope <project|user|custom>`: Installation scope (default: `project`).
- `--dir <path>`: Project root (for `project` scope) or explicit skills directory (for `custom` scope).
- `--symlink`: Symlink directly to the canonical skill directory when no files are modified by the adapter.
- `--force`: Overwrite an existing unmanaged destination directory.
- `--dry-run`: Print planned install actions without writing to disk.

### `respec uninstall`

Remove previously installed respec-managed skills without deleting canonical source files.

```bash
respec uninstall all code-review
respec uninstall claude --scope user code-review
```

### `respec list`

List all canonical skills discovered in `./skills` (or a specified directory).

```bash
respec list
respec list testdata/conformance
```

### `respec inspect`

Display parsed frontmatter, portable metadata, supporting resources, and adapter overrides for a skill.

```bash
respec inspect code-review
respec inspect skills/code-review
```

### `respec compatibility`

Generate a cross-harness compatibility report showing `native`, `translated`, `approximate`, and `unsupported` statuses, missing capabilities, and required manual steps.

```bash
respec compatibility code-review
respec compatibility code-review --target codex
respec compatibility code-review --json
```
