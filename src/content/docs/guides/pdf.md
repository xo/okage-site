---
title: Convert SVG to PDF in Go
description: Write PDF files in pure Go with okage, the port of krilla. The example converts an SVG file to a PDF page of vector paths.
sidebar:
  order: 5
---

`pdf` is the port of krilla, and writes PDF files. It draws paths,
gradients, images and text, and embeds subsets of the fonts. `pdfsvg` is the
port of krilla-svg, and draws the tree of an SVG file onto a page.

This program converts the SVG file of [Render SVG to PNG](/start/svg-to-png/)
to a PDF file. The page holds vector paths, so it stays sharp at each zoom:

::program[The sunset as a PDF page]{name="svg-to-pdf"}

## The parts

- `pdf.NewDocument` makes a document. Its options set the PDF version and
  the validators, such as PDF/A with `pdf.WithArchivalValidator`.
  `Document.SetMetadata` sets the title, the author and the other metadata.
- `Document.StartPage` starts a page with its size, and `Page.Surface` gives
  the surface to draw on.
- `pdfsvg.Draw` draws an SVG tree from `svg.FromData` onto the surface.
- `Page.Finish` ends the page, and `Document.Finish` writes the file.

The test module of okage compares the files of `pdf` with the files of
krilla, and renders both with MuPDF and Poppler.
