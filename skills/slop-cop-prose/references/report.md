# Report fields and exit codes

JSON fields that matter in the loop:

| Field                | Meaning                                                                                        |
| -------------------- | ---------------------------------------------------------------------------------------------- |
| `ran`                | Always `true`; its presence is the marker of a completed run.                                  |
| `version`, `binary_path` | The build that produced the report. Read them when a rule ID or flag surprises you.        |
| `violations`         | One entry per hit, with `ruleId`, `startIndex` and `endIndex` as UTF-8 byte offsets, `matchedText`, and on LLM-backed rules `explanation` and `suggestedChange`. |
| `counts_by_rule`     | Empty when the draft is clean.                                                                 |
| `rules`              | Fix guidance once per fired rule ID, as `name`, `category`, `tip`, and `rewriteHint`. Absent when nothing fired. |
| `llm_effort`, `llm`  | What the semantic tiers resolved to and whether each pass ran; `llm.<tier>.error` names a failure. |
| `config`             | The `.slopcop.toml` that filtered the run, when one applied.                                   |
| `readability`        | An advisory Flesch estimate over at least 100 words of prose. Track it across revisions; it gates nothing. |

The `rules` sidecar is the general answer to how a rule gets fixed. The
tables under [Revise](revise.md) cover the rules that fire most; for any other
ID, follow the sidecar's `tip`.

Exit codes:

| Code | Meaning                                                              |
| ---- | -------------------------------------------------------------------- |
| 0    | Completed, clean or with violations. `--strict` is opt-in.           |
| 1    | Completed with violations under `--strict`.                          |
| 2    | IO error, including a `--config` path that does not exist.           |
| 3    | An explicit LLM pass (`--llm`, `--llm-deep`, `--llm-effort=low\|high`) failed. Auto-enabled passes fail open instead. |
| 4    | A bad flag, `--lang`, `--standard`, `$SLOP_COP_LLM` value, config key, or rule ID. |
