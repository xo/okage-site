// The directives of the pages, and their text for the Markdown twins of the
// pages. A page is Markdown with these leaf directives, each on a line of its
// own (D3):
//
//   ::program[Alt text of the output]{name="svg-to-png"}
//   ::animation[Alt text]{name="lottie" file="strip.png" lottie="fire.json"}
//   ::gallery
//
// ::program shows the program examples/<name>/main.go, its inputs, what it
// prints and the images that it writes, which cmd/render saved in
// public/examples/<name>/. ::animation plays a strip of frames that an
// example wrote, with CSS. With lottie, it also plays the Lottie file of the
// example with lottie-web, next to the frames. ::gallery shows the tests of the resvg test suite
// that cmd/render rendered. A wrong directive stops the build. The functions
// of this file give the HTML of the site and the Markdown of the twins
// (src/pages/[...slug].md.ts), so both show the same facts. See
// docs/CONTENT.md.

import { existsSync, readFileSync } from "node:fs";
import { codeHTML } from "./highlight.mjs";
import { pathToFileURL } from "node:url";

// The root of the repository. The build and the tests run there. Vite bundles
// this file for the endpoints of src/pages/, so a path relative to the file
// does not work.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;

/** The address of the repository on GitHub, for the links to the files. */
export const repoURL = "https://github.com/xo/okage-site";

/** The address of the site, for the absolute links of the twins. */
export const siteURL = process.env.SITE_URL ?? "https://okage.xoxo.sh";

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** readJSON reads a file of src/data/generated/, which cmd/render writes. */
function readJSON(name, where) {
  const file = new URL(`src/data/generated/${name}`, root);
  if (!existsSync(file)) {
    throw new Error(`${where}: src/data/generated/${name} does not exist. Run go run ./cmd/render`);
  }
  return JSON.parse(readFileSync(file, "utf8"));
}

/** examples returns src/data/generated/examples.json. */
export function examples(where = "a page") {
  return readJSON("examples.json", where);
}

/** gallery returns src/data/generated/gallery.json. */
export function gallery(where = "a page") {
  return readJSON("gallery.json", where);
}

/** okageVersion returns the version of okage that the examples use. */
export function okageVersion() {
  return examples("the version of okage").okage;
}

/** example returns the facts of the example name, or throws. */
function example(name, where) {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: the directive needs name="<name>", with a-z, 0-9 and -`);
  }
  const ex = examples(where).examples[name];
  if (!ex) {
    throw new Error(`${where}: examples/${name}/ has no outputs. Run go run ./cmd/render`);
  }
  return ex;
}

// The language of a code block of an input file, by its extension.
const langs = { svg: "xml", json: "json", html: "html", css: "css", txt: "text" };

/** fence returns a Markdown code block. */
const fence = (lang, title, text) =>
  "````" + lang + (title ? ` title="${title}"` : "") + "\n" + text.replace(/\n+$/, "") + "\n````";

/** The largest input file, in bytes, that a page shows in full. */
const maxInput = 4096;

/**
 * programMarkdown returns the program of examples/<name>/, its inputs, what
 * it prints and its outputs, as Markdown. The site and the twins use the same
 * text. The code is read from the files, so a page never holds a copy.
 */
export function programMarkdown(name, alt, where = "a page", absolute = false) {
  const ex = example(name, where);
  const dir = new URL(`examples/${name}/`, root);
  const base = absolute ? siteURL : "";
  const out = [fence("go", "main.go", readFileSync(new URL("main.go", dir), "utf8"))];
  for (const input of ex.inputs ?? []) {
    const text = readFileSync(new URL(input, dir), "utf8");
    const link = `${repoURL}/blob/main/examples/${name}/${input}`;
    if (text.length <= maxInput) {
      const lang = langs[input.split(".").pop()] ?? "text";
      out.push(`The program reads [${input}](${link}):`, fence(lang, input, text));
    } else {
      out.push(
        `The program reads [${input}](${link}), a file of ${Math.round(text.length / 1024)} KB.`
      );
    }
  }
  const run =
    "In a folder with these files" +
    (needsFonts(name) ? " and the folder [fonts](" + repoURL + "/tree/main/examples/fonts)" : "") +
    ", run `go mod init example`, `go get github.com/xo/okage@" +
    okageVersion() +
    "` and `go run .`.";
  out.push(run);
  if (ex.stdout) out.push("It prints:", fence("text", "", ex.stdout));
  for (const o of ex.outputs) {
    const url = `${base}/examples/${name}/${o.name}`;
    if (o.width) {
      out.push(`It writes [${o.name}](${url}), ${o.width} by ${o.height} pixels:`);
      if (o.width <= 4 * o.height) out.push(`![${alt}](${url})`);
    } else {
      out.push(`It writes [${o.name}](${url}), ${o.bytes} bytes.`);
    }
  }
  return out.join("\n\n");
}

