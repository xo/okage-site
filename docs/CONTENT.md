# Content

This document says how to write a page and how to add an example.

## A page

A page is a Markdown file in a folder of `src/content/docs/`: `start/`,
`guides/`, `gallery/`, `reference/` or `project/`. The folder is its group
in the sidebar. Its frontmatter has these fields:

| Field           | What it holds                                                                            |
| --------------- | ---------------------------------------------------------------------------------------- |
| `title`         | The task of the page, as a person searches for it, such as "Render SVG to PNG in Go"     |
| `description`   | One or two sentences that say what the page gives. Search engines and `llms.txt` show it |
| `sidebar.order` | The place of the page in its group                                                       |

Write the answer in the first sentence. Then give the program, then explain
the parts and the limits. Link the API documentation on pkg.go.dev, and do
not copy it. A new folder of pages needs a group in the sidebar in
`astro.config.mjs`, in `src/lib/twins.ts` and in `src/components/Head.astro`.

Check each name of the API with `go doc` before a page states it. Check each
fact about okage in `docs/STATUS.md` of okage before a page states it.

## An example

An example is a folder `examples/<name>/` with a complete program in
`main.go`. Its other files are its inputs. The program reads its inputs from
the current folder and writes its outputs there. It reads fonts from
`fonts/`, which is a copy of `examples/fonts/`.

1. Write `examples/<name>/main.go` and its inputs.
2. Run `go run ./cmd/render`. It runs each example and saves its outputs in
   `public/examples/<name>/`.
3. Show the example in a page with
   `::program[alt text of its image]{name="<name>"}`.
4. Run `bash scripts/precommit.sh`.

The output must be the same on each computer: no time, no temporary path and
no font of the system. The test of `internal/example` compares the bytes.

## An animation

An example that draws the frames of a Lottie file writes them side by side in
one PNG file, and prints its frame rate as "`<n>` frames at `<rate>` frames
per second". Show it with
`::animation[alt text]{name="<name>" file="<strip>.png" lottie="<file>.json"}`.
The page then plays the Lottie file with lottie-web at the left, and the
frames of okage at the right (D10). Without `lottie`, the page shows the
frames of okage only.

## The gallery

`internal/gallery/gallery.go` lists the tests of the resvg suite that the
gallery shows. To change the gallery, change the list and run
`go run ./cmd/render`.

## A new version of okage

1. Run `go get github.com/xo/okage@<version>` and `go mod tidy`.
2. Run `go run ./cmd/render`. It renders the examples, the gallery, the logo
   and the social images again.
3. Read the diff of `public/` and of `src/data/generated/`. A changed image
   is a change of okage. Make sure that it is the change that the release
   notes of okage name.
4. Run `bash scripts/precommit.sh`.
