// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org and src/lib/twins.ts.
import type { APIRoute } from "astro";
import { okageVersion } from "../lib/directives.mjs";
import { groups, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://okage.xoxo.sh");
  const all = await pages();
  const lines = [
    "# okage",
    "",
    "> okage draws 2D graphics in pure Go, with no cgo, no C library and no WebAssembly runtime. It renders SVG files to PNG, draws Lottie animations, lays out text and TeX math, and writes PDF files. It is a port of tiny-skia and resvg, and of velato, krilla and other Rust and Python projects.",
    "",
    `The Go module is github.com/xo/okage. The examples of this site use ${okageVersion()}, and each one is a complete program that the build of the site runs. The documentation of the API is at https://pkg.go.dev/github.com/xo/okage. The source is at https://github.com/xo/okage. The address of this site is not an import path.`,
    "",
    "Each link below is the Markdown of a page. /llms-full.txt holds every page in one file.",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of inGroup) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  lines.push(
    "",
    "## Optional",
    "",
    `- [The home page](${new URL("/index.md", base)}): what okage is, in short`,
    `- [Everything in one file](${new URL("/llms-full.txt", base)}): every page of this site`
  );
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
