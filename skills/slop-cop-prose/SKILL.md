---
name: slop-cop-prose
description: Detects and fixes LLM-generated prose tells and plain-language clarity problems using the slop-cop CLI. Triggers whenever the user asks the agent to write, draft, revise, polish, or edit natural-language prose (blog posts, docs, PR descriptions, commit messages, release notes, marketing copy, emails). The agent pipes its own draft through `slop-cop check -`, revises against the violation report, and delivers only the cleaned result.
allowed-tools: Bash(slop-cop:*), Bash(bash:*), Read
---

# Slop Cop (prose)

Before returning a piece of prose to the user, whether a blog paragraph, a
doc, a PR description, a commit message, a release note, or an email, run it
through `slop-cop` and revise. The check covers 226 rules in three layers. The
google layer is the house style, 169 rules ported from the Google developer
documentation style guide, covering voice, tense, headings, links,
punctuation, and word choice. The slop layer's 48 rules catch LLM writing
tells such as overused intensifiers, filler adverbs, negation pivots, em-dash
abuse, throat-clearing, and hedge stacks. The base layer's nine rules catch
plain-language clarity problems such as 40-word sentences, padded verbs, and
passives that demote their actor, and those fire on human-sounding prose just
as readily.

Where the google layer and an older rule disagree, the google layer wins the
span it matched, and the older rule keeps firing everywhere else. You do not
have to arbitrate that; slop-cop already has.

This is a **self-review** loop. The draft and the review tool are both
yours; the user sees only the revised result.

Writing always runs on fable; never delegate the draft or the revision to a
down-routed subagent. Inherit the session model or pass `model: fable`.

## When to run

Run this skill whenever the user asks you to write or draft prose, from blog
posts and docs to marketing copy, summaries, and emails. Run it too when the
ask is to revise, polish, edit, or shorten existing prose, or to produce a
PR description, commit message, changelog entry, or release notes.

Skip it for code, SQL, JSON, YAML, configs, shell commands, and other
non-prose artifacts, for single-sentence acknowledgements such as a bare
"Done.", and for content the user explicitly wants preserved verbatim.

## Resolve the binary

Resolve once per session, in this order, and verify the result before you
trust it.

1. `${CLAUDE_PLUGIN_ROOT}/bin/slop-cop`, or `${CURSOR_PLUGIN_ROOT}/bin/slop-cop`
   in Cursor. That committed wrapper execs the release pinned in
   `bin/slop-cop.binrun` through binrun, downloading and caching it on first
   call, so it always runs the version this skill documents.
2. `slop-cop` on `$PATH`, for CI, scripting, or a standalone install.

When both variables are unset, the plugin root is the directory two levels
above this file.

```bash
PLUGIN_ROOT="${CLAUDE_PLUGIN_ROOT:-${CURSOR_PLUGIN_ROOT:-}}"
if [ -x "${PLUGIN_ROOT}/bin/slop-cop" ]; then
  SLOP_COP="${PLUGIN_ROOT}/bin/slop-cop"
else
  SLOP_COP=slop-cop
fi
"$SLOP_COP" --version
```

`--version` prints one bare version line. A binary that answers
`unknown flag: --version` and exits 2 predates this skill: it has no google
layer, no `--strict`, no `--format=compact`, and none of the report fields
described below. Discard it and resolve again. The first report you read
must carry `ran`, `version`, and `binary_path`.

- Never take a binary from a plugin data directory such as
  `~/.claude/plugins/data/<plugin>/bin`. Data directories persist across
  plugin versions and hold downloads from older packaging schemes; the plugin
  root the wrapper lives under is a `plugins/cache` directory. When
  `binary_path` lands under `plugins/data`, discard it and resolve again.
- Never hardcode a discovered absolute path into a later command or a memory
  note; that includes `binary_path`. Re-resolve from the plugin root every
  session.
- A rule ID you do not recognize, or a flag rejected as unknown, is a version
  mismatch, not a broken tool. Compare the report's `version` with
  `version.static` in `${PLUGIN_ROOT}/bin/slop-cop.binrun`.

## Read a report

Default to `--format=compact`. It prints one line per violation, then a
`counts` trailer:

```text
ruleId<TAB>line:col<TAB>matchedText
counts<TAB>ruleId=n ruleId=n
```

