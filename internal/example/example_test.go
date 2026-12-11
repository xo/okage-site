package example

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// root is the root of the repository.
const root = "../.."

// TestExamples runs each example and makes sure that it writes the same
// bytes as the files of public/examples/<name>/, which the pages show. If
// an example changes, run go run ./cmd/render.
func TestExamples(t *testing.T) {
	names, err := Names(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("no example in examples/")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			outs, err := Run(root, name, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, "public", Dir, name)
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("%v. Run go run ./cmd/render", err)
			}
			var saved []string
			for _, e := range entries {
				saved = append(saved, e.Name())
			}
			var got []string
			for file := range outs {
				got = append(got, file)
			}
			slices.Sort(got)
			if !slices.Equal(got, saved) {
				t.Fatalf("the example writes %v, and public/%s/%s holds %v. Run go run ./cmd/render", got, Dir, name, saved)
			}
			for file, data := range outs {
				want, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(data, want) {
					t.Errorf("%s writes another %s than public/%s/%s/%s. Run go run ./cmd/render", name, file, Dir, name, file)
				}
			}
		})
	}
}
