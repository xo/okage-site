// Package example runs the example programs of examples/. An example is a
// folder with a main.go. Its other files are its inputs, except a NOTICE, a
// README or a LICENSE. It runs in a new
// folder that holds a copy of its inputs and of examples/fonts/ as fonts/,
// and each file that it writes there is an output. cmd/render saves the
// outputs in public/examples/<name>/, and the test of this package makes
// sure that each example still writes the same bytes.
package example

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Dir is the folder of the examples, relative to the root of the repository.
const Dir = "examples"

// StdoutFile is the name of the output that holds what an example prints.
const StdoutFile = "stdout.txt"

// Names returns the names of the examples, sorted.
func Names(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, Dir))
	if err != nil {
		return nil, fmt.Errorf("reading the examples: %w", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, Dir, e.Name(), "main.go")); err == nil {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

// Run builds the example name and runs it in a new folder under tmp. It
// returns its outputs by file name. What the example prints is the output
// StdoutFile, when it prints anything.
func Run(root, name, tmp string) (map[string][]byte, error) {
	src := filepath.Join(root, Dir, name)
	work, err := os.MkdirTemp(tmp, name+"-")
	if err != nil {
		return nil, fmt.Errorf("making the folder of %s: %w", name, err)
	}
	bin := filepath.Join(work, "example.bin")
	build := exec.Command("go", "build", "-o", bin, "./"+filepath.ToSlash(filepath.Join(Dir, name)))
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("building %s: %w\n%s", name, err, out)
	}

	run := filepath.Join(work, "run")
	inputs := map[string]bool{}
	if err := copyTree(src, run, isInput, inputs); err != nil {
		return nil, err
	}
	if err := copyTree(filepath.Join(root, Dir, "fonts"), filepath.Join(run, "fonts"), func(string) bool { return true }, nil); err != nil {
		return nil, err
	}

	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin)
	cmd.Dir = run
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("running %s: %w\n%s", name, err, stderr.Bytes())
	}

	outs := map[string][]byte{}
	if stdout.Len() > 0 {
		outs[StdoutFile] = stdout.Bytes()
	}
	err = filepath.WalkDir(run, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(run, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "fonts" {
				return filepath.SkipDir
			}
			return nil
		}
		if inputs[rel] {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		outs[rel] = data
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading the outputs of %s: %w", name, err)
	}
	if len(outs) == 0 {
		return nil, errors.New(name + " writes no file and prints nothing")
	}
	return outs, nil
}

// Inputs returns the names of the input files of the example name, sorted.
func Inputs(root, name string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, Dir, name))
	if err != nil {
		return nil, fmt.Errorf("reading the example %s: %w", name, err)
	}
	names := []string{}
	for _, e := range entries {
		if !e.IsDir() && isInput(e.Name()) {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// isInput reports whether a file of an example is an input of its program.
// The Go files are the program, and a NOTICE, a README or a LICENSE is about
// the files.
func isInput(name string) bool {
	switch {
	case strings.HasSuffix(name, ".go"):
		return false
	case strings.HasPrefix(name, "NOTICE"), strings.HasPrefix(name, "README"), strings.HasPrefix(name, "LICENSE"):
		return false
	}
	return true
}

// copyTree copies the files of src that keep accepts to dst. It records
// the name of each copied file, relative to dst, in seen when seen is not
// nil.
func copyTree(src, dst string, keep func(string) bool, seen map[string]bool) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if !keep(filepath.ToSlash(rel)) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if seen != nil {
			seen[filepath.ToSlash(rel)] = true
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
}
