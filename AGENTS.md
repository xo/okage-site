# Rules for agents working on okage-site

This repository is the site of okage, at `https://okage.xoxo.sh`. It is a
static site built with Astro and Starlight. Its pages are Markdown files in
this repository. Its examples are Go programs in `examples/`, and okage draws
every image of the site. This file holds the rules that an agent can break
without noticing. The reasons are in the documents listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                              | Document                                                       |
| ----------------------------------------------------------------- | -------------------------------------------------------------- |
| Writing or changing a page, or adding an example                  | [docs/CONTENT.md](docs/CONTENT.md)                             |
| Moving to a new version of okage                                  | "A new version of okage" in [docs/CONTENT.md](docs/CONTENT.md) |
| Making the site easy to find, for people and for agents           | [docs/DISCOVERY.md](docs/DISCOVERY.md)                         |
| Building and serving the site                                     | [docs/DEPLOY.md](docs/DEPLOY.md)                               |
| The plan of the pages, and the questions open for the maintainers | [docs/PLAN.md](docs/PLAN.md)                                   |
| Planned work, and how to cite it                                  | [docs/BACKLOG.md](docs/BACKLOG.md)                             |
| Why something is the way it is                                    | [docs/decisions/README.md](docs/decisions/README.md)           |
| Setting up, checking a change, and the agent skills               | [CONTRIBUTING.md](CONTRIBUTING.md)                             |
| What the repository is, for a person                              | [README.md](README.md)                                         |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit generated files. `cmd/render` writes `public/examples/`,
   `public/inputs/`,
   `public/gallery/`, `public/og/`, `public/okage.png`, the icons in
   `public/`, `src/assets/okage.svg` and the JSON files of
   `src/data/generated/`. They are committed. Each build writes
   `src/data/generated/highlight.json`, which is not committed. Change the
   source, then run the program again.

2. A page is a `.md` file, never `.mdx`. Anything that is more than Markdown
   is a directive: `::program`, `::animation` or `::gallery`. A directive is
   in `src/lib/directives.mjs`, and gives both the HTML of the page and the
   Markdown of its twin (D3, D4).

3. A page never holds a copy of the code of an example. `::program` reads the
   files of `examples/`. A short fragment of Go in a page is fine, but it must
   use the API of okage as `go doc` shows it.

4. Every image of the site comes from okage (D8). The one exception is the
   player of lottie-web, which plays the Lottie file of an example next to the
   frames of okage (D10). An example writes the same
   bytes on every computer: no time, no temporary path, and no font of the
   system. The test of `internal/example` compares its outputs with the
   files of `public/examples/`.

5. Check each name of the API of okage with `go doc` before a page states it,
   and each fact about okage in `docs/STATUS.md` of okage. Do not state a
   number that okage does not state.

6. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics (D5). `scripts/check-dist.mjs` checks the built
   pages.

7. A new folder of pages needs a group in the sidebar in `astro.config.mjs`,
   in `src/lib/twins.ts` and in `src/components/Head.astro`.

8. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under
   `docs/`.

9. Backlog identifiers are append only. Never reuse a `W` number and never
   renumber one.

10. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact, and `pnpm-lock.yaml` is
    committed.

11. Do not change okage from here. If okage must change for a page, add an
    item to `docs/BACKLOG.md` and tell a maintainer.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. The title of a page names its task, as a person searches for it
(D6).

Do not name a maintainer in a page, a document or a comment. Write "the
maintainer" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet` and `go test`, which runs each example. Then it runs
the tests of `src/lib/`, prettier, `astro check`, the build, and a check of
the built pages. It prints one verdict on its last line.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./cmd/...`, `./internal/...` and `./examples/...`, and never
`./...`.

## Sibling repositories

| Repository               | What it holds                                                      |
| ------------------------ | ------------------------------------------------------------------ |
| `xo/okage`               | the module that the site documents. `go.mod` pins its release      |
| `xo/transit`             | the Go grammar and the style `onedark` that color the Go code (D7) |
| `chromedp/chromedp-site` | the site that this one follows (D1)                                |
| `xoxo/infra`             | the infrastructure that serves the site (D9)                       |
