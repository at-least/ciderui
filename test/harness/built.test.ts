import assert from "node:assert/strict";
import { test } from "node:test";
import { builds, readSources, stale } from "./built.ts";
import type { Manifest } from "./built.ts";

const mend = "run npm run dist";

test("a sheet's sources are what Tailwind reads for it: its imports and theirs, and its @source directories' files", () => {
  const byOutput = new Map(builds().map((build) => [build.output, Object.keys(readSources(build))]));
  const site = byOutput.get("dist/site.css") ?? [];
  for (const file of ["entry", "index.css", "tokens.css", "base.css", "components/site/btn/btn.css"]) {
    assert.ok(site.includes(file), `dist/site.css reads ${file}`);
  }
  assert.ok(site.includes("components/site/btn/examples/default.html"));
  assert.ok(!site.some((file) => file.startsWith("components/console/")));
  assert.deepEqual(byOutput.get("zola/static/ciderui-zola.css"), [
    "type.css",
    "zola/css/ciderui-zola.css",
    "zola/css/list.css",
  ]);
  assert.ok(byOutput.get("node_modules/.cache/ciderui-sweeps/own.css")?.includes("utilities.css"));
});

test("a built sheet is stale where its sheet or a source moved, a source came or went, or the manifest lacks it", () => {
  const recorded: Manifest = { "dist/site.css": { sheet: "s", sources: { entry: "e", "a.css": "1", "b.css": "2" } } };
  const now = (sheet: string, files: Record<string, string>): Manifest => ({
    "dist/site.css": { sheet, sources: files },
  });
  assert.deepEqual(stale(recorded, now("s", { entry: "e", "a.css": "1", "b.css": "2" })), []);
  assert.deepEqual(stale(recorded, now("t", { entry: "e", "a.css": "1", "b.css": "2" })), [
    `dist/site.css is not the sheet npm run dist built: ${mend}`,
  ]);
  assert.deepEqual(stale(recorded, now("s", { entry: "e", "a.css": "9", "b.css": "2" })), [
    `dist/site.css was built from another a.css: ${mend}`,
  ]);
  assert.deepEqual(stale(recorded, now("s", { entry: "f", "a.css": "1", "b.css": "2" })), [
    `dist/site.css was built from another entry: ${mend}`,
  ]);
  assert.deepEqual(stale(recorded, now("s", { entry: "e", "a.css": "1", "b.css": "2", "c.css": "3" })), [
    `dist/site.css was built before c.css was among its sources: ${mend}`,
  ]);
  assert.deepEqual(stale(recorded, now("s", { entry: "e", "a.css": "1" })), [
    `dist/site.css was built from b.css, which it no longer reads: ${mend}`,
  ]);
  assert.deepEqual(stale({}, now("s", {})), [`dist/site.css is not in node_modules/.cache/ciderui-dist.json: ${mend}`]);
});
