// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { directives } from "./src/lib/directives.mjs";

// SITE_URL is the address that the build is published at.
const site = process.env.SITE_URL ?? "https://okage.xoxo.sh";

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: { processor: satteri({ mdastPlugins: [directives()] }) },
  integrations: [
    starlight({
      title: "okage",
      description:
        "okage draws 2D graphics in pure Go, with no cgo: it renders SVG to PNG, draws Lottie animations, lays out text and TeX math, and writes PDF files. It ports tiny-skia and resvg.",
      // The logo is the word okage, so it replaces the title in the header.
      logo: { src: "./src/assets/okage.svg", replacesTitle: true, alt: "okage" },
      favicon: "/favicon.png",
      head: [
        { tag: "link", attrs: { rel: "apple-touch-icon", href: "/apple-touch-icon.png" } },
        { tag: "meta", attrs: { name: "theme-color", content: "#0d1b2a" } },
      ],
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/okage" }],
      editLink: { baseUrl: "https://github.com/xo/okage-site/edit/main/" },
      customCss: ["./src/styles/site.css"],
      // The Go code has the colors of the style onedark of transit. The other
      // code blocks take the same theme of Shiki, so every block looks the
      // same.
      expressiveCode: { themes: ["one-dark-pro"] },
      components: { Head: "./src/components/Head.astro" },
      lastUpdated: true,
      // A link to a page that does not exist stops the build. The twins,
      // llms.txt and robots.txt are endpoints of src/pages/, so they are
      // named here.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/llms.txt" ||
            link === "/llms-full.txt" ||
            link === "/robots.txt" ||
            link.endsWith(".md") ||
            link.startsWith("/examples/") ||
            link.startsWith("/gallery/"),
        }),
      ],
      sidebar: [
        { label: "Get started", items: [{ autogenerate: { directory: "start" } }] },
        { label: "Guides", items: [{ autogenerate: { directory: "guides" } }] },
        { label: "Gallery", items: [{ autogenerate: { directory: "gallery" } }] },
        { label: "Reference", items: [{ autogenerate: { directory: "reference" } }] },
        { label: "Project", items: [{ autogenerate: { directory: "project" } }] },
      ],
    }),
  ],
});
