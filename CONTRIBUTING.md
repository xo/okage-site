# Contributing

This file says how to set up the repository and how to check a change.
[AGENTS.md](AGENTS.md) holds the rules, and they hold for a person too.

The repository takes no issues and no pull requests. To report a problem
or to suggest a change, start a discussion in the
[discussions of okage-site](https://github.com/xo/okage-site/discussions).

## Set up

You need Node.js 22.23.4 or later, pnpm 12.26.0 and Go 1.27.3 or later.

```sh
pnpm install
pnpm run dev
```

The dev server is at `http://localhost:4321`.

## Change a page or an example

[docs/CONTENT.md](docs/CONTENT.md) says how to write a page, add an example,
change the gallery and move to a new version of okage.

## Check a change

```sh
bash scripts/precommit.sh
```

The last line says `PASS` or names each step that failed. The workflow of
`.github/workflows/site.yml` runs the same check for each push.

## Agent skills

The skills `simple-english` and `go-pedantry` are in `.agents/skills/` and
`.claude/skills/`, and `skills-lock.json` pins them (D1). They are copies of
the skills of chromedp-site. To update a skill, copy the new version into
both folders and update its hash in `skills-lock.json`.
