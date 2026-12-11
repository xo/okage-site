---
title: Install okage
description: Add okage to a Go module with go get. okage needs Go 1.27.3 or later, and nothing else. It builds with CGO_ENABLED=0 for each platform that Go supports.
sidebar:
  order: 1
---

okage is a Go module, `github.com/xo/okage`. Add it to your module with this
command:

```sh
go get github.com/xo/okage
```

okage needs Go 1.27.3 or later. It uses no cgo, so a program that imports it
builds with `CGO_ENABLED=0`. It does not need a C compiler, a C library or a
WebAssembly runtime.

## Import a package

Import only the packages that you use. Each one is a directory of the module:

```go
import (
	"github.com/xo/okage"        // paths, paints and pixmaps: the port of tiny-skia
	"github.com/xo/okage/svg"    // SVG files: the port of resvg and usvg
	"github.com/xo/okage/lottie" // Lottie animations: the port of velato
	"github.com/xo/okage/pdf"    // PDF files: the port of krilla
)
```

The root package imports only the Go standard library. `svg` also uses
`golang.org/x/image/webp` to decode WebP images.
[Packages](/reference/packages/) lists each package.

## Check the install

Run the program of [Render SVG to PNG](/start/svg-to-png/). It renders an
SVG file to a PNG file.

## Build for another platform

Because okage is pure Go, a cross build needs only `GOOS` and `GOARCH`:

```sh
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

[Builds without cgo](/guides/builds/) also covers the SIMD build and TinyGo.
