// Command render makes the images of the site with okage, and the data
// that the pages read about them. Run it in the root of the repository:
//
//	go run ./cmd/render
//
// It writes:
//
//   - public/examples/<name>/: the outputs of each program of examples/.
//   - public/inputs/<name>/: a copy of the inputs of each program, for the
//     links of the pages and for the Lottie player of the browser.
//   - public/gallery/: the images of the gallery, from the resvg test suite
//     that the okage module holds, with the reference images of resvg.
//   - public/og/<page>.png: the social image of each page of
//     src/content/docs/, drawn from an SVG template with the logo.
//   - src/assets/okage.svg, public/okage.png, public/favicon.png and
//     public/apple-touch-icon.png: the logo and the icons, from docs/okage.svg
//     of the okage module.
//   - src/data/generated/examples.json and gallery.json: the facts that the
//     directives of the pages show.
//
// The outputs are committed. The test of internal/example makes sure that
// the examples still write the same bytes.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xo/okage-site/internal/example"
	"github.com/xo/okage-site/internal/gallery"
	"github.com/xo/okage/svg"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	okageDir, version, err := okageModule()
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "okage-site-render-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	if err := renderExamples(tmp, version); err != nil {
		return err
	}
	if err := renderGallery(okageDir, version); err != nil {
		return err
	}
	if err := copyLogo(okageDir); err != nil {
		return err
	}
	return renderSocial(okageDir, tmp)
}

// okageModule returns the folder and the version of the okage module of
// go.mod.
func okageModule() (string, string, error) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}} {{.Version}}", "github.com/xo/okage").Output()
	if err != nil {
		return "", "", fmt.Errorf("finding the okage module: %w", err)
	}
	dir, version, ok := strings.Cut(strings.TrimSpace(string(out)), " ")
	if !ok || dir == "" {
		return "", "", errors.New("go list gives no folder for the okage module. Run go mod download")
	}
	return dir, version, nil
}

// ExampleData is src/data/generated/examples.json.
type ExampleData struct {
	Okage    string                `json:"okage"`
	Examples map[string]ExampleOut `json:"examples"`
}

// ExampleOut is what one example takes and writes.
type ExampleOut struct {
	Inputs  []string     `json:"inputs"`
	Outputs []OutputFile `json:"outputs"`
	Stdout  string       `json:"stdout,omitempty"`
}

// OutputFile is one output of an example, with the size of an image.
type OutputFile struct {
	Name   string `json:"name"`
	Bytes  int    `json:"bytes"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

func renderExamples(tmp, version string) error {
	names, err := example.Names(".")
	if err != nil {
		return err
	}
	data := ExampleData{Okage: version, Examples: map[string]ExampleOut{}}
	for _, name := range names {
		outs, err := example.Run(".", name, tmp)
		if err != nil {
			return err
		}
		dir := filepath.Join("public", example.Dir, name)
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		inputs, err := example.Inputs(".", name)
		if err != nil {
			return err
		}
		if err := copyInputs(name, inputs); err != nil {
			return err
		}
		out := ExampleOut{Inputs: inputs}
		for file, b := range outs {
			if err := os.WriteFile(filepath.Join(dir, file), b, 0o644); err != nil {
				return err
			}
			if file == example.StdoutFile {
				out.Stdout = string(b)
				continue
			}
			f := OutputFile{Name: file, Bytes: len(b)}
			if cfg, _, err := image.DecodeConfig(bytes.NewReader(b)); err == nil {
				f.Width, f.Height = cfg.Width, cfg.Height
			}
			out.Outputs = append(out.Outputs, f)
		}
		slices.SortFunc(out.Outputs, func(a, b OutputFile) int { return strings.Compare(a.Name, b.Name) })
		data.Examples[name] = out
		log.Printf("example %s: %d outputs", name, len(outs))
	}
	return writeJSON("src/data/generated/examples.json", data)
}

// copyInputs copies the inputs of the example name to public/inputs/<name>/,
// so that a page can link them and a player in the browser can load them,
// such as the Lottie file of the example lottie.
func copyInputs(name string, inputs []string) error {
	dir := filepath.Join("public", "inputs", name)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if len(inputs) == 0 {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, input := range inputs {
		b, err := os.ReadFile(filepath.Join(example.Dir, name, input))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, input), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// GalleryData is src/data/generated/gallery.json.
type GalleryData struct {
	Okage string        `json:"okage"`
	Width int           `json:"width"`
	Items []GalleryItem `json:"items"`
}

// GalleryItem is one test of the gallery, with its files in public/gallery/.
type GalleryItem struct {
	gallery.Item
	Slug   string `json:"slug"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Differ int    `json:"differ"`
	Pixels int    `json:"pixels"`
}

