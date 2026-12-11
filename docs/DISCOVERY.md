# Discovery

This document says how people and agents find the site, and what the site
and the maintainers do for it (D6). It comes from the advice of GPT-6 Astra
and Gemini 3.1 Pro on 2026-12-11. Where the two disagreed, this document
says so.

## What people search for

People search for a task, such as "go svg renderer", "golang rasterize svg
to png", "pure go tiny-skia", "go lottie renderer" and "resvg go". So each
task has a page of its own, with the task in its title, its first heading and
its first sentence. The first page is "Render SVG to PNG in Go", because both
models named it as the page with the most value.

A task page has these parts:

1. One sentence that answers the question.
2. The command to install okage, with the module path `github.com/xo/okage`.
3. A complete program, with its imports and its errors, that the build runs.
4. The output of the program: what it prints and the image that it writes.
5. The limits, such as the fonts of the system, and the options to change
   them.
6. Links to the API documentation on pkg.go.dev.

## What the site does

| Item                                                                                                       | Where                                              |
| ---------------------------------------------------------------------------------------------------------- | -------------------------------------------------- |
| A title and a description for each page, with the task first                                               | the frontmatter of each page                       |
| A canonical address, `og:` tags and `twitter:card`                                                         | Starlight, from `site` in `astro.config.mjs`       |
| A social image of 1200 by 630 pixels for each page, with the logo and the title                            | `cmd/render/social.go`, served at `/og/<page>.png` |
| `og:image`, its size and its alt text, and `twitter:image`                                                 | `src/components/Head.astro`                        |
| `SoftwareSourceCode` and `WebSite` on the home page, `TechArticle` and `BreadcrumbList` on each other page | `src/components/Head.astro`                        |
| A sitemap of the HTML pages, without the twins                                                             | Starlight, at `/sitemap-index.xml`                 |
| robots.txt that lets every crawler in, with the address of the sitemap                                     | `src/pages/robots.txt.ts`                          |
| A Markdown twin of each page, `llms.txt` and `llms-full.txt`                                               | D4                                                 |
| Alt text and a size for each image, and a lazy load below the fold                                         | `src/lib/directives.mjs`                           |
| Files with descriptive names, such as `filters-feturbulence-type-fractalnoise.okage.png`                   | `internal/gallery`                                 |
| Pages with no script that they need to show their text                                                     | Starlight                                          |

robots.txt has one group for every crawler, `User-agent: *` with
`Allow: /`. That group lets in the crawlers of search engines, such as Googlebot and
bingbot. It also lets in the crawlers of AI assistants: OAI-SearchBot,
ChatGPT-User, Claude-SearchBot, Claude-User, PerplexityBot, GPTBot and
ClaudeBot. Gemini named each crawler in a group of its own. GPT-6
Astra said that a named group changes which rules apply to that crawler, so
one group for all is simpler and safe. The site uses one group.

## What the maintainers do after the launch

These steps need an account or a post, so an agent does not do them:

1. Verify `https://okage.xoxo.sh/` in Google Search Console as a URL-prefix
   property, and submit `/sitemap-index.xml`.
2. Verify the site in Bing Webmaster Tools, and submit the sitemap. Bing
   feeds DuckDuckGo and some AI assistants.
3. Inspect the home page and "Render SVG to PNG in Go" in each tool, and ask
   for them to be indexed.
4. On GitHub, set the website of `xo/okage` to `https://okage.xoxo.sh`. Add
   topics such as `golang`, `svg`, `svg-renderer`, `rasterizer`, `lottie`,
   `pdf`, `2d-graphics` and `pure-go`. Make the description say "pure Go"
   and "no cgo".
5. Link the site near the top of `README.md` of okage, and in the doc comment
   of the root package, so that pkg.go.dev shows the link.

## Later

1. IndexNow: send each new or changed page to Bing and the other engines
   that take part, after each deploy. It needs a key file on the site.
   Google does not take part.
2. Comparison pages: okage and other Go libraries, such as oksvg, rasterx,
   tdewolff/canvas and the cgo bindings of resvg. Each page names the exact
   repository, has a date, and says when to choose another library. Make
   sure of each fact before a page states it.
3. A guide to move from a cgo binding of resvg to okage, with both programs
   run side by side.
4. Posts: awesome-go, when okage meets its rules, Golang Weekly, a post on
   r/golang with code and images, and a "Show HN" with the gallery. Link the
   page that shows the claim, not only the home page.
5. An image sitemap, if the gallery grows large.

## What the site does not do

The models called these a myth or of no use, so the site does not do them:

- The tag `meta keywords`. No search engine uses it.
- `FAQPage` data. Google shows it only for sites of governments and of
  health.
- `priority` and `changefreq` in the sitemap. Google ignores them.
- A target for the density of a keyword.
- A belief that `llms.txt` or structured data ranks a page higher. They help
  an agent read the site and a search engine understand it. They do not rank
  it.
- A belief that a subdomain of `xoxo.sh` gets the rank of other sites on
  `xoxo.sh`. The site earns its own rank with its own links.
