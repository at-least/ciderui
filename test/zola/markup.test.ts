// markupProblems over planted pages: each rule seen refusing, and a whole page passing.
import assert from "node:assert/strict";
import { test } from "node:test";
import { markupProblems } from "./markup.ts";

const classes = new Set(["cui-btn", "cui-skip", "cui-link"]);

test("a page of the kit's classes, one main and its references whole passes", () => {
  const page = `<a href="#main" class="cui-btn cui-skip">Skip</a><!-- <a class="cui-nope"> --><label for="q">Q <input id="q" aria-invalid="true"></label><main id="main"><p><a class="cui-link" href="/">Home</a></p></main>`;
  assert.deepEqual(markupProblems(page, classes), []);
});

test("each rule refuses its planted break, naming the element", () => {
  for (const [page, want] of [
    [
      `<a class="cui-bnt" href="/">x</a>`,
      `<a class="cui-bnt" href="/">: cui-bnt is no class of dist/site.css or zola/static/ciderui-zola.css`,
    ],
    [`<p class="a" class="b">x</p>`, `<p class="a" class="b">: class is written twice`],
    [`<p id="">x</p>`, `<p id="">: id="" is no id: one token, not empty`],
    [`<p id="a b">x</p>`, `<p id="a b">: id="a b" is no id: one token, not empty`],
    [`<p id="a"></p><p id="a"></p>`, `id="a" is written 2 times`],
    [`<a href="#main">x</a>`, `<a href="#main">: names the id main, which the page lacks`],
    [`<label for="q">x</label>`, `<label for="q">: names the id q, which the page lacks`],
    [
      `<button aria-pressed="yes">x</button>`,
      `<button aria-pressed="yes">: aria-pressed="yes" is none of false, mixed, true`,
    ],
    [`<main></main><main></main>`, `2 <main> elements: a page has one`],
    [`<a href="/"><button>x</button></a>`, `<button>: a <button> inside a <a>`],
    [`<label><label>x</label></label>`, `<label>: a <label> inside a <label>`],
  ] as const) {
    assert.deepEqual(markupProblems(page, classes), [want], page);
  }
});

test("a > inside an attribute's value ends no tag", () => {
  assert.deepEqual(markupProblems(`<a title="a>b" class="cui-nope" href="/">x</a>`, classes), [
    `<a title="a>b" class="cui-nope" href="/">: cui-nope is no class of dist/site.css or zola/static/ciderui-zola.css`,
  ]);
});
