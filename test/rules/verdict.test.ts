import assert from "node:assert/strict";
import { test } from "node:test";
import type { OutlineRead, Painted, Ring, TabStop } from "./verdict.ts";
import { contrast, focusVerdict, idleExceptions, noRing, outlineVerdict, ringInside } from "./verdict.ts";

test("contrast is the lighter color's luminance over the darker's", () => {
  const white = [255, 255, 255] as const;
  const black = [0, 0, 0] as const;
  const gray = [118, 118, 118] as const;
  for (const [a, b, want] of [
    [white, black, 21],
    [black, white, 21],
    [gray, gray, 1],
    [gray, white, 4.54],
    [[255, 0, 0], white, 4],
    [[0, 0, 255], white, 8.59],
  ] as const) {
    assert.ok(
      Math.abs(contrast(a, b) - want) <= 0.005,
      `contrast(${String(a)}, ${String(b)}) = ${String(contrast(a, b))}`,
    );
  }
});

const ring: Ring = {
  "outline-style": "solid",
  "outline-color": "rgb(0, 113, 227)",
  "outline-width": "2px",
  "outline-offset": "1px",
};

const stop = (own: string[], inside: string, focused: Partial<Ring>): TabStop => ({
  own,
  inside,
  focused: { ...ring, ...focused },
});

test("a stop's focus is off where it is not the ring, and a part let off uses its exception only where it draws another", () => {
  const [field = ""] = noRing;
  const [sidebar = ""] = ringInside;
  for (const [name, read, off, used] of [
    ["the ring", stop(["cui-btn"], "", {}), [], []],
    ["no ring", stop(["cui-btn"], "", { "outline-style": "none" }), ["outline-style none"], []],
    ["drawn inside, its own width in", stop([], sidebar, { "outline-offset": "-2px" }), [], [sidebar]],
    ["drawn inside where it should not be", stop([], "", { "outline-offset": "-2px" }), ["outline-offset -2px"], []],
    ["a part let off drawing another", stop([field], "", { "outline-style": "none" }), [], [field]],
    ["a part let off drawing the ring", stop([field], "", {}), [], []],
  ] as const) {
    assert.deepEqual(focusVerdict(read, ring), { off, used }, name);
  }
});

test("an exception no stop used is idle", () => {
  const [field = ""] = noRing;
  const [sidebar = ""] = ringInside;
  assert.deepEqual(idleExceptions(new Set([field])), [...ringInside]);
  assert.deepEqual(idleExceptions(new Set([field, sidebar])), []);
});

test("a focused outline fails with no line, under 3:1 or in its own fill, unless its stop is let off", () => {
  const white = [255, 255, 255] as const;
  const black = [0, 0, 0] as const;
  const accent = [0, 113, 227] as const;
  const tint = [60, 50, 20] as const;
  const letOff = ["banner on card dark: a.cui-console-link"];
  const read = (
    example: string,
    stopName: string,
    style: string,
    lineWidth: string,
    painted: Painted,
  ): OutlineRead => ({
    example,
    width: 1200,
    stop: stopName,
    style,
    lineWidth,
    painted,
  });
  for (const [name, one, fails, letOffAs] of [
    [
      "a line that stands",
      read("a on page", "a.cui-console-link", "solid", "2px", { ground: white, outline: accent, fill: white }),
      0,
      "",
    ],
    [
      "no style",
      read("a on page", "a.cui-console-link", "none", "2px", { ground: white, outline: white, fill: white }),
      1,
      "",
    ],
    [
      "no width",
      read("a on page", "a.cui-console-link", "solid", "0px", { ground: white, outline: white, fill: white }),
      1,
      "",
    ],
    [
      "under 3:1",
      read("a on card dark", "a.cui-console-link", "solid", "2px", { ground: tint, outline: accent, fill: black }),
      1,
      "",
    ],
    [
      "under 3:1, let off",
      read("banner on card dark", "a.cui-console-link", "solid", "2px", { ground: tint, outline: accent, fill: black }),
      0,
      letOff[0],
    ],
    [
      "in its own fill",
      read("a on page", "a.cui-console-btn", "solid", "2px", { ground: white, outline: black, fill: black }),
      1,
      "",
    ],
  ] as const) {
    const verdict = outlineVerdict(one, letOff);
    assert.equal(verdict.failures.length, fails, `${name}: ${verdict.failures.join(" | ")}`);
    assert.equal(verdict.letOffAs, letOffAs, name);
  }
});
