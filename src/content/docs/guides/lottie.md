---
title: Render Lottie animations in Go
description: Load a Lottie file or a dotLottie archive in pure Go with okage, the port of velato, and draw each frame to an image.
sidebar:
  order: 4
---

`lottie` is the port of velato. It reads Lottie files and dotLottie archives,
and draws each frame. It gives the same drawing calls as velato for each of
the 879 Noto animated emoji.

::animation[The animated fire emoji of Noto]{name="lottie" file="strip.png" lottie="fire.json"}

This program draws each frame of the animation at 128 by 128 pixels, and
saves them side by side. The site plays that strip above, next to the Lottie
file itself:

::program[Each frame of the animated fire emoji, side by side]{name="lottie"}

The animation is the fire emoji of the
[Noto animated emoji](https://googlefonts.github.io/noto-emoji-animation/),
under the [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) license.

## Frames and time

- `Composition.FrameCount` gives the number of frames, and `FrameRate` the
  frames per second.
- `Composition.Duration` and `FrameDuration` give the same facts as a
  `time.Duration`.
- `Composition.Image(n, w, h)` draws the frame `n` into a new `*image.RGBA`
  of `w` by `h` pixels.
- `lottie.RenderFrame` draws a frame at any time, with a transform, onto a
  pixmap that you give.

## Files that do not follow the schema

Many tools write Lottie files that do not follow the schema exactly. `lottie`
reads a number with a fraction where the schema has an integer, and a number
in a string. It skips an unknown enumeration value, a layer of an unknown
type, and a shape of an unknown type.
