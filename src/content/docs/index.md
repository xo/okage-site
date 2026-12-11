---
title: "okage: 2D graphics, SVG, Lottie and PDF in pure Go"
description: okage draws 2D graphics in pure Go, with no cgo. It renders SVG to PNG, draws Lottie animations, lays out text and TeX math, and writes PDF files.
template: splash
hero:
  title: 2D graphics in pure Go
  tagline: okage renders SVG files, draws Lottie animations, lays out text and TeX math, and writes PDF files. It needs the Go toolchain and nothing else. No cgo, no C library, no WebAssembly runtime.
  image:
    file: ../../assets/okage.svg
    alt: The okage logo, which okage renders from SVG
  actions:
    - text: Render your first SVG
      link: /start/svg-to-png/
      icon: right-arrow
    - text: See the gallery
      link: /gallery/resvg/
      variant: minimal
    - text: GitHub
      link: https://github.com/xo/okage
      icon: external
      variant: minimal
---

okage is a port of [tiny-skia](https://github.com/linebender/tiny-skia), the
2D renderer of the Rust ecosystem, and of
[resvg](https://github.com/linebender/resvg), which renders SVG files with
tiny-skia. The renderer gives the same bytes as tiny-skia. okage also ports
[velato](https://github.com/linebender/velato) for Lottie,
[krilla](https://github.com/LaurenzV/krilla) for PDF, and the projects
around them.

```sh
go get github.com/xo/okage
```

Each image on this site comes from okage. The build of the site runs each
example program and saves what it draws.

<div class="ok-showcase not-content">
<a href="/start/svg-to-png/"><img src="/examples/svg-to-png/output.png" width="640" height="400" alt="A sunset over mountains and a lake, rendered from SVG" loading="lazy" /><span>Render SVG to PNG</span></a>
<a href="/guides/shapes/"><img src="/examples/shapes/shapes.png" width="480" height="240" alt="A circle with a radial gradient and a dashed curve" loading="lazy" /><span>Draw paths and gradients</span></a>
<a href="/guides/text/"><img src="/examples/text/text.png" width="560" height="96" alt="Hello in English, Arabic and Japanese" loading="lazy" /><span>Render text in many scripts</span></a>
<a href="/guides/math/"><img src="/examples/math/math.png" width="735" height="137" alt="The Gaussian integral and the quadratic formula" loading="lazy" /><span>Lay out TeX math</span></a>
</div>

## Render an SVG file

`svg.New` makes a renderer. `Render` gives an `*image.RGBA`, which the
standard library encodes as PNG:

```go
r := svg.New(svg.WithWidth(640), svg.WithScaleMode(svg.ScaleBestFit))
img, err := r.Render(data)
if err != nil {
	return err
}
return png.Encode(w, img)
```

[Render SVG to PNG](/start/svg-to-png/) has the complete program.

## What okage does

| Task | Package | Port of |
| --- | --- | --- |
| [Render SVG to PNG](/start/svg-to-png/) | `svg` | resvg and usvg |
| [Draw paths, gradients and patterns](/guides/shapes/) | `okage`, `path` | tiny-skia |
| [Render text in many scripts](/guides/text/) | `svg`, `typesetting` | go-text, with HarfBuzz as its oracle |
| [Lay out TeX math](/guides/math/) | `texmath` | go-tex/math |
| [Render Lottie animations](/guides/lottie/) | `lottie` | velato |
| [Convert SVG to PDF](/guides/pdf/) | `pdf`, `pdfsvg` | krilla and krilla-svg |
| Apply SVG and CSS filters | `filter` | filtra |
| Parse HTML, CSS and XML | `html`, `tinycss2`, `cssselect2`, `roxmltree` | tinyhtml5, tinycss2, cssselect2, roxmltree |

[Packages](/reference/packages/) lists every package, with a link to its API
documentation.

## The same pixels as resvg

okage renders each test file of resvg. A file without text and without a
raster image gives the same pixels as resvg.
[The gallery](/gallery/resvg/) shows a set of the tests next to the
reference images of resvg. [Fidelity](/reference/fidelity/) explains how the
tests compare okage with each upstream project.

## For agents

Each page of this site has a Markdown twin: add `.md` to its address.
[/llms.txt](/llms.txt) lists the pages, and [/llms-full.txt](/llms-full.txt)
holds all of them in one file. [For agents](/project/agents/) gives the
details.
