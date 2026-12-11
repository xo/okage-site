// Runs before `astro dev` and `astro build`. It writes
// src/data/generated/highlight.json, the colors of the Go code of the site
// (see src/lib/highlight.mjs), and makes sure that cmd/render wrote the data
// of the examples and of the gallery.
//
//   node scripts/prepare.mjs

import { existsSync } from "node:fs";
import { join } from "node:path";
import { write as writeHighlight } from "../src/lib/highlight.mjs";

const root = new URL("..", import.meta.url).pathname;

for (const name of ["examples.json", "gallery.json"]) {
  if (!existsSync(join(root, "src", "data", "generated", name))) {
    throw new Error(`src/data/generated/${name} does not exist. Run go run ./cmd/render`);
  }
}

// The colors of the Go code of the site, from the program cmd/highlight (D7).
const texts = writeHighlight();
console.log(`highlight: colored ${texts} Go texts with transit`);
