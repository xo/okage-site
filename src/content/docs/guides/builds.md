---
title: Build without cgo
description: okage is pure Go, so it cross compiles with CGO_ENABLED=0, runs in a small container, and builds with TinyGo. It has a scalar build and a SIMD build that give the same bytes.
sidebar:
  order: 6
---

okage uses no cgo. A program that imports it builds with `CGO_ENABLED=0` for
each platform that Go supports, with no C compiler and no system library.

## Cross compile

```sh
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o app ./cmd/app
```

The binary runs in a container from `scratch` or `distroless/static`. If the
program renders text, give it its fonts with `svg.WithFontFile` or
`svg.WithFontFS`, because such a container has no system fonts.

## The SIMD build

okage uses SIMD where Go can, and its scalar code is the fallback. SIMD
(single instruction, multiple data) means one instruction that works on
several values at once. Go 1.27 has SIMD only as an experiment, so okage has
two builds:

1. The scalar build is the default.
2. The SIMD build uses the package `simd/archsimd` of Go on amd64, arm64 and
   WebAssembly. A program gets it when it builds with `GOEXPERIMENT=simd`.

```sh
GOEXPERIMENT=simd go build ./...
```

Both builds give the same bytes for each image. On an amd64 CPU without AVX2,
the SIMD build uses the scalar code.

## TinyGo

okage builds with [TinyGo](https://tinygo.org), which always uses the scalar
code. A build for WebAssembly is a goal that each package keeps in mind.

## The same bytes on each architecture

Go fuses a multiplication and an addition into one instruction on some
architectures, such as arm64 and s390x. okage stops that fusion where it
changes a result. The tests of okage run on amd64, on 386, on arm64, and on
s390x, which stores numbers big-endian. Each gives the same bytes, so an
image from an arm64 server is the same as an image from an amd64 laptop.
