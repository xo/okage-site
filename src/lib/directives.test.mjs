// Tests of src/lib/directives.mjs. They read the files that cmd/render
// wrote. Run them with node --test "src/lib/*.test.mjs".
import assert from "node:assert/strict";
import { test } from "node:test";
import { examples, expand, gallery } from "./directives.mjs";

test("each example that a page names has outputs", () => {
  const ex = examples();
  for (const name of ["svg-to-png", "shapes", "text", "math", "lottie", "svg-to-pdf"]) {
    assert.ok(ex.examples[name]?.outputs.length > 0, name);
  }
});

test("a twin holds the program and an absolute link to its image", () => {
  const md = expand('::program[A sunset]{name="svg-to-png"}', "a test");
  assert.match(md, /````go title="main.go"/);
  assert.match(md, /!\[A sunset\]\(https?:\/\/[^)]+\/examples\/svg-to-png\/output\.png\)/);
  assert.match(md, /go get github\.com\/xo\/okage@v\d/);
});

test("an animation with a Lottie file has a player and the frames of okage", () => {
  const md = expand(
    '::animation[Fire]{name="lottie" file="strip.png" lottie="fire.json"}',
    "a test"
  );
  assert.match(md, /\/inputs\/lottie\/fire\.json/);
  assert.match(md, /\/examples\/lottie\/strip\.png/);
});

test("the gallery lists each test with its result", () => {
  const md = expand("::gallery", "a test");
  for (const it of gallery().items) assert.ok(md.includes(it.test), it.test);
});

test("a wrong name stops the build", () => {
  assert.throws(() => expand('::program[x]{name="nothere"}', "a test"), /examples\/nothere/);
});
