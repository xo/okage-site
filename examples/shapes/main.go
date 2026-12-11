// Command shapes draws a circle with a radial gradient and a dashed curve
// onto a pixmap, and saves it as shapes.png. It uses only the root package
// of okage, the port of tiny-skia.
package main

import (
	"errors"
	"log"

	"github.com/xo/okage"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	pixmap, ok := okage.NewPixmap(480, 240)
	if !ok {
		return errors.New("the pixmap has a size of zero or is too large")
	}
	pixmap.Fill(okage.ColorFromRGBA8(255, 255, 255, 255))

	// Fill a circle with a radial gradient.
	circle, _ := okage.PathFromCircle(120, 120, 96)
	paint := okage.DefaultPaint()
	paint.AntiAlias = true
	paint.Shader, _ = okage.NewRadialGradient(
		okage.PointFromXY(84, 84), 0,
		okage.PointFromXY(120, 120), 96,
		[]okage.GradientStop{
			okage.NewGradientStop(0, okage.ColorFromRGBA8(255, 214, 102, 255)),
			okage.NewGradientStop(1, okage.ColorFromRGBA8(232, 89, 60, 255)),
		},
		okage.SpreadModePad,
		okage.IdentityTransform(),
	)
	pixmap.FillPath(circle, &paint, okage.FillRuleWinding, okage.IdentityTransform(), nil)

	// Stroke a curve with round dashes.
	pb := okage.NewPathBuilder()
	pb.MoveTo(250, 200)
	pb.CubicTo(290, 20, 400, 20, 450, 200)
	curve, _ := pb.Finish()
	paint.SetColorRGBA8(59, 113, 96, 255)
	stroke := okage.DefaultStroke()
	stroke.Width = 10
	stroke.LineCap = okage.LineCapRound
	stroke.Dash, _ = okage.NewStrokeDash([]float32{18, 18}, 0)
	pixmap.StrokePath(curve, &paint, &stroke, okage.IdentityTransform(), nil)

	return pixmap.SavePNG("shapes.png")
}
