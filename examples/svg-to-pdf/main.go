// Command svg-to-pdf converts the SVG file input.svg to the PDF file
// output.pdf. The PDF holds vector paths, not a picture of the SVG.
package main

import (
	"bytes"
	"log"
	"os"

	"github.com/xo/okage/pdf"
	"github.com/xo/okage/pdfsvg"
	"github.com/xo/okage/svg"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	data, err := os.ReadFile("input.svg")
	if err != nil {
		return err
	}
	tree, err := svg.FromData(data)
	if err != nil {
		return err
	}

	// A document has pages, and each page has a surface to draw on. pdfsvg
	// draws the tree of the SVG file onto the surface. RenderGlyph draws the
	// glyphs of a font that holds SVG documents.
	d := pdf.NewDocument(pdf.WithSVGGlyphs(pdfsvg.RenderGlyph))
	ps, _ := pdf.PageSettingsFromWH(tree.Size().Width(), tree.Size().Height())
	page := d.StartPage(ps)
	pdfsvg.Draw(page.Surface(), tree, tree.Size())
	page.Finish()

	var out bytes.Buffer
	if err := d.Finish(&out); err != nil {
		return err
	}
	return os.WriteFile("output.pdf", out.Bytes(), 0o644)
}
