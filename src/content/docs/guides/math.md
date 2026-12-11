---
title: Lay out TeX math
description: Lay out TeX math formulas in pure Go with okage and the OpenType MATH table of a font, and draw them onto a pixmap, an SVG path or a PDF page.
sidebar:
  order: 3
---

`texmath` lays out TeX math with the OpenType MATH table of a font, by the
rules of TeX. The package `texmath/stixtwomath` holds the font STIX Two Math,
so a program needs no font file.

::program[The Gaussian integral and the quadratic formula, in display style]{name="math"}

## The box of a formula

`texmath.LayoutTeX` returns a `Box`. Its `Width`, `Height` and `Depth` are in
pixels at the size that you give. The height is above the baseline and the
depth is below it, so the program moves the box down by its height.

- `Box.Draw` draws the formula onto a pixmap.
- `Box.Path` gives the outline of the formula as one path, for an SVG or a
  PDF writer.

`texmath.Display` is the style of a formula on a line of its own. Use
`texmath.Text` for a formula in a line of text.

## Which commands it knows

`texmath` parses each formula of its corpus that KaTeX parses. It also has
the color commands and the other commands of KaTeX.
