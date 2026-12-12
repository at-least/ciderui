import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { test } from "node:test";
import { existsSync, mkdtempSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createContext, runInContext } from "node:vm";
import { image } from "../../scripts/pw.ts";
import { same } from "./normalize.ts";
import config from "../../playwright.config.ts";
import { html } from "./document.ts";
import { checkLabel } from "./run.ts";
import { verdict } from "./judge.ts";
import { chromiumArgs } from "./page.ts";
import { parts, root, sets, themeParts } from "./parts.ts";
import { look } from "./plan.ts";
import { readValues } from "./read.ts";
import { alone, rerun, summary } from "./reporter.ts";
import type { Tally } from "./reporter.ts";
import { home } from "../../reference/apple.com/records/home.ts";
import { store } from "../../reference/apple.com/records/store.ts";
import { homePress, storePress } from "../../reference/press/records.ts";
import { switchOn } from "./environment.ts";
import { caseTitle, lookFiles, tableOf, tables } from "./tables.ts";
import type { ApplePage, AscPage, AscTokens } from "./record.ts";
import { asc, kit, record, tb } from "./want.ts";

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
  const planned = look(btn, [
    { name: "default", example: "default", checks: [{ target: ".cui-btn", want: kit("why", { color: "red" }) }] },
  ]);
  assert.equal(planned.css, "components/site/btn/btn.css");
  assert.deepEqual([...(planned.cases[0]?.steps.keys() ?? [])], [1200, 900, 390]);
  assert.throws(
    () =>
      look(btn, [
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
      look(btn, [
        { name: "a", example: "default", checks: [check] },
        { name: "a", example: "sizes", checks: [check] },
      ]),
    /two cases are named "a"/,
  );
  assert.throws(
    () => look(btn, [{ name: "a", example: "gone", checks: [check] }]),
    /no example components\/site\/btn\/examples\/gone\.html/,
  );
  assert.throws(() => look(join(root, "test"), []), /no part's directory/);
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

test("apple.com's probe of the pages only Chrome plays runs on that image, Chrome beside its Chromium", () => {
  const dockerfile = readFileSync(join(root, "reference", "chrome.Dockerfile"), "utf8");
  assert.deepEqual(
    dockerfile.split("\n").filter((line) => line.startsWith("FROM ")),
    [`FROM ${image}`],
  );
});

test("a part's proof is its look table, and no part keeps a golden record", () => {
  for (const part of parts()) {
    assert.ok(existsSync(join(root, part.dir, `${part.name}.look.ts`)), `${part.dir} has no ${part.name}.look.ts`);
    const stale = readdirSync(join(root, part.dir)).filter((file) => file.startsWith("golden"));
    assert.deepEqual(stale, [], `${part.dir} keeps ${stale.join(", ")}: decision 102 deleted them`);
  }
});

test("the repository holds no Go: the kit is Swift, its checks TypeScript and Swift (decision 106)", () => {
  const tracked = execFileSync("git", ["ls-files", "--cached", "--others", "--exclude-standard"], {
    cwd: root,
    encoding: "utf8",
  })
    .split("\n")
    .filter((file) => /\.go$|(^|\/)(go\.(mod|sum|work)|tools\.(mod|sum)|\.golangci\.ya?ml)$/.test(file));
  assert.deepEqual(tracked, [], "delete them (decision 106): the last Go kit is the tag go-last");
});

test("the parts are listed by name across both sets, a set's sheet importing them in that order (decision 22)", () => {
  const names = parts().map((part) => part.name);
  assert.deepEqual(names, names.toSorted());
  assert.ok(new Set(parts().map((part) => part.set)).size === sets.length, "a set lists no part");
});

test("an example is written in the page's language, a dark one inside a cui-dark section", () => {
  const document = html("p{}", { example: "<p>x</p>", dark: true, lang: "zh-Hant" });
  assert.match(document, /^<!doctype html><html lang="zh-Hant">.*<style>p\{\}<\/style>/);
  assert.match(document, /<body><section class="cui-dark"><p>x<\/p><\/section><\/body><\/html>$/);
  assert.match(
    html("p{}", { example: "<p>x</p>", dark: false, lang: "en" }),
    /<html lang="en">.*<body><p>x<\/p><\/body>/s,
  );
});

test("a check's verdict names the part, the case, the width, the target and the state put on it", () => {
  const want = kit("why", { color: "red" });
  assert.equal(checkLabel("btn", "default", 1200, { target: ".cui-btn", want }), "btn default at 1200px: .cui-btn");
  assert.equal(
    checkLabel("btn", "a", 390, { target: ".cui-btn", pseudo: "::before", state: "hover", want }),
    "btn a at 390px: .cui-btn::before hovered",
  );
  assert.equal(
    checkLabel("field", "b", 900, { target: "input", state: "focus", on: "label", want }),
    "field b at 900px: input focused on label",
  );
  assert.equal(
    checkLabel("btn", "c", 1200, { target: ".cui-btn", state: "press", want }),
    "btn c at 1200px: .cui-btn pressed",
  );
});

test("a value named at a width the case does not read is refused", () => {
  const check = { target: ".cui-btn", want: kit("why", { "box-width": { 1600: "1600px", 1200: "1200px" } }) };
  assert.throws(
    () => look(btn, [{ name: "a", example: "default", widths: [1200], checks: [check] }]),
    /btn a: \.cui-btn names a value at 1600px, a width the case does not read \(1200\)/,
  );
});

test("the run's line names its counts, a skip only where one was, and its three slowest files", () => {
  const files = new Map([
    ["a.look.ts", 1000],
    ["b.look.ts", 4000],
    ["c.look.ts", 2000],
    ["d.look.ts", 3000],
  ]);
  const tally: Tally = { passed: 3, failed: 1, skipped: 0, files, ms: 5400, status: "failed" };
  assert.equal(
    summary(tally),
    "\npw: 3 passed, 1 failed in 5.4s (failed); slowest: b.look.ts 4.0s, d.look.ts 3.0s, c.look.ts 2.0s",
  );
  assert.match(summary({ ...tally, skipped: 2 }), /^\npw: 3 passed, 1 failed, 2 skipped in/);
});

test("a failure's rerun names its file, its project and its title, escaped for -g and the shell", () => {
  assert.equal(
    rerun("test/look/look.spec.ts", "chromium", "btn touch press"),
    "npm run pw -- test/look/look.spec.ts --project=chromium -g ' btn touch press$'",
  );
  assert.equal(
    rerun("test/axe/axe.spec.ts", "webkit", "list (zh) at 390px: it's"),
    `npm run pw -- test/axe/axe.spec.ts --project=webkit -g ' list \\(zh\\) at 390px: it'\\''s$'`,
  );
});

interface Rect {
  readonly height: number;
  readonly width: number;
  readonly top: number;
  readonly left: number;
}

interface FakeElement {
  readonly styles: Readonly<Record<string, string>>;
  readonly parentElement: FakeElement | null;
  getBoundingClientRect(): Rect & { readonly right: number };
  getAttribute(name: string): string | null;
}

// an SVG shape or group: readValues knows one as an SVGGraphicsElement not an SVGSVGElement, which readFake names it
class FakeShape {
  readonly styles: Readonly<Record<string, string>> = {};
  readonly parentElement: FakeElement | FakeShape;
  readonly bbox: Rect & { readonly x: number; readonly y: number };
  readonly ctm: Readonly<Record<"a" | "b" | "c" | "d" | "e" | "f", number>>;
  readonly drawn: boolean;
  constructor(
    bbox: FakeShape["bbox"],
    ctm: FakeShape["ctm"],
    parentElement: FakeElement | FakeShape = fake({}),
    drawn = true,
  ) {
    this.bbox = bbox;
    this.ctm = ctm;
    this.parentElement = parentElement;
    this.drawn = drawn;
  }
  getBBox(): FakeShape["bbox"] {
    if (!this.drawn) {
      throw new Error("getBBox of a shape not drawn, as Firefox refuses it");
    }
    return this.bbox;
  }
  getScreenCTM(): FakeShape["ctm"] {
    return this.ctm;
  }
  getClientRects(): readonly unknown[] {
    return this.drawn ? [{}] : [];
  }
  // the box a stroke widens, which a drawn shape's read must not take
  getBoundingClientRect(): Rect & { readonly right: number } {
    return { top: -99, left: -99, width: 999, height: 999, right: 900 };
  }
}

// an <svg>, a CSS box: readValues reads its getBoundingClientRect
class FakeSvg {
  readonly svg = true;
}

// readValues run as page.evaluate sends it, its source alone, in a context of a fake page: target is what the selector
// finds, each element's computed style its styles; the engine knows user-select by its -webkit- name alone
function readFake(target: FakeElement | FakeShape, props: readonly string[], pseudo: string | null = null): unknown {
  const known = new Set(["-webkit-user-select", "color", "content"]);
  const page = createContext({
    document: { querySelector: () => target, activeElement: null },
    getComputedStyle: (el: FakeElement) => ({ getPropertyValue: (prop: string) => el.styles[prop] ?? "" }),
    CSS: { supports: (prop: string) => known.has(prop) },
    SVGGraphicsElement: FakeShape,
    SVGSVGElement: FakeSvg,
    args: { selector: "p", pseudo, props },
  });
  return runInContext(`(${readValues.toString()})(args)`, page);
}

function fake(
  styles: Readonly<Record<string, string>>,
  parentElement: FakeElement | null = null,
  attributes: Readonly<Record<string, string>> = {},
): FakeElement {
  return {
    styles,
    parentElement,
    getBoundingClientRect: () => ({ height: 0, width: 0, top: 0, left: 0, right: 0 }),
    getAttribute: (name) => attributes[name] ?? null,
  };
}

// a value made in the context is of its realm: compared as plain data
function plain(value: unknown): unknown {
  return JSON.parse(JSON.stringify(value));
}

test("a property the engine knows only by its -webkit- name is read under it, and one it knows by neither refused", () => {
  const el = fake({ "-webkit-user-select": "none", color: "rgb(0, 0, 0)" });
  assert.deepEqual(plain(readFake(el, ["user-select", "color"])), { "user-select": "none", color: "rgb(0, 0, 0)" });
  assert.throws(() => readFake(el, ["colr"]), /unknown property colr/);
});

test("a content of attr() is the attribute's value as CSS writes a string, and an attribute missing refused", () => {
  const read = (label: string): unknown =>
    plain(readFake(fake({ content: "attr(data-label)" }, null, { "data-label": label }), ["content"], "::before"));
  assert.deepEqual(read("Schedule"), { content: '"Schedule"' });
  assert.deepEqual(read('a "b" \\ c\nd'), { content: '"a \\"b\\" \\\\ c\\a d"' });
  assert.deepEqual(plain(readFake(fake({ content: "none" }), ["content"], "::before")), { content: "none" });
  assert.throws(
    () => readFake(fake({ content: "attr(data-label)" }), ["content"], "::before"),
    /p has no data-label for its content's attr\(data-label\)/,
  );
});

test("a user-select of auto is its nearest ancestor's not auto, as Chromium and WebKit compute it", () => {
  const read = (grandparent: string): unknown => {
    const auto = { "-webkit-user-select": "auto" };
    return plain(readFake(fake(auto, fake(auto, fake({ "-webkit-user-select": grandparent }))), ["user-select"]));
  };
  assert.deepEqual(read("none"), { "user-select": "none" });
  assert.deepEqual(read("text"), { "user-select": "text" });
  assert.deepEqual(read("auto"), { "user-select": "auto" });
});

test("an SVG shape's box is its geometry's through its transforms, not a box holding its stroke", () => {
  // a 1px gridline at y 70, 576 long, in an svg at (0, 0); its stroke's box would be 69.5px down and 1px tall
  const identity = { a: 1, b: 0, c: 0, d: 1, e: 0, f: 0 };
  const line = new FakeShape({ x: 0, y: 70, width: 576, height: 0, top: 70, left: 0 }, identity);
  assert.deepEqual(plain(readFake(line, ["box-y", "box-height", "box-width"])), {
    "box-y": "70px",
    "box-height": "0px",
    "box-width": "576px",
  });
  // a line 14 long turned 45 degrees and moved to (10, 20): its box 14 / sqrt(2) square, from (10, 20)
  const half = Math.SQRT1_2;
  const turned = new FakeShape(
    { x: 0, y: 0, width: 14, height: 0, top: 0, left: 0 },
    { a: half, b: half, c: -half, d: half, e: 10, f: 20 },
  );
  const side = `${String(10 + 14 * half - 10)}px`;
  assert.deepEqual(plain(readFake(turned, ["box-left", "box-top", "box-width", "box-height"])), {
    "box-left": "10px",
    "box-top": "20px",
    "box-width": side,
    "box-height": side,
  });
  // in a group whose geometry starts at y 60: placed in the group's geometry, not in a box holding its strokes
  const group = new FakeShape({ x: 0, y: 60, width: 576, height: 10, top: 60, left: 0 }, identity);
  const grouped = new FakeShape({ x: 0, y: 70, width: 576, height: 0, top: 70, left: 0 }, identity, group);
  assert.deepEqual(plain(readFake(grouped, ["box-y"])), { "box-y": "10px" });
  // a shape not drawn (under display: none) reads its box as any element's, as Firefox refuses its getBBox
  const hidden = new FakeShape({ x: 0, y: 70, width: 576, height: 0, top: 70, left: 0 }, identity, fake({}), false);
  assert.deepEqual(plain(readFake(hidden, ["box-height"])), { "box-height": "999px" });
});

// the live probe read the elements the 2026-10-19 records read: at rest and hovered, each value it shares with them
// is theirs
function sameRestAndHover(live: ApplePage, recorded: ApplePage): void {
  for (const [probe, byWidth] of Object.entries(live.probes)) {
    for (const [width, read] of Object.entries(byWidth)) {
      const old = recorded.probes[probe]?.[Number(width)];
      if (old === undefined || read === undefined) {
        continue;
      }
      for (const [state, styles] of [["rest", read.styles] as const, ["hover", read.states["hover"] ?? {}] as const]) {
        const theirs: Readonly<Record<string, string>> = state === "rest" ? old.styles : (old.states["hover"] ?? {});
        for (const [prop, value] of Object.entries(styles)) {
          assert.equal(value, theirs[prop] ?? value, `${live.name}:${probe} ${state} ${prop} at ${width}px`);
        }
      }
    }
  }
}

test("the press record's rest and hover are the 2026-10-19 records'", () => {
  sameRestAndHover(storePress, store);
  sameRestAndHover(homePress, home);
});

test("a list of lengths is its want length by length, within a thirty-second of a pixel", () => {
  assert.ok(same("grid-template-columns", "76.828125px 1115.171875px", "76.8281px 1115.17px"));
  assert.ok(!same("grid-template-columns", "77px 1115px", "76.8281px 1115.17px"));
  assert.ok(!same("grid-template-columns", "76.8281px", "76.8281px 1115.17px"));
  assert.ok(same("padding", "8px 16px", "8px 16.01px"));
  assert.ok(!same("padding", "8px 16px", "8px 16.1px"));
  assert.ok(!same("transform", "matrix(1, 0, 0, 1, -25.5, -22)", "matrix(1, 0, 0, 1, -25.875, -22)"));
});

const ascPage = {
  file: "asc.ts",
  name: "button",
  path: "/apps/<app>",
  browser: "Chrome/154.0.0.0",
  date: "2026-10-24T03:56:03.339Z",
  width: 1920,
  probes: { button: { styles: { color: "oklch(0 0 0 / 0.85)" }, box: { width: 60, height: 28 } } },
} as const satisfies AscPage;

const ascTokens = {
  file: "tokens.ts",
  browser: "Chrome/154.0.0.0",
  date: "2026-10-24T09:08:51.595Z",
  tokens: { "space-pageMarginSm": "1rem" },
} as const satisfies AscTokens;

test("an App Store Connect want names its page, probe and window, at every width alike, and reads no width", () => {
  const wants = asc(ascPage, "button", ["color", "box-height"]);
  assert.deepEqual(wants.at(390), wants.at(1200));
  assert.deepEqual(wants.at(390).get("box-height"), {
    value: "28px",
    source: "asc.ts button:button box-height at 1920px (Chrome/154.0.0.0, 2026-10-24)",
  });
  assert.throws(() => asc(ascPage, "button", ["box-width"]), /reads no width/);
});

test("an App Store Connect want read at a narrower window holds between the console's steps around it alone", () => {
  const narrow = { ...ascPage, width: 390 } as const satisfies AscPage;
  assert.equal(asc(narrow, "button", ["color"]).at(640).get("color")?.value, "oklch(0 0 0 / 0.85)");
  assert.throws(
    () => asc(narrow, "button", ["color"]).at(641),
    /read in a window 390px wide, a layout the console draws from 0px to 640px alone, not at 641px/,
  );
  const tablet = { ...ascPage, width: 1024 } as const satisfies AscPage;
  assert.equal(asc(tablet, "button", ["color"]).at(1024).get("color")?.value, "oklch(0 0 0 / 0.85)");
  assert.throws(() => asc(tablet, "button", ["color"]).at(1023), /draws at 1024px alone, not at 1023px/);
  assert.throws(() => asc(tablet, "button", ["color"]).at(1025), /not at 1025px/);
  const wide = { ...ascPage, width: 1025 } as const satisfies AscPage;
  assert.equal(asc(wide, "button", ["color"]).at(1600).get("color")?.value, "oklch(0 0 0 / 0.85)");
  assert.throws(() => asc(wide, "button", ["color"]).at(390), /draws from 1025px alone, not at 390px: move the check/);
});

test("a token's want is computed in the page on its property, a box's on height or width", () => {
  const wants = tb(ascTokens, {
    "box-top": "space-pageMarginSm",
    "padding-top": "space-pageMarginSm",
    "box-shadow": "space-pageMarginSm",
  }).at(1200);
  assert.deepEqual(wants.get("box-top"), {
    value: "1rem",
    source: "tokens.ts --tb-space-pageMarginSm: 1rem (Chrome/154.0.0.0, 2026-10-24)",
    computed: "width",
  });
  assert.equal(wants.get("padding-top")?.computed, "padding-top");
  assert.equal(wants.get("box-shadow")?.computed, "box-shadow");
});

test("a case's window height and reduced motion are its own, else 800px and the system's default", () => {
  const check = { target: ".cui-btn", want: kit("why", { color: "red" }) };
  const [plain, own] = look(btn, [
    { name: "plain", example: "default", checks: [check] },
    { name: "own", example: "default", height: 1400, reducedMotion: true, checks: [check] },
  ]).cases;
  assert.deepEqual([plain?.height, plain?.reducedMotion], [800, false]);
  assert.deepEqual([own?.height, own?.reducedMotion], [1400, true]);
});

test("a first frame needs an input to start it", () => {
  const check = { target: ".cui-btn", want: kit("why", { color: "red" }) };
  assert.throws(
    () => look(btn, [{ name: "a", example: "default", firstFrame: true, checks: [check] }]),
    /btn a: a first frame is what an input started, and the case gives none/,
  );
});

test("a check that names where its state goes needs a state", () => {
  assert.throws(
    () =>
      look(btn, [
        {
          name: "a",
          example: "default",
          checks: [{ target: ".cui-btn", on: "a", want: kit("why", { color: "red" }) }],
        },
      ]),
    /btn a: \.cui-btn names where its state goes \(on\) and no state/,
  );
});

test("Chromium runs with the records' font rendering, and the other engines as they come", () => {
  const projects = config.projects ?? [];
  const chromium = projects.find((project) => project.name === "chromium");
  assert.deepEqual(chromium?.use?.launchOptions?.args, chromiumArgs);
  assert.deepEqual(chromiumArgs, ["--font-render-hinting=none"]);
  assert.equal(projects.find((project) => project.name === "webkit")?.use?.launchOptions, undefined);
});

test("a text-align of start is its side on a left-to-right page", () => {
  assert.ok(same("text-align", "left", "start"));
  assert.ok(!same("text-align", "right", "start"));
  assert.ok(!same("text-align", "center", "start"));
});

test("a run reads the parts named, every part with none, and refuses a name of no part", () => {
  assert.deepEqual(lookFiles(["console-table"]), [
    join(root, "components", "console", "console-table", "console-table.look.ts"),
  ]);
  assert.equal(lookFiles("every part").length, parts().length + themeParts().length);
  assert.deepEqual(lookFiles(["list"]), [join(root, "test", "zola", "list", "list.look.ts")]);
  assert.throws(() => lookFiles(["console-tabel"]), /^Error: no part console-tabel: a part is a directory of/);
});

test("a table is its look file's export, the value look() plans, read with no browser", async () => {
  const [table] = await tables(["console-table"]);
  assert.equal(table?.part, "console-table");
  assert.equal(table.css, "components/console/console-table/console-table.css");
  assert.ok(table.cases.length > 10);
  const other = join(mkdtempSync(join(tmpdir(), "ciderui-table-")), "other.look.ts");
  writeFileSync(other, "export const table = { part: 'other', cases: [] };\n");
  await assert.rejects(
    tableOf(other),
    /other\.look\.ts exports no table: write export const table = look\(import\.meta\.dirname, \[\.\.\.\]\)$/,
  );
});

test("a case's rerun runs it alone, and a part's narrow run its cases alone, among every case of every table", async () => {
  const all = await tables("every part");
  // the line -g matches: the project, the spec's file, its describe (the part), the test's title
  const lines = all.flatMap((table) =>
    table.cases.map((testCase) => ({
      part: table.part,
      line: ` chromium test/look/look.spec.ts ${table.part} ${caseTitle(table, testCase)}`,
    })),
  );
  for (const table of all) {
    for (const testCase of table.cases) {
      const pattern = new RegExp(alone(caseTitle(table, testCase)));
      assert.equal(lines.filter(({ line }) => pattern.test(line)).length, 1, caseTitle(table, testCase));
    }
    const narrow = new RegExp(`look\\.spec\\.ts ${table.part} `);
    assert.deepEqual(
      lines.filter(({ line }) => narrow.test(line)).map(({ part }) => part),
      table.cases.map(() => table.part),
    );
  }
});
