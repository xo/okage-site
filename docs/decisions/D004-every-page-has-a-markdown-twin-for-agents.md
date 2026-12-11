# D4. Every page has a Markdown twin for agents

Status: Proposed.

Coding agents and AI assistants read the site as well as people. For each
page, `src/pages/[...slug].md.ts` serves its Markdown at its address with
`.md`, with each directive replaced by Markdown. `/llms.txt` lists the twins
in the form of https://llmstxt.org, and `/llms-full.txt` holds every twin in
one file. Each page links its twin in its head with
`<link rel="alternate" type="text/markdown">`.

A twin names the address of its page and the version of okage that its code
uses. The server sends a twin with the header `Link: <page>; rel="canonical"`,
so a search engine indexes the page and not the twin. docs/DEPLOY.md names
the headers.

The models consulted on 2026-12-11 agreed that the twins and `llms.txt` cost
little. GPT-6 Astra added that no search engine is known to rank a site
higher for them. They help an agent that fetches the site.
