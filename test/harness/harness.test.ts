import assert from "node:assert/strict";
import { test } from "node:test";
import { verdict } from "./matcher.ts";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { image } from "../../scripts/pw.ts";
import { same } from "./normalize.ts";
import { html, root } from "./page.ts";
import { plan } from "./plan.ts";
import { switchOn } from "./switch.ts";
import type { ApplePage } from "./record.ts";
import { kit, record } from "./want.ts";

const page = {
  file: "fixture.ts",
  name: "test",
  url: "https://www.apple.com/",
  browser: "chromium 151 on linux",
  date: "2026-10-19T09:05:25.153Z",
  probes: {
    button: {
      1200: {
        styles: { color: "rgb(0, 0, 0)", "line-height": "18.0008px" },
        states: { hover: { color: "rgb(1, 1, 1)" } },
        box: { width: 28, height: 36, top: 4, left: 10 },
      },
      900: { styles: { color: "rgb(2, 2, 2)" }, states: {} },
    },
  },
} as const satisfies ApplePage;

test("a color function's parts are compared to three decimals", () => {
  assert.ok(same("color", "oklch(0.542 0.162 251.899994)", "oklch(0.542 0.162 251.9)"));
  assert.ok(!same("color", "oklch(0.542 0.162 251.8)", "oklch(0.542 0.162 251.9)"));
});

test("a font family is compared unquoted", () => {
  assert.ok(same("font-family", "Inter, Helvetica Neue", 'Inter, "Helvetica Neue"'));
  assert.ok(!same("content", "none", '"none"'));
});

test("a length is its want within a thirty-second of a pixel, and nothing else is near", () => {
  assert.ok(same("line-height", "18px", "18.0008px"));
  assert.ok(same("margin-top", "-0.01px", "0.01px"));
  assert.ok(!same("line-height", "18.0625px", "18px"));
  assert.ok(!same("opacity", "0.42", "0.4201"));
  assert.ok(!same("padding", "8px 16px", "8px 16.01px"));
});

test("a record's want names its file, probe, state, width, browser and day", () => {
  const want = record(page, "button", ["color"], { state: "hover" }).at(1200).get("color");
  assert.deepEqual(want, {
    value: "rgb(1, 1, 1)",
    source: "fixture.ts test:button:hover color at 1200px (chromium 151 on linux, 2026-10-19)",
  });
});

test("a record's box is its probe's at rest", () => {
  const wants = record(page, "button", ["box-height", "box-right"]).at(1200);
  assert.equal(wants.get("box-height")?.value, "36px");
  assert.equal(wants.get("box-right")?.value, "38px");
  assert.throws(
    () => record(page, "button", ["box-height"], { state: "hover" }).at(1200),
    /no box-height in test:button:hover/,
  );
});

test("a record reads another width or property where the case says", () => {
  const wants = record(page, "button", ["background-color"], { at: { 390: 900 }, as: { "background-color": "color" } });
  assert.equal(wants.at(390).get("background-color")?.value, "rgb(2, 2, 2)");
});

test("a record fails, naming its file, on a width, state or property it does not hold", () => {
  assert.throws(() => record(page, "button", ["color"]).at(390), /fixture\.ts has no button at 390px/);
  assert.throws(
    () => record(page, "button", ["color"], { state: "active" }).at(1200),
    /no test:button:active at 1200px/,
  );
  assert.throws(() => record(page, "button", ["colr"]).at(1200), /no colr in test:button at 1200px/);
});

test("a record reads no width: apple.com's text is SF, the image's Inter", () => {
  assert.throws(() => record(page, "button", ["box-width"]), /reads no width/);
});

test("a kit value needs its reason, and a value at each width the case reads", () => {
  assert.throws(() => kit(" ", { color: "red" }), /needs its reason/);
  const wants = kit("why", { "box-width": { 1200: "1200px" }, display: "flex" });
  assert.equal(wants.at(1200).get("display")?.source, "kit: why");
  assert.throws(() => wants.at(390), /box-width has no value at 390px/);
});

test("a verdict prints the properties not their want, each with its source, and the stylesheet to mend", () => {
  const wants = record(page, "button", ["color", "line-height"]).at(1200);
  const look = {
    label: "btn default at 1200px: .cui-btn",
    target: ".cui-btn",
    pseudo: null,
    wants,
    css: "components/site/btn/btn.css",
  };
  assert.equal(verdict(look, { color: "rgb(0, 0, 0)", "line-height": "18px" }).pass, true);
  const failed = verdict(look, { color: "rgb(9, 9, 9)", "line-height": "18px" });
  assert.equal(failed.pass, false);
  assert.equal(
    failed.message,
    [
      "btn default at 1200px: .cui-btn: 1 of 2 properties are not their want",
      "  property  read          wanted        source",
      "  color     rgb(9, 9, 9)  rgb(0, 0, 0)  fixture.ts test:button color at 1200px (chromium 151 on linux, 2026-10-19)",
      "Mend components/site/btn/btn.css; where the look moved on purpose, its want (the record, or the kit value and its reason) moves with it.",
    ].join("\n"),
  );
});