/** needsFonts reports whether the program of an example reads fonts/. */
function needsFonts(name) {
  const text = readFileSync(new URL(`examples/${name}/main.go`, root), "utf8");
  return text.includes('"fonts"');
}

/**
 * programSite returns the program of an example for a page of the site: the
 * Go code with the colors of transit, and the rest as Markdown. The images
 * get their size, so the page does not move as they load.
 */
export function programSite(name, alt, where = "a page") {
  const ex = example(name, where);
  let md = programMarkdown(name, alt, where).replace(
    /^````go title="([^"]+)"\n([\s\S]*?)\n````$/gm,
    (block, title, text) => {
      const html = codeHTML(text, title);
      return html ? `\n${html}\n` : block;
    }
  );
  for (const o of ex.outputs) {
    if (!o.width) continue;
    const url = `/examples/${name}/${o.name}`;
    md = md.replace(
      `![${alt}](${url})`,
      `<figure class="ok-output"><img src="${url}" width="${o.width}" height="${o.height}" ` +
        `alt="${escape(alt)}" loading="lazy" decoding="async" /></figure>`
    );
  }
  return md;
}

/**
 * animationFacts returns the frames of a strip that an example wrote: the
 * frames are square and side by side, and the example prints the frame rate.
 * lottie names the Lottie file of the example, or is "".
 */
function animationFacts(name, file, lottie, where) {
  const ex = example(name, where);
  const o = ex.outputs.find((x) => x.name === file);
  if (!o?.width) throw new Error(`${where}: examples/${name} writes no image ${file}`);
  if (lottie && !(ex.inputs ?? []).includes(lottie)) {
    throw new Error(`${where}: examples/${name} has no input ${lottie}`);
  }
  const frames = Math.round(o.width / o.height);
  const rate = Number(/at ([\d.]+) frames per second/.exec(ex.stdout ?? "")?.[1] ?? 30);
  return {
    url: `/examples/${name}/${file}`,
    lottie: lottie ? `/inputs/${name}/${lottie}` : "",
    size: o.height,
    frames,
    rate,
  };
}

/** stripHTML returns the element that plays a strip of frames with CSS. */
function stripHTML(a, alt) {
  const seconds = (a.frames / a.rate).toFixed(3);
  return (
    `<div class="ok-anim__view" role="img" aria-label="${escape(alt)}" style="` +
    `--ok-anim-url:url(${a.url});--ok-anim-size:${a.size}px;--ok-anim-frames:${a.frames};` +
    `--ok-anim-width:${a.size * a.frames}px;--ok-anim-time:${seconds}s"></div>`
  );
}

/**
 * animationSite returns the HTML of an animation. With a Lottie file, it has
 * two panes: lottie-web plays the Lottie file in the browser, and next to it
 * CSS plays the frames that okage drew. src/scripts/lottie.ts starts the
 * player. Without a Lottie file, it has the frames of okage only.
 */
export function animationSite(name, file, lottie, alt, where) {
  const a = animationFacts(name, file, lottie, where);
  if (!a.lottie) {
    return (
      `<figure class="ok-anim not-content">${stripHTML(a, alt)}` +
      `<figcaption>${escape(alt)}. ${a.frames} frames that okage drew, played at ${a.rate} frames per second.</figcaption>` +
      `</figure>`
    );
  }
  const lottieName = lottie.split("/").pop();
  return (
    `<figure class="ok-anim ok-anim--pair not-content">` +
    `<div class="ok-anim__panes">` +
    `<div class="ok-anim__pane"><span class="ok-anim__label">The Lottie file, in your browser</span>` +
    `<button type="button" class="ok-lottie" data-src="${a.lottie}" style="--ok-anim-size:${a.size}px" ` +
    `aria-label="${escape(alt)}, played by lottie-web. Select it to pause or play it."></button></div>` +
    `<div class="ok-anim__pane"><span class="ok-anim__label">The frames that okage drew</span>${stripHTML(a, alt + ", drawn by okage")}</div>` +
    `</div>` +
    `<figcaption>${escape(alt)}. At the left, <a href="https://github.com/airbnb/lottie-web">lottie-web</a> plays ` +
    `<a href="${a.lottie}"><code>${escape(lottieName)}</code></a> as SVG in your browser. At the right, CSS plays the ` +
    `${a.frames} frames that okage drew from the same file, at ${a.rate} frames per second. ` +
    `Select the player to pause it.</figcaption>` +
    `</figure>`
  );
}

/** animationMarkdown returns the text of an animation for a Markdown twin. */
export function animationMarkdown(name, file, lottie, alt, where) {
  const a = animationFacts(name, file, lottie, where);
  const source = a.lottie ? ` The Lottie file is ${siteURL}${a.lottie}.` : "";
  return `Animation: ${alt}. okage drew ${a.frames} frames, each ${a.size} by ${a.size} pixels, at ${a.rate} frames per second. They are side by side in ${siteURL}${a.url}.${source}`;
}

