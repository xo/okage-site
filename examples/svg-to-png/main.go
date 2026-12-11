// Command svg-to-png renders the SVG file input.svg to the PNG file
// output.png, 640 pixels wide, with okage.
package main

import (
	"image/png"
	"log"
	"os"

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

	// A Renderer parses the SVG data and draws it into an *image.RGBA.
	// ScaleBestFit scales the image to the width of 640 pixels and keeps its
	// aspect ratio, so the height follows from the width.
	r := svg.New(svg.WithWidth(640), svg.WithScaleMode(svg.ScaleBestFit))
	img, err := r.Render(data)
	if err != nil {
		return err
	}

	f, err := os.Create("output.png")
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
