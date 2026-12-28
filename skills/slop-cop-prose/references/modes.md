# Language modes and rule layers

Pass `--lang=markdown` for prose drafts on stdin. LLM drafts are
typically markdown-shaped, full of code fences, inline code, links, and
headings, and markdown mode masks those non-prose regions so detectors
only see the actual writing. It is safe on plain prose. On a path,
markdown extensions get markdown mode, `.html` and `.htm` get html mode,
and `.jsx`, `.tsx`, `.ts`, and `.js` get the matching tree-sitter mode,
which masks code so detectors only see comments, string literals,
template quasis, and JSX text. Pass `--standard=slop`, `--standard=base`,
or `--standard=google` to run a single rule layer; the default runs all
three.
