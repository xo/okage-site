# D3. A page is Markdown, and anything more is a directive

Status: Proposed.

A page is a `.md` file, never `.mdx`. Anything that is more than Markdown is
a leaf directive on a line of its own. `src/lib/directives.mjs` turns each one into HTML for the site and into
Markdown for the twins (D4):

- `::program[alt text]{name="<example>"}` shows the program of
  `examples/<example>/`, its inputs, what it prints and its images.
- `::animation[alt text]{name="<example>" file="<strip>.png" lottie="<file>.json"}`
  plays a strip of frames that an example wrote, with CSS. With `lottie`, it
  also plays the Lottie file of the example in the browser with lottie-web,
  next to the frames (D10).
- `::gallery` shows the tests of the resvg suite that `cmd/render` drew.

A page never holds a copy of the code of an example. A wrong directive stops
the build.
