---
title: About okage
description: okage is an open source pure Go port of tiny-skia, resvg and the projects around them. Where it comes from, its licenses, and where to ask questions.
sidebar:
  order: 1
---

okage is a pure Go port of [tiny-skia](https://github.com/linebender/tiny-skia)
and [resvg](https://github.com/linebender/resvg), and of the projects around
them. It follows each upstream project commit by commit, and records what it
did with each commit. Its source is at
[github.com/xo/okage](https://github.com/xo/okage).

## Why a port

resvg and tiny-skia are Rust code. A Go program that calls them needs cgo
and a Rust library, or a WebAssembly runtime. okage is Go code, so it needs
the Go toolchain and nothing else. A program
that imports it cross compiles with one command, and runs in a container
with no system library.

## Licenses

okage keeps the license of each upstream project. Each folder that holds code
from an upstream project holds the license of that project. The root package
and `path` are under the BSD-3-Clause license of tiny-skia. See
[LICENSE](https://github.com/xo/okage/blob/main/LICENSE).

## Questions and problems

- Report a problem of okage in the
  [discussions of okage](https://github.com/xo/okage/discussions).
- Report a problem of this site in the
  [discussions of okage-site](https://github.com/xo/okage-site/discussions).
- Ask a question on the [Discord of xo](https://discord.gg/WDWAgXwJqN).
- The source of this site is at
  [github.com/xo/okage-site](https://github.com/xo/okage-site).

## Other projects of xo

[usql](https://github.com/xo/usql), [dburl](https://github.com/xo/dburl),
[dbtpl](https://github.com/xo/dbtpl) and
[transit](https://github.com/xo/transit), which colors the Go code of this
site, are other projects of xo.
