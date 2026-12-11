// robots.txt: every crawler can read every page, including the crawlers of
// search engines and of AI assistants. The sitemap lists the pages. See
// docs/DISCOVERY.md.
import type { APIRoute } from "astro";

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL("https://okage.xoxo.sh");
  const text = [
    "# okage.xoxo.sh: the documentation of okage, a Go module.",
    "# Every crawler is welcome. Agents: start at /llms.txt.",
    "User-agent: *",
    "Allow: /",
    "",
    `Sitemap: ${new URL("/sitemap-index.xml", base)}`,
    "",
  ].join("\n");
  return new Response(text, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
};
