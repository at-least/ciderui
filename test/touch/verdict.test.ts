import assert from "node:assert/strict";
import { test } from "node:test";
import { fails, verdictOf } from "./verdict.ts";
import type { Verdict } from "./verdict.ts";

test("a control fails under the default target on either side, unless it is a link in a sentence", () => {
  const rows: [string, [number, number], boolean, Verdict][] = [
    ["the default", [44, 44], false, "ok"],
    ["read half a pixel short each way", [43, 43], false, "ok"],
    ["wider than the default", [80, 44], false, "ok"],
    ["its height just under the default", [80, 42.5], false, "MIN"],
    ["its width just under the default", [42.5, 80], false, "MIN"],
    ["the minimum", [28, 28], false, "MIN"],
    ["just under the minimum", [44, 27.5], false, "SHORT"],
    ["no target", [0, 0], false, "SHORT"],
    ["a link in a sentence, a line high", [60, 20], true, "text"],
  ];
  for (const [name, target, inText, want] of rows) {
    assert.equal(verdictOf(target, inText), want, name);
    assert.equal(fails(verdictOf(target, inText)), want === "MIN" || want === "SHORT", name);
  }
});
