# D8. okage draws every image of the site

Status: Proposed. Amended by D10.

The site shows the quality of okage with images that okage drew, and with
the code that drew them:

1. An example is a complete program in `examples/<name>/main.go`, with its
   inputs next to it. `cmd/render` runs it and saves what it writes in
   `public/examples/<name>/`. The test of `internal/example` runs it again
   and compares the bytes, so a page never shows an image that its code does
   not make.
2. The gallery renders a set of the resvg test suite from the okage module.
   It shows each image next to the reference image of resvg, with the
   number of pixels that differ.
3. The social image of each page is an SVG template that okage renders, with
   the logo of okage.
4. The icons are the letter o of the logo of okage, which okage renders.

The outputs are committed, so the build of the site needs no run of
`cmd/render`. The site uses the logo in `docs/okage.svg` of okage, which the
maintainer confirmed on 2026-12-11.
