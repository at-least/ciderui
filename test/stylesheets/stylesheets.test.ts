// What the kit's stylesheets hold as text, read off the sources and the sets' built sheets: rules no browser is needed
// to hold.
import assert from "node:assert/strict";
import { globSync, readFileSync } from "node:fs";
import { basename, join } from "node:path";
import { test } from "node:test";
import { steps } from "../../scripts/gate.ts";
import { root, sets } from "../harness/parts.ts";

function read(path: string): string {
  return readFileSync(join(root, path), "utf8");
}

function partStylesheets(): string[] {
  const paths = globSync("components/*/*/*.css", { cwd: root });
  assert.ok(paths.length > 0, "the repository holds no part's stylesheet");
  return paths;
}

// the preludes of the rules naming :hover outside every (hover: hover), in a sheet minified or not: a touch screen never
// matches what the query gates (rule 5)
export function hoverOutsideItsQuery(css: string): string[] {
  const enclosing: string[] = [];
  const found: string[] = [];
  let start = 0;
  for (let at = 0; at < css.length; at += 1) {
    const char = css[at];
    if (char === "{") {
      const prelude = css.slice(start, at).trim();
      enclosing.push(prelude);
      const gated = enclosing.some((one) => one.replaceAll(" ", "").includes("(hover:hover)"));
      if (!prelude.startsWith("@") && prelude.includes(":hover") && !gated) {
        found.push(prelude);
      }
      start = at + 1;
    } else if (char === "}") {
      enclosing.pop();
      start = at + 1;
    } else if (char === ";") {
      start = at + 1;
    }
  }
  return found;
}

test("a :hover outside (hover: hover) is found, minified or nested, and one inside it is not", () => {
  assert.deepEqual(hoverOutsideItsQuery("a:hover{color:red}"), ["a:hover"]);
  assert.deepEqual(hoverOutsideItsQuery("@media (hover:hover){a:hover{color:red}}"), []);
  assert.deepEqual(hoverOutsideItsQuery(".x {\n  @media (hover: hover) {\n    &:hover { color: red; }\n  }\n}"), []);
  assert.deepEqual(hoverOutsideItsQuery("@media (hover:hover){a{color:red}}b:hover{color:red}"), ["b:hover"]);
});

test("every :hover a set ships sits inside (hover: hover) (rule 5)", () => {
  for (const set of sets) {
    assert.deepEqual(hoverOutsideItsQuery(read(`dist/${set}.css`)), [], `dist/${set}.css`);
  }
});

test("no part's stylesheet opens with a comment", () => {
  for (const path of partStylesheets()) {
    assert.ok(!read(path).trimStart().startsWith("/*"), `${path} opens with a comment`);
  }
});

test("the type steps at the md breakpoint", () => {
  const md = /--breakpoint-md: (\d+px);/.exec(read("theme.css"))?.[1];
  assert.ok(md !== undefined, "theme.css declares no --breakpoint-md");
  const steps = [...read("type.css").matchAll(/width >= (\d+px)/g)].map((match) => match[1]);
  assert.ok(steps.length > 0, "type.css has no step");
  for (const step of steps) {
    assert.equal(step, md, `type.css steps at ${String(step)}, md at ${md}`);
  }
});

test("no part resets its own block's margin, which a container's spacing sets", () => {
  for (const path of partStylesheets()) {
    const text = read(path);
    const part = basename(path, ".css");
    const at = text.indexOf(`\n  .cui-${part} {\n`);
    if (at < 0) {
      continue;
    }
    const block = text.slice(at + 1).split("\n  }\n")[0] ?? "";
    assert.ok(!block.split("\n").includes("    margin: 0;"), `${path}: .cui-${part} sets margin: 0`);
  }
});

test("btn's child fallback adds no specificity (rule 4)", () => {
  assert.ok(
    read("components/site/btn/btn.css").includes(":where(.cui-btn) > :where(*)"),
    "components/site/btn/btn.css: .cui-btn's child fallback must sit behind :where(.cui-btn) > :where(*) (rule 4)",
  );
});

test("the gate builds dist/ before the unit tests read it", () => {
  const names = steps.map((step) => step.name);
  assert.ok(
    names.indexOf("dist") < names.indexOf("unit"),
    `scripts/gate.ts runs ${names.join(", ")}: these tests read dist/, so dist comes first or they read the last build`,
  );
});
