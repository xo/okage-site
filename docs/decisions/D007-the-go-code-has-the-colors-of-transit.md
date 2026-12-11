# D7. The Go code has the colors of transit

Status: Proposed.

The Go code of the site has the colors of the Go grammar of transit and its
style onedark, as on chromedp-site. `cmd/highlight` colors each Go text, and
`scripts/prepare.mjs` runs it before each build and writes
`src/data/generated/highlight.json`. The other code blocks use the theme
`one-dark-pro` of Expressive Code. transit is in the same module as the
examples, because okage and transit need the same Go.
