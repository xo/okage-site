---
title: Fidelity
description: How okage matches tiny-skia, resvg, velato, krilla and HarfBuzz. The tests compare its output byte for byte or pixel for pixel with each upstream project.
sidebar:
  order: 2
---

okage is a port, so its tests compare its output with the output of each
upstream project. This page gives the result of each comparison, from
[STATUS.md](https://github.com/xo/okage/blob/main/docs/STATUS.md) of okage.

| Package | Compared with | Result |
| --- | --- | --- |
| `okage`, `path` | tiny-skia | The same bytes, in the scalar build, in the SIMD build and with TinyGo. The 157 integration tests of tiny-skia pass. A Rust oracle gives the same bytes on random scenes without cubic curves. |
| `svg` | resvg | Each test file of resvg renders. A file without text and without a raster image gives the same pixels as resvg. A file with text or an image is within a small tolerance. |
| `filter` | filtra | The same bytes on each of the 367 SVG files of the tests of filtra, and on 60,000 random filters. |
| `lottie` | velato and ThorVG | The same drawing calls as velato for each of the 879 Noto animated emoji. Each sampled frame is within a tolerance of ThorVG. |
| `typesetting` | HarfBuzz 15.2.0 | The same glyphs and positions for each of the 413,399 lines of the reference file of go-text. |
| `pdf`, `pdfsvg` | krilla | The test module compares the files with the files of krilla, and renders both with MuPDF and Poppler. |
| `html` | tinyhtml5 | Each test of html5lib-tests that tinyhtml5 passes. |
| `texmath` | KaTeX | Each formula of its corpus that KaTeX parses. |

[The gallery](/gallery/resvg/) shows a part of the comparison with resvg. The
build of this site renders it again each time.

## The same bytes on each computer

The scalar build and the SIMD build give the same bytes. The tests run on
amd64, 386, arm64 and s390x. A test of the renderer compares bytes and has no
tolerance. [Build without cgo](/guides/builds/) explains the two builds.
