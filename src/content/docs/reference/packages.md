---
title: Packages
description: Each package of the Go module github.com/xo/okage, what it does, the project that it ports, and its API documentation on pkg.go.dev.
sidebar:
  order: 1
---

The module `github.com/xo/okage` holds these packages. Each name links to its
API documentation on pkg.go.dev.

| Package | What it does | Port of |
| --- | --- | --- |
| [`okage`](https://pkg.go.dev/github.com/xo/okage) | Fills and strokes paths, with gradients, patterns, masks and blend modes | [tiny-skia](https://github.com/linebender/tiny-skia) |
| [`path`](https://pkg.go.dev/github.com/xo/okage/path) | Builds, transforms, strokes and dashes paths | tiny-skia-path |
| [`svg`](https://pkg.go.dev/github.com/xo/okage/svg) | Parses SVG files into a tree, and renders the tree | [resvg](https://github.com/linebender/resvg) and usvg |
| [`lottie`](https://pkg.go.dev/github.com/xo/okage/lottie) | Reads Lottie files and dotLottie archives, and draws their frames | [velato](https://github.com/linebender/velato) |
| [`filter`](https://pkg.go.dev/github.com/xo/okage/filter) | Applies the filter effects of SVG and CSS, and blurs and recolors masks, pixmaps and images | [filtra](https://github.com/LaurenzV/filtra) |
| [`pdf`](https://pkg.go.dev/github.com/xo/okage/pdf) | Writes PDF files | [krilla](https://github.com/LaurenzV/krilla) |
| [`pdfsvg`](https://pkg.go.dev/github.com/xo/okage/pdfsvg) | Draws a tree of `svg` onto a page of `pdf` | krilla-svg |
| [`texmath`](https://pkg.go.dev/github.com/xo/okage/texmath) | Parses TeX math and lays it out with the MATH table of a font | [go-tex/math](https://github.com/go-tex/math) |
| [`typesetting`](https://pkg.go.dev/github.com/xo/okage/typesetting) | Reads fonts, shapes text, breaks lines and runs the bidi algorithm | a copy of [go-text/typesetting](https://github.com/go-text/typesetting) |
| [`html`](https://pkg.go.dev/github.com/xo/okage/html) | Parses HTML documents, and lays out the HTML-like labels of Graphviz | [tinyhtml5](https://github.com/CourtBouillon/tinyhtml5) |
| [`tinycss2`](https://pkg.go.dev/github.com/xo/okage/tinycss2) | Parses CSS | [tinycss2](https://github.com/Kozea/tinycss2) |
| [`cssselect2`](https://pkg.go.dev/github.com/xo/okage/cssselect2) | Matches CSS selectors | [cssselect2](https://github.com/Kozea/cssselect2) |
| [`webfont`](https://pkg.go.dev/github.com/xo/okage/webfont) | Converts WOFF, WOFF2 and EOT fonts to TrueType or OpenType data | none |
| [`roxmltree`](https://pkg.go.dev/github.com/xo/okage/roxmltree) | Parses XML into a read-only tree | [roxmltree](https://github.com/RazrFalcon/roxmltree) |
| [`kurbo`](https://pkg.go.dev/github.com/xo/okage/kurbo) | Curves, shapes and their geometry | a subset of [kurbo](https://github.com/linebender/kurbo) |

The root package imports only the Go standard library. `svg` also uses
`golang.org/x/image/webp` for WebP images.

## Where okage differs from upstream

okage ports each upstream project as it is, and differs only where the
maintainers decided so.
[DIFFERENCES.md](https://github.com/xo/okage/blob/main/docs/DIFFERENCES.md)
lists each difference and each API that okage adds.
[STATUS.md](https://github.com/xo/okage/blob/main/docs/STATUS.md) gives the
state of each package and the upstream commit that it follows.
