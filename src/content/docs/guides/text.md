---
title: Render text in many scripts
description: Render text in Latin, Arabic and Japanese from SVG in pure Go. okage shapes the text, handles right-to-left runs, and falls back from one font to the next.
sidebar:
  order: 2
---

`svg` shapes text with `typesetting`, the copy of go-text in okage. The
shaper handles each script, the direction of the text and the fallback from
one font to the next. It gives the same glyphs and positions as HarfBuzz
15.2.0 on the test lines of go-text.

This program gives the renderer three fonts, from the folder `fonts/`, and
turns off the fonts of the system. The image is then the same on each
computer:

::program[Hello in English, Arabic and Japanese, in green]{name="text"}

The fonts are Noto Sans, Amiri and M PLUS 1p, under the SIL Open Font
License. They are in [examples/fonts](https://github.com/xo/okage-site/tree/main/examples/fonts).

## Where the fonts come from

| Option | What it does |
| --- | --- |
| `svg.WithFontFile(data)` | Adds a font from its data. |
| `svg.WithFontFS(fsys)` | Adds the fonts of an `fs.FS`, such as an `embed.FS`. |
| `svg.WithLoadSystemFonts(false)` | Turns off the fonts of the system, which a `Renderer` loads by default. |
| `svg.WithFontFamily(name)` | Sets the family of text that names no family. |
| `svg.WithSansSerifFamily(name)` | Sets the family of the generic name `sans-serif`. The other generic names have options too. |

A program that embeds its fonts with `embed.FS` gives the same image on each
computer, with no font file next to it.

## Text without SVG

`svg.ShapeText` gives the glyphs and the outlines of a run of text, without
SVG data. The package `typesetting/shaping` breaks paragraphs into lines and
shapes them.
