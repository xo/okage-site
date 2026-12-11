# D11. GitHub Pages serves the site

Status: Decided.

The maintainer turned on GitHub Pages for the site on 2026-12-11. The
workflow `.github/workflows/site.yml` runs the local check on each push to
`main`. Then it publishes `dist/` to GitHub Pages. The source of GitHub
Pages is "GitHub Actions", and `public/CNAME` holds the domain
`okage.xoxo.sh`. chromedp-site publishes the same way.

GitHub Pages cannot send the headers of items 3, 4 and 6 of
[docs/DEPLOY.md](../DEPLOY.md). A proxy in front of it can add them later.
