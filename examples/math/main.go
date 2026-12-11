// Command math lays out a TeX formula with the font STIX Two Math, draws it
// onto a pixmap, and saves it as math.png.
package main

import (
	"errors"
	"log"
	"math"

	"github.com/xo/okage"
	"github.com/xo/okage/texmath"
	"github.com/xo/okage/texmath/stixtwomath"
	"github.com/xo/okage/typesetting/font"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	f, err := stixtwomath.Font()
	if err != nil {
		return err
	}
	tex := `\int_{-\infty}^{\infty} e^{-x^2}\,dx = \sqrt{\pi}, \qquad x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}`
	box, err := texmath.LayoutTeX(tex, font.NewFace(f), 36, texmath.Display)
	if err != nil {
		return err
	}

	// The box has a width, a height above the baseline and a depth below it.
	// Leave a margin of 16 pixels on each side.
	w := uint32(math.Ceil(box.Width)) + 32
	h := uint32(math.Ceil(box.Height+box.Depth)) + 32
	pixmap, ok := okage.NewPixmap(w, h)
	if !ok {
		return errors.New("the pixmap has a size of zero or is too large")
	}
	pixmap.Fill(okage.ColorFromRGBA8(255, 255, 255, 255))
	paint := okage.DefaultPaint()
	paint.AntiAlias = true
	paint.SetColorRGBA8(27, 42, 73, 255)
	box.Draw(pixmap, okage.TransformFromTranslate(16, 16+float32(box.Height)), &paint)

	return pixmap.SavePNG("math.png")
}