const btn = join(root, "components", "site", "btn");

test("a table resolves every want when it loads, naming the part, the case and the target of one it lacks", () => {
  const planned = plan(btn, [
    { name: "default", example: "default", checks: [{ target: ".cui-btn", want: kit("why", { color: "red" }) }] },
  ]);
  assert.equal(planned.css, "components/site/btn/btn.css");
  assert.deepEqual([...(planned.cases[0]?.steps.keys() ?? [])], [1200, 900, 390]);
  assert.throws(
    () =>
      plan(btn, [
        {
          name: "default",
          example: "default",
          checks: [{ target: ".cui-btn", want: record(page, "button", ["color"]) }],
        },
      ]),
    /btn default: \.cui-btn: fixture\.ts has no button at 390px/,
  );
});

test("a table refuses two cases of one name, an example not committed, and a directory no part's", () => {
  const check = { target: ".cui-btn", want: kit("why", { color: "red" }) };
  assert.throws(
    () =>
      plan(btn, [
        { name: "a", example: "default", checks: [check] },
        { name: "a", example: "sizes", checks: [check] },
      ]),
    /two cases are named "a"/,
  );
  assert.throws(
    () => plan(btn, [{ name: "a", example: "gone", checks: [check] }]),
    /no example components\/site\/btn\/examples\/gone\.html/,
  );
  assert.throws(() => plan(join(root, "test"), []), /no part's directory/);
});

test("a switch is on at 1, off when empty, and refuses any other value", () => {
  assert.equal(switchOn("CIDERUI_FIREFOX", undefined, "at integration"), false);
  assert.equal(switchOn("CIDERUI_FIREFOX", "", "at integration"), false);
  assert.equal(switchOn("CIDERUI_FIREFOX", "1", "at integration"), true);
  assert.throws(() => switchOn("CIDERUI_FIREFOX", "true", "at integration"), /CIDERUI_FIREFOX=true is refused/);
});

test("the image is Playwright's at the version the lockfile installs, whose browsers it holds", () => {
  const installed: unknown = JSON.parse(
    readFileSync(join(root, "node_modules", "@playwright", "test", "package.json"), "utf8"),
  );
  assert.ok(typeof installed === "object" && installed !== null && "version" in installed);
  assert.match(
    image,
    new RegExp(
      `^mcr\\.microsoft\\.com/playwright:v${String(installed.version).replaceAll(".", "\\.")}-noble@sha256:[0-9a-f]{64}$`,
    ),
  );
});

test("a part has one proof: its look table, or, not yet ported, its Go test", () => {
  for (const set of ["site", "console"]) {
    const dirs = readdirSync(join(root, "components", set), { withFileTypes: true }).filter((entry) =>
      entry.isDirectory(),
    );
    for (const { name: part } of dirs) {
      const dir = join(root, "components", set, part);
      const proofs = [`${part}.look.ts`, `${part}_test.go`].filter((file) => existsSync(join(dir, file)));
      assert.equal(
        proofs.length,
        1,
        `components/${set}/${part} has ${proofs.length === 0 ? "no proof" : proofs.join(" and ")}`,
      );
    }
  }
});

test("an example is written in the page's language, a dark one inside a cui-dark section", () => {
  const document = html("site", { example: "<p>x</p>", dark: true, lang: "zh-Hant" });
  assert.match(document, /^<!doctype html><html lang="zh-Hant">/);
  assert.match(document, /<body><section class="cui-dark"><p>x<\/p><\/section><\/body><\/html>$/);
  assert.match(
    html("site", { example: "<p>x</p>", dark: false, lang: "en" }),
    /<html lang="en">.*<body><p>x<\/p><\/body>/s,
  );
});

test("a value named at a width the case does not read is refused", () => {
  const check = { target: ".cui-btn", want: kit("why", { "box-width": { 1600: "1600px", 1200: "1200px" } }) };
  assert.throws(
    () => plan(btn, [{ name: "a", example: "default", widths: [1200], checks: [check] }]),
    /btn a: \.cui-btn names a value at 1600px, a width the case does not read \(1200\)/,
  );
});
