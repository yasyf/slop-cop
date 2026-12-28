# Suppress a rule

A rule that keeps firing on a construction the house style mandates, such as
`colon-elaboration` on a required `Context:` label, belongs in a
`.slopcop.toml`, not in a fresh argument every session. slop-cop walks up from
the input path to find one, `--config` overrides discovery, and the report's
`config` field names the file that applied. The schema, with `disable`,
`enable_only`, and per-glob `[[overrides]]`, is in the README under
[Suppress rules with .slopcop.toml](../../../README.md#suppress-rules-with-slopcoptoml).
A suppressed rule never reaches the semantic tiers' prompt either. An unknown
rule ID in the file exits 4 naming it.
