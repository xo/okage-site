// The text of the Markdown twins of the pages, of llms.txt and of
// llms-full.txt, for agents. A twin is the Markdown file of a page, with each
// directive replaced by Markdown (src/lib/directives.mjs). The pages and the
// twins come from the same files, so they hold the same facts. See D4.
import { getCollection, type CollectionEntry } from "astro:content";
import { expand, okageVersion } from "./directives.mjs";

type Page = CollectionEntry<"docs">;

/** pageID returns the id of a page. The home page has the id "" or "index", by the version of Starlight. */
export function pageID(p: Page): string {
  return p.id || "index";
}

/** The groups of the sidebar, in its order, with their folders. */
export const groups: [string, string][] = [
  ["Get started", "start"],
  ["Guides", "guides"],
  ["Gallery", "gallery"],
  ["Reference", "reference"],
  ["Project", "project"],
];

/** pages returns the pages of the site, in the order of the sidebar. */
export async function pages(): Promise<Page[]> {
  const all = await getCollection("docs");
  const order = (p: Page) => p.data.sidebar?.order ?? 1000;
  const out: Page[] = all.filter((p) => pageID(p) === "index");
  for (const [, dir] of groups) {
    out.push(
      ...all
        .filter((p) => p.id.startsWith(dir + "/"))
        .sort((a, b) => order(a) - order(b) || a.data.title.localeCompare(b.data.title))
    );
  }
  return out;
}

/** twinPath returns the address of the twin of a page, such as /start/install.md. */
export function twinPath(p: Page): string {
  return `/${pageID(p)}.md`;
}

/** pagePath returns the address of a page, such as /start/install/. */
export function pagePath(p: Page): string {
  return pageID(p) === "index" ? "/" : `/${p.id}/`;
}

/** twin returns the Markdown twin of a page. */
export function twin(p: Page, site: URL): string {
  const head = [`# ${p.data.title}`, ""];
  if (p.data.description) head.push(`> ${p.data.description}`, "");
  head.push(
    `The page: ${new URL(pagePath(p), site)}`,
    "",
    `The code of this page uses the Go module github.com/xo/okage ${okageVersion()}.`,
    "",
    ""
  );
  return head.join("\n") + expand(p.body ?? "", `src/content/docs/${pageID(p)}.md`).trim() + "\n";
}

/** markdownHeaders are the headers of a twin: its type, and the page that is its canonical form. */
export function markdownHeaders(p: Page, site: URL): Record<string, string> {
  return {
    "Content-Type": "text/markdown; charset=utf-8",
    Link: `<${new URL(pagePath(p), site)}>; rel="canonical"`,
  };
}
