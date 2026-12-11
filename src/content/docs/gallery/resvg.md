---
title: okage and resvg side by side
description: SVG filters, gradients, masks, markers and text from the resvg test suite, rendered by okage in pure Go next to the reference images of resvg, with the number of pixels that differ.
sidebar:
  order: 1
---

resvg has a test suite of SVG files, each with a reference image. okage holds
the suite and renders each file in its tests. The images below come from the build of this site. okage renders each file
300 pixels wide, with the fonts of the suite. Then the build counts the
pixels that differ from the reference image. A
pixel differs when one of its channels differs by more than 1, the rule of
the tests of resvg.

::gallery

Select the name of a test to read its SVG file. The files and the reference
images come from [resvg](https://github.com/linebender/resvg), under the
Apache-2.0 or MIT license.
