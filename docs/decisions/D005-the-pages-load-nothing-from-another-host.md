# D5. The pages load nothing from another host

Status: Proposed.

A page loads no font, script, style, image or analytics from another host,
as on chromedp-site. Each image is a file of this site. A link that a reader
follows is not a load. `scripts/check-dist.mjs` checks the built pages, the
style sheets and the SVG files of `dist/`, and `scripts/precommit.sh` runs
it.
