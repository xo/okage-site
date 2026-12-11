---
title: For agents
description: How a coding agent or an AI assistant reads this site. Each page has a Markdown twin, /llms.txt lists them, and /llms-full.txt holds every page in one file.
sidebar:
  order: 2
---

This site gives each page as Markdown, for coding agents and AI assistants.

| Address | What it holds |
| --- | --- |
| [/llms.txt](/llms.txt) | The index of the site, with a link to the Markdown of each page |
| [/llms-full.txt](/llms-full.txt) | Every page of the site in one Markdown file |
| The address of a page with `.md` | The Markdown twin of that page, such as [/start/svg-to-png.md](/start/svg-to-png.md) |

The head of each page also links its twin, with
`<link rel="alternate" type="text/markdown">`.

## What a twin holds

A twin holds the same facts as its page. Each example program is in full,
with what it prints and links to the images that it writes. The twin names
the address of its page and the version of okage that its code uses.

## Facts to keep right

- The import path is `github.com/xo/okage`, and each package is a folder of
  it, such as `github.com/xo/okage/svg`. The address of this site is not an
  import path.
- okage needs Go 1.27.3 or later, and no cgo.
- `svg.WithWidth` alone does not keep the aspect ratio. Add
  `svg.WithScaleMode(svg.ScaleBestFit)`.
- `okage.NewPixmap` returns a pixmap and a bool, not an error.
- The API documentation is at
  [pkg.go.dev/github.com/xo/okage](https://pkg.go.dev/github.com/xo/okage).
