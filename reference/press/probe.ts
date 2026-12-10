// node reference/press/probe.ts <out>: apple.com's buttons pressed by a real mouse, read live, run by hand (a re-measure
// changes the record and the looks that read it). It reads what a forced :active could not: a mouse press is a hover
// too, so whether the hover's rule or the press's draws the edge. Each probe is read at rest (the pointer off it),
// hovered (the pointer on it) and pressed (the button held down on it, the click cancelled), each state asserted to
// match :hover and :active as it should, on the targets reference/apple.com's store and home specs read (the store's
// buttons injected with its classes, the home page's dark tile's own). It writes <out>/records.ts, an ApplePage per
// page, copied over reference/press/records.ts (then npx prettier --write reference/press) after a look at the change.
// Run in the image scripts/pw.ts names, so the record names its Chromium:
//
//	docker run --rm --ipc=host -v "$PWD:/src/ciderui:ro" -v "$OUT:/out" -w /src/ciderui <image> node reference/press/probe.ts /out
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { chromium } from "@playwright/test";
import type { Page } from "@playwright/test";
import { playwrightDriver } from "../../test/harness/driver.ts";
import { settle } from "../../test/harness/input.ts";
import { chromiumArgs } from "../../test/harness/page.ts";

interface Target {
  readonly probe: string;
  readonly select: string;
}

interface Spec {
  readonly ident: string;
  readonly name: string;
  readonly url: string;
  // markup put into the page before the probes are read, as reference/apple.com's spec injects it
  readonly inject?: { readonly into: string; readonly html: string };
  readonly targets: readonly Target[];
}

const store = ["", "button-secondary", "button-secondary-neutral"].map((c) => ({
  probe: c === "" ? "button" : `button.${c.replace("button-", "")}`,
  select: `.cui-press-probe .button${c === "" ? ":not([class*=' button-'])" : `.${c}`}`,
  html: `<a href="#" class="button ${c}">Buy</a>`,
}));

const specs: readonly Spec[] = [
  {
    ident: "storePress",
    name: "store",
    url: "https://www.apple.com/store",
    inject: {
      into: ".rs-page-content, main, body",
      html: `<div class="cui-press-probe">${store.map((t) => t.html).join(" ")}</div>`,
    },
    targets: store.map(({ probe, select }) => ({ probe, select })),
  },
  {
    ident: "homePress",
    name: "home",
    url: "https://www.apple.com/",
    targets: [
      { probe: "tile.dark-button", select: ".tile-wrapper.theme-dark .button:not(.button-secondary)" },
      { probe: "tile.dark-button-secondary", select: ".tile-wrapper.theme-dark .button-secondary" },
    ],
  },
];

const widths = [1600, 1200, 900, 390] as const;
const height = 900;
const props = [
  "color",
  "background-color",
  "border-top-color",
  "border-bottom-color",
  "border-top-width",
  "border-bottom-width",
];

type Styles = Record<string, string>;

interface Read {
  readonly styles: Styles;
  readonly states: { readonly hover: Styles; readonly press: Styles };
}

async function styles(page: Page, select: string, hover: boolean, active: boolean): Promise<Styles> {
  const read = await page.evaluate(
    ({ select, props }) => {
      const el = document.querySelector(select);
      if (el === null) {
        throw new Error(`no element for ${select}`);
      }
      const cs = getComputedStyle(el);
      return {
        hover: el.matches(":hover"),
        active: el.matches(":active"),
        styles: Object.fromEntries(props.map((prop) => [prop, cs.getPropertyValue(prop)])),
      };
    },
    { select, props },
  );
  if (read.hover !== hover || read.active !== active) {
    throw new Error(
      `${select}: :hover ${String(read.hover)}, :active ${String(read.active)}, where the probe put on hover ${String(hover)}, active ${String(active)}`,
    );
  }
  return read.styles;
}

// the pointer on the target's middle, which must be the target's own: a banner over it would be read instead
async function center(page: Page, select: string): Promise<{ x: number; y: number }> {
  return page.evaluate((select) => {
    const el = document.querySelector(select);
    if (el === null) {
      throw new Error(`no element for ${select}`);
    }
    el.scrollIntoView({ block: "center" });
    const box = el.getBoundingClientRect();
    const [x, y] = [box.left + box.width / 2, box.top + box.height / 2];
    const found = document.elementFromPoint(x, y);
    if (found === null || !el.contains(found)) {
      throw new Error(`${select}: its middle is covered by ${found?.outerHTML.slice(0, 120) ?? "nothing"}`);
    }
    return { x, y };
  }, select);
}

async function readTarget(page: Page, select: string): Promise<Read> {
  const { x, y } = await center(page, select);
  // the rest is read with the pointer in the window's corner, off every button
  await page.mouse.move(1, height - 1);
  await settle(playwrightDriver(page));
  const rest = await styles(page, select, false, false);
  await page.mouse.move(x, y);
  await settle(playwrightDriver(page));
  const hover = await styles(page, select, true, false);
  await page.mouse.down();
  await settle(playwrightDriver(page));
  const press = await styles(page, select, true, true);
  await page.mouse.up();
  await page.mouse.move(1, height - 1);
  return { styles: rest, states: { hover, press } };
}

async function readSpec(spec: Spec): Promise<{ browser: string; probes: Record<string, Record<number, Read>> }> {
  const browser = await chromium.launch({ args: [...chromiumArgs] });
  try {
    const page = await browser.newPage({ viewport: { width: widths[0], height } });
    await page.goto(spec.url, { waitUntil: "load", timeout: 120_000 });
    await page.evaluate(() => {
      // a press releases into a click: cancelled, so no link is followed and no script answers it
      addEventListener(
        "click",
        (event) => {
          event.preventDefault();
          event.stopImmediatePropagation();
        },
        { capture: true },
      );
    });
    if (spec.inject !== undefined) {
      await page.evaluate(({ into, html }) => {
        const parent = document.querySelector(into);
        if (parent === null) {
          throw new Error(`no element for ${into}`);
        }
        parent.insertAdjacentHTML("beforeend", html);
      }, spec.inject);
    }
    const probes: Record<string, Record<number, Read>> = {};
    for (const width of widths) {
      await page.setViewportSize({ width, height });
      await settle(playwrightDriver(page));
      for (const { probe, select } of spec.targets) {
        (probes[probe] ??= {})[width] = await readTarget(page, select);
      }
    }
    return { browser: `chromium ${browser.version()} on linux`, probes };
  } finally {
    await browser.close();
  }
}

const out = process.argv[2];
if (out === undefined) {
  throw new Error("usage: node reference/press/probe.ts <out directory>");
}
const pages: string[] = [];
for (const spec of specs) {
  const { browser, probes } = await readSpec(spec);
  const page = {
    file: "reference/press/records.ts",
    name: spec.name,
    url: spec.url,
    browser,
    date: new Date().toISOString(),
    probes,
  };
  pages.push(`export const ${spec.ident} = ${JSON.stringify(page, null, 2)} as const satisfies ApplePage;`);
}
writeFileSync(
  join(out, "records.ts"),
  [
    "// Written by node reference/press/probe.ts: apple.com's buttons at rest, hovered and pressed by a real mouse.",
    'import type { ApplePage } from "../../test/harness/record.ts";',
    "",
    ...pages,
    "",
  ].join("\n"),
);
