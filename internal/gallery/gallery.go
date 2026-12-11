// Package gallery renders the gallery of the site: a set of tests of the
// resvg test suite, which okage holds in svg/testdata/tests, each with the
// image of okage and the reference image of resvg. The tests render the way
// the integration test of resvg does: with the fonts of svg/testdata/fonts,
// 300 pixels wide. Count gives the pixels that differ, by the rule of that
// test: a channel of a pixel differs by more than 1.
package gallery

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xo/okage/svg"
)

// Item is one test of the gallery.
type Item struct {
	// Test is the name of the test, relative to svg/testdata/tests, without
	// .svg.
	Test string `json:"test"`
	// Title says what the test shows.
	Title string `json:"title"`
	// Feature is the feature of SVG that the test shows.
	Feature string `json:"feature"`
}

// Items are the tests of the gallery, in the order of the page.
var Items = []Item{
	{"filters/feTurbulence/type=fractalNoise", "Fractal noise from feTurbulence", "filters"},
	{"filters/feTurbulence/stitchTiles=stitch", "Turbulence with stitched tiles", "filters"},
	{"filters/feSpecularLighting/with-feSpotLight", "Specular lighting from a spot light", "filters"},
	{"filters/feDiffuseLighting/multiple-light-sources", "Diffuse lighting from several lights", "filters"},
	{"filters/feDropShadow/with-offset", "A drop shadow with an offset", "filters"},
	{"filters/feDisplacementMap/simple-case", "A displacement map", "filters"},
	{"filters/feMorphology/operator=dilate", "Dilation with feMorphology", "filters"},
	{"painting/mix-blend-mode/hue", "The blend mode hue", "painting"},
	{"painting/marker/marker-on-polyline", "Markers on a polyline", "painting"},
	{"painting/stroke-linejoin/miter-clip", "The line join miter-clip", "painting"},
	{"paint-servers/linearGradient/hsla-color", "A linear gradient with HSLA colors", "paint servers"},
	{"paint-servers/radialGradient/fr=0.5", "A radial gradient with a focal radius", "paint servers"},
	{"masking/mask/color-interpolation=linearRGB", "A mask in linear RGB", "masking"},
	{"text/textPath/complex", "Text on a path", "text"},
	{"text/color-font/colrv1", "A COLRv1 color font", "text"},
	{"text/writing-mode/japanese-with-tb", "Japanese in vertical writing mode", "text"},
	{"text/unicode-bidi/bidi-override", "Bidirectional text with an override", "text"},
}

// Width is the width of the images, as in the integration test of resvg.
const Width = 300

// Slug returns the name of the files of a test in the gallery, such as
// filters-feturbulence-type-fractalnoise.
func Slug(test string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(test) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// Result is the rendered test.
type Result struct {
	// Okage is the image of okage, as PNG.
	Okage []byte
	// Resvg is the reference image of resvg, as PNG.
	Resvg []byte
	// SVG is the SVG file of the test.
	SVG []byte
	// Width and Height are the size of the image.
	Width, Height int
	// Differ is the number of pixels that differ.
	Differ int
}

// Renderer renders the tests with the fonts of the test suite.
type Renderer struct {
	dir   string
	fonts *svg.FontDatabase
}

// NewRenderer returns a Renderer for svg/testdata of the okage module in
// the folder okageDir.
func NewRenderer(okageDir string) (*Renderer, error) {
	dir := filepath.Join(okageDir, "svg", "testdata")
	entries, err := os.ReadDir(filepath.Join(dir, "fonts"))
	if err != nil {
		return nil, fmt.Errorf("reading the fonts of the test suite: %w", err)
	}
	var names []string
	for _, e := range entries {
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".ttf", ".ttc", ".otf", ".otc":
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	db := svg.NewFontDatabase()
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, "fonts", name))
		if err != nil {
			return nil, fmt.Errorf("reading the font %s: %w", name, err)
		}
		db.LoadFontData(data)
	}
	db.SetSerifFamily("Noto Serif")
	db.SetSansSerifFamily("Noto Sans")
	db.SetCursiveFamily("Yellowtail")
	db.SetFantasyFamily("Sedgwick Ave Display")
	db.SetMonospaceFamily("Noto Mono")
	return &Renderer{dir: dir, fonts: db}, nil
}

// Render renders a test and compares it with the reference image of resvg.
func (r *Renderer) Render(test string) (*Result, error) {
	base := filepath.Join(r.dir, "tests", filepath.FromSlash(test))
	data, err := os.ReadFile(base + ".svg")
	if err != nil {
		return nil, fmt.Errorf("reading the test %s: %w", test, err)
	}
	ref, err := os.ReadFile(base + ".png")
	if err != nil {
		return nil, fmt.Errorf("reading the reference image of %s: %w", test, err)
	}
	refImg, err := png.Decode(bytes.NewReader(ref))
	if err != nil {
		return nil, fmt.Errorf("decoding the reference image of %s: %w", test, err)
	}
	img, err := svg.New(
		svg.WithWidth(Width),
		svg.WithScaleMode(svg.ScaleBestFit),
		svg.WithFontDatabase(r.fonts),
		svg.WithResourcesDir(filepath.Dir(base)),
	).Render(data)
	if err != nil {
		return nil, fmt.Errorf("rendering %s: %w", test, err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encoding %s: %w", test, err)
	}
	b := img.Bounds()
	return &Result{
		Okage:  buf.Bytes(),
		Resvg:  ref,
		SVG:    data,
		Width:  b.Dx(),
		Height: b.Dy(),
		Differ: Count(refImg, img),
	}, nil
}

// Count returns the number of pixels of a and b that differ: a channel of
// the colors without premultiplied alpha differs by more than 1, or the
// pixel is in one image only.
func Count(a, b image.Image) int {
	ab, bb := a.Bounds(), b.Bounds()
	w, h := max(ab.Dx(), bb.Dx()), max(ab.Dy(), bb.Dy())
	n := 0
	for y := range h {
		for x := range w {
			if x >= ab.Dx() || y >= ab.Dy() || x >= bb.Dx() || y >= bb.Dy() {
				n++
				continue
			}
			c1 := color.NRGBAModel.Convert(a.At(ab.Min.X+x, ab.Min.Y+y)).(color.NRGBA)
			c2 := color.NRGBAModel.Convert(b.At(bb.Min.X+x, bb.Min.Y+y)).(color.NRGBA)
			if differs(c1.R, c2.R) || differs(c1.G, c2.G) || differs(c1.B, c2.B) || differs(c1.A, c2.A) {
				n++
			}
		}
	}
	return n
}

func differs(a, b uint8) bool {
	if a > b {
		return a-b > 1
	}
	return b-a > 1
}
