---
title: Render SVG to PNG in Go
description: A complete Go program that renders an SVG file to a PNG file with okage, without cgo. It covers the size of the image, the scale mode and the PNG encoding.
sidebar:
  order: 2
---

The package `svg` of okage renders an SVG file in pure Go. It is the port of
resvg and usvg. This program reads `input.svg`, renders it 640 pixels wide,
and saves `output.png`:

::program[A sunset over mountains and a lake, which okage rendered from input.svg]{name="svg-to-png"}

## The size of the image

`svg.WithWidth` and `svg.WithHeight` set the size of the image. Without them,
the image has the size of the SVG file. `svg.WithScaleMode` says how the
renderer fits the image into that size:

| Scale mode | What it does |
| --- | --- |
| `svg.ScaleNone` | Uses the width and the height that are set, and the size of the file for one that is zero. The image can stretch. This is the default. |
| `svg.ScaleBestFit` | Scales the image to fit in the width and the height, and keeps its aspect ratio. A width or a height of zero is no limit. |
| `svg.ScaleMaxWidth` | Scales the image down to the width when it is wider. |
| `svg.ScaleMinWidth` | Scales the image up to the width when it is narrower. |

The program above sets only the width, so it uses `svg.ScaleBestFit`. With
`svg.ScaleNone`, the image is 640 pixels wide and keeps the height of the
file, so it stretches.

## Fonts

A `Renderer` loads the fonts of the system on its first call to `Render`. If
the SVG file has text, the image depends on the fonts of the computer. For an
image that is the same on each computer, give the fonts and turn off the
fonts of the system. [Render text in many scripts](/guides/text/) shows how.

## Images and other files

An SVG file can name other files, such as a PNG image or another SVG file.
`svg.WithResourcesDir` sets the folder that the renderer reads them from.

## Read SVG with image.Decode

The package `svg` registers the format `svg` with the package `image` of the
standard library. A program that imports `svg` can call `image.Decode` on SVG
data:

```go
import _ "github.com/xo/okage/svg"

img, format, err := image.Decode(f) // format is "svg"
```

## Next

- [The gallery](/gallery/resvg/) shows what `svg` renders, next to resvg.
- [Convert SVG to PDF](/guides/pdf/) writes the same file as vector paths.
- The [API documentation of svg](https://pkg.go.dev/github.com/xo/okage/svg)
  lists each option.
