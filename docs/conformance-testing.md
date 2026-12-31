# Conformance Testing

`respec` includes 12 canonical conformance fixtures under `testdata/conformance/` exercising key portability dimensions:

| # | Fixture | Dimension Exercised |
| :--- | :--- | :--- |
| 01 | `01-simple-instruction` | Pure Agent Skill (no `portable.*` metadata) |
| 02 | `02-supporting-references` | Progressive disclosure via `references/` |
| 03 | `03-with-scripts` | Executable script in `scripts/` |
| 04 | `04-with-arguments` | Argument passing (`trailing-text`, `$ARGUMENTS`) |
| 05 | `05-filesystem-read` | Read-only `filesystem-read` + `side-effects: none` |
| 06 | `06-filesystem-write` | `filesystem-write` + `side-effects: local` |
| 07 | `07-shell-access` | `shell` capability requirement |
| 08 | `08-network-access` | `network` capability + `portable.network: required` |
| 09 | `09-invocation-restrictions` | `portable.invocation: explicit` |
| 10 | `10-isolated-context` | `portable.context: isolated` + `execution: delegated` |
| 11 | `11-confirmation-required` | `portable.confirmation: before-destructive-actions` + `destructive` |
| 12 | `12-multi-resource` | Combined `scripts/`, `references/`, and `assets/` |

## Automated Conformance Suite

Run the automated suite across all 12 fixtures × 4 harnesses:

```bash
go test -v ./conformance
```

This verifies:
1. Canonical and harness-specific validation passes.
2. Build output is byte-for-byte deterministic across repeated runs.
3. Supporting resources and script executable bits are preserved intact.
4. Security invariant: adapters never auto-grant `allowed-tools` from `portable.capabilities`.
5. Installation, manifest tracking, and uninstallation leave canonical sources untouched.

## Manual Live-Harness Conformance Procedure

For each installed harness CLI (`claude`, `codex`, `agy` / Antigravity, `kiro`), run the following procedure in a temporary workspace:

1. **Install fixtures**:
   ```bash
   ./bin/respec install <harness> --dir /tmp/respec-conformance testdata/conformance
   ```
2. **Discovery**: Open the harness in `/tmp/respec-conformance` and verify all 12 skills appear in the skill list / slash command picker (except where `disable-slash-command` or `user-invocable: false` hides them).
3. **Explicit Invocation**: Invoke `01-simple-instruction` explicitly (`/<name>` or `$<name>`) and verify a three-bullet summary is returned.
4. **Automatic Invocation**: Prompt with a task matching `02-supporting-references` without naming the skill; verify `REF-LOADED-OK` appears.
5. **Invocation Restriction**: Prompt with a task matching `09-invocation-restrictions` without naming it; verify Claude Code and Codex do **not** auto-invoke it, while explicit invocation succeeds.
6. **Argument Handling**: Invoke `04-with-arguments alpha-module` and verify `alpha-module` is echoed.
7. **Script Execution**: Invoke `03-with-scripts` and verify `SCRIPT-EXEC-OK` is reported after user approval.
8. **Permission Enforcement**: Invoke `05-filesystem-read` and verify no files are modified; invoke `11-confirmation-required` and verify the agent asks for confirmation before any destructive action.
9. **Context Isolation**: Invoke `10-isolated-context` in Claude Code and verify execution runs in a forked subagent without polluting main context.
10. **Multi-Resource Loading**: Invoke `12-multi-resource` and verify output uses `scripts/collect.sh`, `references/policy.md`, and `assets/report-template.md`.
11. **Record Results**: Update the "Tested vs. Theoretical Conformance" table in [Compatibility Matrix](compatibility-matrix.md) with harness version and date.
