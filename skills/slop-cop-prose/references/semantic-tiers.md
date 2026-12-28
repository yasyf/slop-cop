# Semantic tiers

Two LLM passes layer on top of the 178 client-side rules, selected with
`--llm-effort=off|low|high|auto`. `auto` is the default and resolves to
`low` when the `codex` CLI is on `$PATH`, else `off`.

| Effort | Passes run          | Rules added                                                                                                      |
| ------ | ------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `off`  | none                | none                                                                                                             |
| `low`  | sentence tier       | 40 rules. The slop layer's `balanced-take`, `unnecessary-elaboration`, `grandiose-stakes`, `empathy-performance`, `sycophantic-frame`, `throat-clearing`, `pivot-paragraph`, `historical-analogy`, `false-vulnerability`, and `triple-construction`; the base layer's `agentless-passive`; and 29 google rules covering comma placement, ambiguous pronouns and demonstratives, noun stacks, jargon, and register. |
| `high` | sentence + document | The `low` set plus 8 rules. `dead-metaphor`, `one-point-dilution`, `fractal-summaries`, the base layer's `term-consistency`, and the google layer's `repeated-procedure`, `unrecommended-option-menu`, `audience-consistency`, and `undefined-jargon`. |

`slop-cop rules --llm-only` lists every LLM rule with its tier.

| Control                  | Effect                                                   |
| ------------------------ | -------------------------------------------------------- |
| `--llm-effort=<level>`   | The underlying control; wins over everything below.      |
| `--no-llm`               | `--llm-effort=off`. Wins over `--llm` and `--llm-deep`.  |
| `--llm-deep`             | `--llm-effort=high`.                                     |
| `--llm`                  | `--llm-effort=low`.                                      |
| `$SLOP_COP_LLM`          | The same four values; applies when no flag does. A bad value exits 4. |

Both detection tiers run `gpt-5.6-luna:low` through the `codex` CLI, with a
45s budget per sentence-pass chunk and 90s for the document pass. `rewrite`
and `plainify` run the `claude` CLI. Neither needs an API key. An
auto-enabled pass that fails, whether codex is missing, logged out, rate
limited, or timing out, is skipped. The report carries the client-side
results, `llm.<tier>.ran` is `false`, and `llm.<tier>.error` names the
cause. An explicitly requested pass that fails exits 3.
