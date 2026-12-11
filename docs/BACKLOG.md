# okage-site backlog

This file records the planned work for the site. Each item names the files
it touches.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three
rules govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status
in that heading, such as "Done", with its date.

## W1. Serve the site at okage.xoxo.sh

Another session sets up the server in `xoxo/infra`. docs/DEPLOY.md names what
the server must do. When it is done, check each address of "Check a deploy".

## W2. The steps after the launch

The steps of "What the maintainers do after the launch" in
docs/DISCOVERY.md: Search Console, Bing Webmaster Tools, the website and the
topics of `xo/okage` on GitHub, and the link in its README and its doc
comment. Each step needs a maintainer.

## W3. IndexNow

Send each new or changed page to IndexNow after each deploy. It needs a key
file in `public/` and a step after the deploy. Files: `public/`,
`docs/DEPLOY.md`.

## W4. Comparison pages

"okage and other Go libraries", and a guide to move from a cgo binding of
resvg. See "Later" in docs/DISCOVERY.md. Files: `src/content/docs/guides/`,
`examples/`.

## W5. More examples

Examples that the models named, each a folder of `examples/` and a page:

1. A filter of `filter` on an `image.NRGBA`, such as a blur or a color
   matrix.
2. Fonts from an `embed.FS`, for a program with no font file next to it.
3. Text without SVG, with `svg.ShapeText` and `typesetting/shaping`.
4. A PDF with text and fonts, with `pdf` alone.

## W6. A test of the repository

A Go test that makes sure that each decision has a row in
`docs/decisions/README.md`. It also makes sure that each document is in the
table of `AGENTS.md`, as `internal/repo` of chromedp-site does. Files:
`internal/repo/`.

## W7. The README example of okage stretches the logo

`README.md` of okage renders `docs/okage.svg` with `svg.WithWidth(480)`
alone. The default scale mode `ScaleNone` keeps the height of the file, so
`docs/images/svg.png` of okage is the logo stretched to 480 by 508 pixels.
The example needs `svg.WithScaleMode(svg.ScaleBestFit)`. This is a change of
okage, not of this site. Tell a maintainer.
