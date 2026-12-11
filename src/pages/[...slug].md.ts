// The Markdown twin of each page, at the address of the page with .md, such
// as /start/install.md. See src/lib/twins.ts. A static host does not send the
// headers of a response that the build makes, so docs/DEPLOY.md names the
// headers that the server sends for these files.
import type { APIRoute, GetStaticPaths } from "astro";
import { markdownHeaders, pageID, pages, twin } from "../lib/twins";

const fallback = new URL("https://okage.xoxo.sh");

export const getStaticPaths: GetStaticPaths = async () =>
  (await pages()).map((page) => ({ params: { slug: pageID(page) }, props: { page } }));

export const GET: APIRoute = ({ props, site }) =>
  new Response(twin(props.page, site ?? fallback), {
    headers: markdownHeaders(props.page, site ?? fallback),
  });