func renderGallery(okageDir, version string) error {
	r, err := gallery.NewRenderer(okageDir)
	if err != nil {
		return err
	}
	dir := filepath.Join("public", "gallery")
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data := GalleryData{Okage: version, Width: gallery.Width}
	for _, it := range gallery.Items {
		res, err := r.Render(it.Test)
		if err != nil {
			return err
		}
		slug := gallery.Slug(it.Test)
		for ext, b := range map[string][]byte{".okage.png": res.Okage, ".resvg.png": res.Resvg, ".svg": res.SVG} {
			if err := os.WriteFile(filepath.Join(dir, slug+ext), b, 0o644); err != nil {
				return err
			}
		}
		data.Items = append(data.Items, GalleryItem{
			Item: it, Slug: slug, Width: res.Width, Height: res.Height,
			Differ: res.Differ, Pixels: res.Width * res.Height,
		})
		log.Printf("gallery %s: %d of %d pixels differ", it.Test, res.Differ, res.Width*res.Height)
	}
	return writeJSON("src/data/generated/gallery.json", data)
}

// copyLogo copies the logo of okage to src/assets/okage.svg for the header
// of the site. It renders the logo to public/okage.png, 1200 pixels wide,
// for the structured data of the pages, and its letter o to the icons.
func copyLogo(okageDir string) error {
	logo, err := os.ReadFile(filepath.Join(okageDir, "docs", "okage.svg"))
	if err != nil {
		return fmt.Errorf("reading the logo: %w", err)
	}
	if err := os.WriteFile(filepath.Join("src", "assets", "okage.svg"), logo, 0o644); err != nil {
		return err
	}
	img, err := svg.New(svg.WithWidth(1200), svg.WithScaleMode(svg.ScaleBestFit), svg.WithLoadSystemFonts(false)).Render(logo)
	if err != nil {
		return fmt.Errorf("rendering the logo: %w", err)
	}
	if err := writePNG(filepath.Join("public", "okage.png"), img); err != nil {
		return err
	}
	// The icon is the letter o of the logo, cut out with a square view box.
	head := `width="1142" height="508" viewBox="228 208 1142 508"`
	if !bytes.Contains(logo, []byte(head)) {
		return errors.New("the logo has another size. Change the view box of the icon in cmd/render")
	}
	icon := bytes.Replace(logo, []byte(head), []byte(`width="256" height="256" viewBox="261 325 262 262"`), 1)
	for name, size := range map[string]int{"favicon.png": 64, "apple-touch-icon.png": 180} {
		img, err := svg.New(svg.WithWidth(size), svg.WithScaleMode(svg.ScaleBestFit), svg.WithLoadSystemFonts(false)).Render(icon)
		if err != nil {
			return fmt.Errorf("rendering the icon: %w", err)
		}
		if err := writePNG(filepath.Join("public", name), img); err != nil {
			return err
		}
	}
	return nil
}

// writePNG encodes img as PNG to the file name.
func writePNG(name string, img image.Image) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	return os.WriteFile(name, buf.Bytes(), 0o644)
}

// writeJSON writes v as indented JSON to the file name.
func writeJSON(name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, append(b, '\n'), 0o644)
}

// pageTitles returns the title of each page of src/content/docs/, by the id
// of the page, such as start/install. It reads the line title: of the
// frontmatter.
func pageTitles() (map[string]string, error) {
	root := filepath.Join("src", "content", "docs")
	titles := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".md" {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		id := strings.TrimSuffix(filepath.ToSlash(rel), ".md")
		for line := range strings.SplitSeq(string(data), "\n") {
			if v, ok := strings.CutPrefix(line, "title:"); ok {
				titles[id] = strings.Trim(strings.TrimSpace(v), `"'`)
				break
			}
		}
		if titles[id] == "" {
			return fmt.Errorf("%s has no title", p)
		}
		return nil
	})
	return titles, err
}