/** verdict returns what a page says about a test of the gallery. */
function verdict(it) {
  return it.differ === 0
    ? "Same pixels as resvg"
    : `${it.differ} of ${it.pixels} pixels differ from resvg`;
}

/** galleryMarkdown returns the gallery as a Markdown table, for the twins. */
export function galleryMarkdown(where) {
  const g = gallery(where);
  const rows = g.items.map(
    (it) =>
      `| ${it.title} | \`${it.test}\` | [okage](${siteURL}/gallery/${it.slug}.okage.png) | [resvg](${siteURL}/gallery/${it.slug}.resvg.png) | [SVG](${siteURL}/gallery/${it.slug}.svg) | ${verdict(it)} |`
  );
  const same = g.items.filter((it) => it.differ === 0).length;
  return [
    `okage ${g.okage} rendered ${g.items.length} tests of the resvg test suite, ${g.width} pixels wide. ` +
      `${same} of them have the same pixels as the reference images of resvg: no channel of a pixel differs by more than 1.`,
    "",
    "| Test | File | okage | resvg | Source | Result |",
    "| --- | --- | --- | --- | --- | --- |",
    ...rows,
  ].join("\n");
}

/** gallerySite returns the gallery as a grid of figures. */
export function gallerySite(where) {
  const g = gallery(where);
  const same = g.items.filter((it) => it.differ === 0).length;
  const img = (it, who) =>
    `<img src="/gallery/${it.slug}.${who}.png" width="${it.width}" height="${it.height}" ` +
    `alt="${escape(it.title)}, rendered by ${who}" loading="lazy" decoding="async" />`;
  const figures = g.items
    .map(
      (it) =>
        `<figure class="ok-pair" id="${it.slug}">` +
        `<div class="ok-pair__images">` +
        `<div><span class="ok-pair__label">okage</span>${img(it, "okage")}</div>` +
        `<div><span class="ok-pair__label">resvg</span>${img(it, "resvg")}</div>` +
        `</div>` +
        `<figcaption><strong>${escape(it.title)}</strong>` +
        `<span class="ok-pair__test"><a href="/gallery/${it.slug}.svg"><code>${escape(it.test)}.svg</code></a></span>` +
        `<span class="ok-pair__verdict${it.differ === 0 ? " ok-pair__verdict--same" : ""}">${escape(verdict(it))}</span>` +
        `</figcaption></figure>`
    )
    .join("");
  return (
    `<p>okage ${escape(g.okage)} rendered ${g.items.length} tests of the resvg test suite, ` +
    `${g.width} pixels wide. ${same} of them have the same pixels as the reference images of resvg.</p>` +
    `<div class="ok-gallery not-content">${figures}</div>`
  );
}

/**
 * expand returns the Markdown of a page with each directive replaced by its
 * Markdown, for the twins of the pages and for llms-full.txt.
 */
export function expand(markdown, where) {
  return markdown.replace(
    /^::(program|animation|gallery)(?:\[([^\]]*)\])?(?:\{([^}]*)\})?[ \t]*$/gm,
    (_, directive, caption = "", attrs = "") => {
      const name = /name="([^"]*)"/.exec(attrs)?.[1] ?? "";
      const file = /file="([^"]*)"/.exec(attrs)?.[1] ?? "";
      const lottie = /lottie="([^"]*)"/.exec(attrs)?.[1] ?? "";
      switch (directive) {
        case "program":
          return programMarkdown(name, caption, where, true);
        case "animation":
          return animationMarkdown(name, file, lottie, caption, where);
        default:
          return galleryMarkdown(where);
      }
    }
  );
}

/**
 * The Satteri plugin of the directives.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function directives() {
  return {
    name: "okage-directives",
    leafDirective(node, ctx) {
      const where = ctx.fileURL ? decodeURIComponent(new URL(ctx.fileURL).pathname) : "a page";
      const name = node.attributes?.name ?? "";
      const caption = ctx.textContent(node).trim();
      switch (node.name) {
        case "program":
          return { raw: programSite(name, caption, where), mdxExpressions: false };
        case "animation":
          return {
            raw: animationSite(
              name,
              node.attributes?.file ?? "",
              node.attributes?.lottie ?? "",
              caption,
              where
            ),
            mdxExpressions: false,
          };
        case "gallery":
          return { raw: gallerySite(where), mdxExpressions: false };
      }
    },
    // A code block of Go gets the colors of transit (D7). The other code
    // blocks, and a Go text that highlight.json does not hold, stay with
    // Expressive Code.
    code(node) {
      if (node.lang !== "go") return;
      const title = /title="([^"]*)"/.exec(node.meta ?? "")?.[1] ?? "";
      const html = codeHTML(node.value, title);
      if (html) return { raw: html, mdxExpressions: false };
    },
  };
}
