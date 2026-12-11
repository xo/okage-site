# D10. The Lottie example plays the Lottie file in the browser

Status: Decided. Amends D8.

The maintainer asked on 2026-12-11 that the page of the Lottie example show
the Lottie animation itself. So the page has two panes. At the left,
lottie-web plays the Lottie file of the example as SVG in the browser. At
the right, CSS plays the frames that okage drew from the same file. A reader
sees the animation and the output of okage side by side.

This is the one image of the site that okage does not draw (D8). lottie-web
is a package of `package.json`, and Vite bundles it with the site, so the
page loads nothing from another host (D5). `src/scripts/lottie.ts` loads it
only on a page that has a player. It uses the light build, which draws SVG
and does not run the expressions of a Lottie file.

`cmd/render` copies the inputs of each example to `public/inputs/<name>/`,
so the player loads `/inputs/lottie/fire.json`. A click pauses the player,
and a reader who asks for less motion sees its first frame.
