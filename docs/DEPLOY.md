# Deploy

The site is the folder `dist/` that `pnpm run build` makes. It is plain
files, and any static server serves it. The infrastructure of `xoxo.sh`
serves it at `https://okage.xoxo.sh` (D9). Another session sets that up, in
the repository `xoxo/infra`.

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

`pnpm run build` runs `scripts/prepare.mjs`, which colors the Go code with
`cmd/highlight` (D7), and then `astro build`. So the build needs Go 1.27.3 or
later, and the Go modules of `go.mod`. It does not run `cmd/render`, because
the images that `cmd/render` writes are committed.

| Variable   | What it sets                                                                                                   | Default                 |
| ---------- | -------------------------------------------------------------------------------------------------------------- | ----------------------- |
| `SITE_URL` | the address of the site, for the canonical addresses, the sitemap, the social images, the twins and `llms.txt` | `https://okage.xoxo.sh` |

A preview build at another address must set `SITE_URL` to that address. The
server of a preview must send `X-Robots-Tag: noindex` for each file, so that
a search engine does not index a copy of the site.

## What the server must do

The static server of `okage.xoxo.sh` must do these things. Each one is a
setting of the server, because a static build cannot send a header.

1. Serve `https` only, and send each `http` request to `https` with a
   permanent redirect.
2. Send `Content-Type: text/markdown; charset=utf-8` for each file that ends
   in `.md`.
3. Send `Link: <https://okage.xoxo.sh/<page>/>; rel="canonical"` for each
   file `<page>.md`, and `Link: <https://okage.xoxo.sh/>; rel="canonical"`
   for `/index.md`. A search engine then indexes the page and not its twin
   (D4).
4. Send `Content-Type: text/plain; charset=utf-8` for `llms.txt`,
   `llms-full.txt` and `robots.txt`.
5. Serve `404.html` with the status 404 for an address that has no file.
6. Send `Cache-Control: public, max-age=31536000, immutable` for the files of
   `/_astro/`, because their names hold a hash of their content. Send a short
   cache time, such as `max-age=300`, for the other files.
7. Compress the HTML, CSS, JavaScript, Markdown, text, SVG and JSON files
   with gzip or brotli.
8. Put no challenge, CAPTCHA or bot filter in front of the site. Such a
   filter stops the crawlers of search engines and of AI assistants
   (docs/DISCOVERY.md).

The server can also answer a request for a page with the header
`Accept: text/markdown` with its twin. That is optional.

## Check a deploy

After a deploy, make sure that these addresses give what the column says:

| Address                                     | Result                                                |
| ------------------------------------------- | ----------------------------------------------------- |
| `https://okage.xoxo.sh/`                    | The home page, with the logo                          |
| `https://okage.xoxo.sh/start/svg-to-png.md` | Markdown, with the headers of item 2 and item 3       |
| `https://okage.xoxo.sh/llms.txt`            | The index for agents                                  |
| `https://okage.xoxo.sh/robots.txt`          | The rules for crawlers and the address of the sitemap |
| `https://okage.xoxo.sh/sitemap-index.xml`   | The sitemap                                           |
| `https://okage.xoxo.sh/og/index.png`        | The social image of the home page                     |
| `https://okage.xoxo.sh/nothere`             | The page 404, with the status 404                     |
