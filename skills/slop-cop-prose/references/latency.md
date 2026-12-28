# Latency

| Work                                       | Cost                                   |
| ------------------------------------------ | -------------------------------------- |
| Client-side rules (`--no-llm`)             | About 0.3s.                            |
| Sentence tier, the default with `codex` on `$PATH` | Adds about 10s. That is the provider's floor; slop-cop adds nothing measurable to it. |
| Document tier (`--llm-deep`)               | Adds about 7s more.                    |

`--llm-effort`, its aliases, and `$SLOP_COP_LLM` are the only variables that
move latency. Reading from stdin against a path, `--lang`, `--format`,
`--lines`, and the size of a normal draft make no measurable difference. A
remembered "stdin is slow" or "slop-cop hangs" comes from a run that carried
the sentence tier. Before acting on any such memory, probe:

```bash
printf 'Probe.\n' | "$SLOP_COP" check --no-llm --format=compact -
```

That answers in under a second. If it does not, the binary or the machine is
the problem, never the input form.
