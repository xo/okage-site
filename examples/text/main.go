// Command text renders a line of English, Arabic and Japanese text to
// text.png. It gives the renderer its fonts and turns off the fonts of the
// system, so the image is the same on every computer. The fonts are in the
// folder fonts/ next to the program.
package main

import (
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/xo/okage/svg"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	opts := []svg.Option{svg.WithLoadSystemFonts(false)}
	for _, name := range []string{"NotoSans-Regular.ttf", "Amiri-Regular.ttf", "MPLUS1p-Regular.ttf"} {
		data, err := os.ReadFile(filepath.Join("fonts", name))
		if err != nil {
			return err
		}
		opts = append(opts, svg.WithFontFile(data))
	}

	// The text asks for Noto Sans. The renderer falls back to Amiri for the
	// Arabic and to M PLUS 1p for the Japanese, and shapes each run of text
	// in its script and direction.
	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="560" height="96">
  <rect width="100%" height="100%" fill="white"/>
  <text x="280" y="60" font-family="Noto Sans" font-size="36"
        text-anchor="middle" fill="#3B7160">Hello, مرحبا, こんにちは</text>
</svg>`)
	img, err := svg.New(opts...).Render(data)
	if err != nil {
		return err
	}

	f, err := os.Create("text.png")
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
