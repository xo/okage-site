# D1. Every xo site is set up for coding agents the same way

Status: Proposed.

This repository has the standing rules of the `xo` repositories (okage D2,
dbmeta D110). An agent stages a change for review. It loads the
`simple-english` skill for text that a person reads, and the `go-pedantry`
skill for Go code. The
skills are in `.agents/skills/` and `.claude/skills/`, and
`skills-lock.json` pins them. `CLAUDE.md` holds one line that imports
`AGENTS.md`.

The layout follows chromedp-site, the site of chromedp, which the maintainer
named as the pattern on 2026-12-11. The root holds four documents, and every
other document is under `docs/`.
