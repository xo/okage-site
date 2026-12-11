---
title: Draw paths and gradients
description: Fill and stroke paths onto a pixmap in pure Go with okage, the port of tiny-skia. The example fills a circle with a radial gradient and strokes a dashed curve.
sidebar:
  order: 1
---

The root package of okage is the port of tiny-skia. It fills and strokes
paths onto a `Pixmap`, with a solid color, a gradient or a pattern, and with
masks and blend modes. It gives the same bytes as tiny-skia.

::program[A circle with a radial gradient from yellow to red, and a green curve with round dashes]{name="shapes"}

## The parts

- A `Pixmap` holds the pixels, as premultiplied RGBA. `NewPixmap` returns
  false when the size is zero or too large.
- A path comes from a `PathBuilder`, or from a helper such as
  `PathFromCircle` and `PathFromRect`.
- A `Paint` holds the color or the shader, and the anti-aliasing. A shader is
  a gradient or a pattern.
- A `Stroke` holds the width, the caps, the joins and the dashes of a line.
- A `Transform` moves, scales, rotates or skews the path when it draws.

`FillPath` and `StrokePath` take an optional `Mask` as their last argument.
`SavePNG` writes the pixmap as a PNG file, and a `Pixmap` is also an
`image.Image`.

The [API documentation of okage](https://pkg.go.dev/github.com/xo/okage)
lists each type.