Line and column are 1-based, and a clean run prints the trailer alone. Use
the JSON report, `--format=json` or no flag, when you need byte offsets,
`suggestedChange`, the `llm` outcome, or the `rules` sidecar.

A killed or crashed run leaves empty stdout, and without `--strict` its exit
code matches a clean pass. The payload is the only marker of a completed run,
so test for the marker, never for a byte count or an exit code.

| Format    | Marker of a completed run                |
| --------- | ---------------------------------------- |
| JSON      | The `ran` field is present.              |
| `compact` | The `counts` trailer line is present.    |

Empty stdout, or `exit 137`, means an unchecked draft, never a clean one.
Run the check again.

For every JSON field, the `rules` sidecar, and the exit codes, read
[references/report.md](references/report.md).

## Loop

1. **Draft.** Write the prose the user asked for.

2. **Check, client-side only.** Iterate with `--no-llm`; the semantic tier
   runs once, in step 5.

   ```bash
   printf '%s' "$DRAFT" | "$SLOP_COP" check --lang=markdown --no-llm --format=compact -
   ```

   For a file, pass its path and let the extension pick the mode:

   ```bash
   "$SLOP_COP" check docs/guide.md --no-llm --format=compact
   ```

   For an edited section, or a PR body you patched in place, add `--lines`.
   Detectors still scan the whole document for context; the report keeps
   only violations that begin in the range. Post-filtering the JSON with
   `jq` does the same job slower:

   ```bash
   "$SLOP_COP" check docs/guide.md --lines 40:80 --no-llm --format=compact
   ```

   Before you pick `--lang` for a file that is not markdown, or narrow the
   run to one rule layer with `--standard`, read
   [references/modes.md](references/modes.md).

3. **Revise.** Read [references/revise.md](references/revise.md) for the
   fix to each rule that fires most, layer by layer.

   Each violation's `matchedText` tells you exactly what to change. For a
   rule ID outside these tables, read `rules.<id>.tip` in the JSON report.
   On LLM-backed rules, `suggestedChange` may propose a replacement; use it
   when present.

4. **Loop.** Re-run the `--no-llm` check on the revised draft, google layer
   before slop layer before base layer each pass, and never trade a fix in
   one layer for a new violation in another. The layers leave a wide
   corridor: `staccato-burst` fires on a run of three or more sentences of 8
   words or fewer, and `long-sentence` fires past 40 words, so sentences of 9
   to 40 words are safe ground. Treat the band as a floor and a ceiling,
   never as a target length. Cap the loop at four passes; when a pass fails to
   reduce the total violation count, stop and deliver the previous text. Stop
   earlier once the `counts` trailer is bare or the only remaining hits are
   intentional stylistic choices you can justify.

5. **Semantic pass, once.** Run the final draft without `--no-llm`, in JSON
   so you can read the outcome:

   ```bash
   printf '%s' "$DRAFT" | "$SLOP_COP" check --lang=markdown -
   ```

   With `codex` on `$PATH` the default `--llm-effort=auto` resolves to `low`
   and runs the sentence tier; `llm.sentence.ran` confirms it, and
   `llm.sentence.error` explains a skip. Fix its hits, then confirm with one
   more `--no-llm` compact check that the fixes introduced no client-side
   hits. Running the semantic tier inside the revision loop costs about 10s
   per pass for findings that rarely change between drafts; running it once
   here costs 10s per document.

6. **Deliver.** Return the revised prose to the user. Do not paste the
   report unless the user explicitly asks for it. Do not announce the loop;
   the point is that the result reads clean, not that the process happened.

## When you need more

| Read | When |
| ---- | ---- |
| [references/latency.md](references/latency.md) | A run feels slow, or you remember stdin being slow or slop-cop hanging. |
| [references/semantic-tiers.md](references/semantic-tiers.md) | You pick an `--llm-effort` level, or read `llm.<tier>.ran` or `llm.<tier>.error`. |
| [references/suppress.md](references/suppress.md) | A rule keeps firing on a construction the house style mandates. |
| [references/plainify.md](references/plainify.md) | You write a plain-English twin with `slop-cop plainify`. |
| [references/worked-example.md](references/worked-example.md) | You want one draft taken through the loop end to end. |
