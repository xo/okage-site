package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"github.com/xo/okage/svg"
)

// socialTemplate is the SVG template of the social images, 1200 by 630
// pixels, the size that sites use for a link preview. %[1]s is the text of
// the title, as tspan elements.
const socialTemplate = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="1200" height="630">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0" stop-color="#0d1b2a"/>
      <stop offset="1" stop-color="#1b2a49"/>
    </linearGradient>
  </defs>
  <rect width="1200" height="630" fill="url(#bg)"/>
  <image xlink:href="okage.svg" x="56" y="40" width="470" height="209"/>
  <image xlink:href="sample.png" x="700" y="150" width="448" height="280"/>
  <text x="64" y="330" font-family="Noto Sans" font-weight="bold" font-size="54" fill="#ffffff">%[1]s</text>
  <text x="64" y="572" font-family="Noto Sans" font-size="28" fill="#9fb3c8">2D graphics, SVG, Lottie and PDF in pure Go. No cgo.</text>
  <text x="1136" y="572" font-family="Noto Sans" font-size="28" fill="#4ebb90" text-anchor="end">okage.xoxo.sh</text>
</svg>`

// lineWidth is the number of characters of a line of the title.
const lineWidth = 22

// renderSocial draws public/og/<page>.png for each page.
func renderSocial(okageDir, tmp string) error {
	titles, err := pageTitles()
	if err != nil {
		return err
	}
	res := filepath.Join(tmp, "social")
	if err := os.MkdirAll(res, 0o755); err != nil {
		return err
	}
	logo, err := os.ReadFile(filepath.Join(okageDir, "docs", "okage.svg"))
	if err != nil {
		return err
	}
	sample, err := os.ReadFile(filepath.Join("public", "examples", "svg-to-png", "output.png"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(res, "okage.svg"), logo, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(res, "sample.png"), sample, 0o644); err != nil {
		return err
	}
	opts := []svg.Option{svg.WithLoadSystemFonts(false), svg.WithResourcesDir(res)}
	for _, name := range []string{"NotoSans-Regular.ttf", "NotoSans-Bold.ttf"} {
		data, err := os.ReadFile(filepath.Join("examples", "fonts", name))
		if err != nil {
			return err
		}
		opts = append(opts, svg.WithFontFile(data))
	}
	r := svg.New(opts...)

	dir := filepath.Join("public", "og")
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for id, title := range titles {
		if id == "index" {
			title = "Pure Go 2D graphics"
		}
		doc := fmt.Sprintf(socialTemplate, tspans(title))
		img, err := r.Render([]byte(doc))
		if err != nil {
			return fmt.Errorf("rendering the social image of %s: %w", id, err)
		}
		name := filepath.Join(dir, filepath.FromSlash(id)+".png")
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := writePNG(name, img); err != nil {
			return err
		}
	}
	return nil
}

// tspans returns a title as tspan elements, one for each line of at most
// lineWidth characters, and at most three lines.
func tspans(title string) string {
	var lines []string
	cur := ""
	for word := range strings.FieldsSeq(title) {
		switch {
		case cur == "":
			cur = word
		case len(cur)+1+len(word) <= lineWidth:
			cur += " " + word
		default:
			lines = append(lines, cur)
			cur = word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) > 3 {
		lines = append(lines[:2], strings.Join(lines[2:], " "))
	}
	var b strings.Builder
	for i, line := range lines {
		dy := "0"
		if i > 0 {
			dy = "66"
		}
		fmt.Fprintf(&b, `<tspan x="64" dy="%s">%s</tspan>`, dy, html.EscapeString(line))
	}
	return b.String()
}
