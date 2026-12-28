# Revise by rule

Fix google-layer hits first, since that layer defines the
house style. These are the rules that fire most on ordinary prose:

| Rule ID                    | Fix                                                                                      |
| -------------------------- | ---------------------------------------------------------------------------------------- |
| `reader-address-person`    | Address the reader as `you`; keep `the user` for the reader's own end users, and drop `we` and `let's` from procedures. |
| `passive-by-agent`         | Put the actor in front of the verb, so `X is validated by the server` becomes `The server validates X`. |
| `impersonal-recommendation`| Give the advice an owner with `We recommend that you ...`; use `must` for a requirement and `can` for an option. |
| `trivializing-difficulty`  | Delete `simply`, `easy`, `just`, `merely`, `quickly`; if effort matters, give a number instead. |
| `future-tense-behavior`    | Write the present tense: `the server returns a 200`, never `will return`.                |
| `time-bound-qualifier`     | Delete `currently` and `at present`; name the version or the date when the claim is bound to one. |
| `superlative-product-claim`| Replace the superlative with a scoped, sourced comparison, or describe the behavior instead. |
| `heading-sentence-case`    | Capitalize the first word and proper nouns only, so `Getting Started With The API` becomes `Get started with the API`. |
| `vague-link-text`          | Replace `click here` and `this document` with the destination's title.                   |
| `plain-word-swap`          | Use the everyday word: `use`, `start`, `run`, `so`, `before`, `help`.                    |
| `multiword-for-single-word`| Collapse the stock phrase, so `has the ability to` becomes `can` and `a number of` becomes `some`. |
| `latin-abbreviation`       | Write `that is` for `i.e.` and `for example` for `e.g.`, and finish the list instead of trailing off with `etc.` |
| `serial-comma`             | Put a comma before the `and` or `or` introducing the last item.                          |

Then fix slop-layer hits, applying the canonical fix for each
high-signal rule:

| Rule ID                  | Fix                                                                                    |
| ------------------------ | -------------------------------------------------------------------------------------- |
| `elevated-register`      | Replace `utilize` with `use`, `commence` with `start`, `facilitate` with `help`, `demonstrate` with `show`. |
| `filler-adverbs`         | Delete sentence-opening `importantly`, `essentially`, `fundamentally`, `ultimately`; the sentence must earn its own emphasis. |
| `hedge-stack`            | Keep at most one hedge per sentence; commit to the claim.                              |
| `em-dash-pivot`          | Replace the em-dash with the mark it stands in for, usually a period or a comma.       |
| `negation-pivot`         | Rewrite `not X, but Y` as one direct positive claim.                                   |
| `metaphor-crutch`        | Cut clichés like `north star`, `game changer`, `deep dive`; say the thing plainly.     |
| `important-to-note`      | Delete the phrase and let the point speak for itself.                                  |
| `throat-clearing`        | Delete the preamble paragraph entirely and open on the substance.                      |
| `sycophantic-frame`      | Delete the compliment and answer the question directly instead.                        |

Then fix base-layer hits, without introducing new google or slop hits:

| Rule ID            | Fix                                                                          |
| ------------------ | ---------------------------------------------------------------------------- |
| `long-sentence`    | Split past 40 words, at a joint the sentence already has.                    |
| `long-paragraph`   | Break the paragraph at the point where its second idea starts.               |
| `passive-voice`    | Put the actor in front of the verb, as in `the analyzer generates the report`. |
| `padded-verb`      | Cut `allows you to` and `is able to` down to the bare verb.                  |
| `nominalization`   | Use the verb the noun buries, so `make a decision` becomes `decide`.         |
| `missing-hyphen`   | Hyphenate the compound that modifies a noun, as in `a command-line tool`.    |
| `expletive-opener` | Promote the real subject, so `there are two ways` becomes `you can run it two ways`. |
