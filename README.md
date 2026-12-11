<div align="center">
  <img src="src/assets/okage.svg" alt="okage" width="480">
</div>

<div align="center">
  <a href="https://okage.xoxo.sh" title="okage.xoxo.sh">okage.xoxo.sh</a> |
  <a href="#run-it" title="Run it">Run it</a> |
  <a href="#for-agents" title="For agents">For agents</a> |
  <a href="#contributing" title="Contributing">Contributing</a> |
  <a href="#license" title="License">License</a>
</div>

<br/>

The site of [okage](https://github.com/xo/okage), at
[okage.xoxo.sh](https://okage.xoxo.sh). okage draws 2D graphics in pure Go:
it renders SVG files, draws Lottie animations, lays out text and TeX math,
and writes PDF files. The site shows each task with a Go program in
`examples/` and the image that the program draws.

okage draws every image of the site. `cmd/render` runs each example and draws the social image of each page. It
also renders a set of the resvg test suite, which the site shows next to the
reference images of resvg.

The site is static. Astro and Starlight build it, and its pages are Markdown
files in `src/content/docs/`.

## Run it

You need Node.js 22.23.4 or later, pnpm 12.26.0 and Go 1.27.3 or later.

```sh
pnpm install
pnpm run dev
```

Run an example in its folder, such as `cd examples/svg-to-png && go run .`.
Draw the images of the site again with `go run ./cmd/render`.

## For agents

The site gives every page as Markdown for coding agents: `/llms.txt`,
`/llms-full.txt`, and the address of a page with `.md`. An agent that works on
this repository reads [AGENTS.md](AGENTS.md) first.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report a problem of okage in the
[discussions of okage](https://github.com/xo/okage/discussions), and a
problem of this site in the
[discussions of okage-site](https://github.com/xo/okage-site/discussions).

## License

MIT. See [LICENSE](LICENSE). The fonts in `examples/fonts/`, the animation in
`examples/lottie/` and the files of the resvg test suite in `public/gallery/`
keep their own licenses.
