# D2. Astro and Starlight build a static site

Status: Proposed.

The site is static. Astro and Starlight build it into `dist/`, and its pages
are Markdown files in `src/content/docs/`. This is the setup of
chromedp-site, which the maintainer named as the pattern. Starlight gives
the sidebar, the search, the dark and light themes, the canonical address of
each page and the sitemap.

chromedp-site also has a web editor, Sveltia CMS at `/admin/`. This site has
none for now. The pages are short, and the examples are Go programs that a
person edits in the repository. Question 1 of `docs/PLAN.md` asks whether to
add it.
