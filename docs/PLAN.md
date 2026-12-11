# Plan

This file is the plan of the pages of the site, and the questions that are
open for the maintainers.

## The pages

The site shows okage with task pages, each with a program that the build
runs and the image that it draws. GPT-6 Astra and Gemini 3.1 Pro agreed on
2026-12-11 that task pages are what people and agents find (D6).

| Group       | Pages                                                                                                                                                |
| ----------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| Get started | Install okage, Render SVG to PNG in Go                                                                                                               |
| Guides      | Draw paths and gradients, Render text in many scripts, Lay out TeX math, Render Lottie animations in Go, Convert SVG to PDF in Go, Build without cgo |
| Gallery     | okage and resvg side by side                                                                                                                         |
| Reference   | Packages, Fidelity                                                                                                                                   |
| Project     | About okage, For agents                                                                                                                              |

The site does not copy the API reference. It links to pkg.go.dev.

## Open questions

1. Does the site need the web editor of chromedp-site, Sveltia CMS at
   `/admin/`? D2 leaves it out for now.
2. Which comparison pages come first? docs/DISCOVERY.md lists them under
   "Later".
3. The license of the content of the site. `LICENSE` is the MIT license, as
   on chromedp-site. The fonts, the animation and the files of the resvg
   suite keep their own licenses.
