import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { Browser, BrowserContext, Page } from "@playwright/test";
import { failedFaces, listenForCancelledClicks, matchesMedia, playwrightDriver } from "./driver.ts";
import type { Driver } from "./driver.ts";
import { settle } from "./input.ts";

export const root = join(import.meta.dirname, "..", "..");

export type Set = "site" | "console";

// Chromium on Linux hints each glyph to a whole pixel without it; apple.com's records and the Go tests' reads were
// taken with it (reference/tracking/)
export const chromiumArgs: readonly string[] = ["--font-render-hinting=none"];

// Playwright's fonts come from an origin the context answers while the page stays about:blank, so (0, 0) hovers
// nothing and a #fragment link stays on the page; Safari's from the run's own server (test/safari/)
const fontsOrigin = "http://ciderui.test/fonts/";

const sheets = new Map<string, string>();

// dist/<set>.css as it ships, its fonts' urls moved to fonts; a form left unmoved would load from the page's own
// address and fail with no error, the text drawn in a fallback face
function sheet(set: Set, fonts: string): string {
  const key = `${set} ${fonts}`;
  const cached = sheets.get(key);
  if (cached !== undefined) {
    return cached;
  }
  const css = readFileSync(join(root, "dist", `${set}.css`), "utf8").replaceAll("url(fonts/", `url(${fonts}`);
  if (/url\(["']?(\.\.\/)*fonts\//.test(css)) {
    throw new Error(`dist/${set}.css names its fonts in a form page.ts does not move to ${fonts}`);
  }
  sheets.set(key, css);
  return css;
}

// the window's height where a case names none
export const defaultHeight = 800;

export type Lang = "en" | "zh-Hant";

export interface Body {
  readonly example: string;
  readonly dark: boolean;
  readonly lang: Lang;
}

// the document of an example: a dark one inside a cui-dark section (a dark part of a light page, where a part is read
// in one), in the page's language, the window's width its layout's as a page's viewport sets it (a phone's Safari lays
// out 980px without it), its fonts from fonts
export function html(set: Set, body: Body, fonts: string = fontsOrigin): string {
  const shown = body.dark ? `<section class="cui-dark">${body.example}</section>` : body.example;
  return `<!doctype html><html lang="${body.lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><style>${sheet(set, fonts)}</style></head><body>${shown}</body></html>`;
}

export interface PageOptions {
  readonly width: number;
  readonly height: number;
  readonly touch: boolean;
  readonly forcedColors: boolean;
  readonly reducedMotion: boolean;
}

async function routeFonts(context: BrowserContext): Promise<void> {
  await context.route(`${fontsOrigin}*`, (route) =>
    route.fulfill({
      path: join(root, "fonts", route.request().url().slice(fontsOrigin.length)),
      contentType: "font/woff2",
      headers: { "access-control-allow-origin": "*" },
    }),
  );
}

// a page of body on the set's stylesheet, every face loaded and the emulated media what the options asked
export async function open(browser: Browser, set: Set, body: Body, options: PageOptions): Promise<Page> {
  const context = await browser.newContext({
    viewport: { width: options.width, height: options.height },
    hasTouch: options.touch,
    forcedColors: options.forcedColors ? "active" : "none",
    reducedMotion: options.reducedMotion ? "reduce" : "no-preference",
  });
  await routeFonts(context);
  const page = await context.newPage();
  await page.setContent(html(set, body));
  await ready(playwrightDriver(page), options);
  return page;
}

// a page loaded made ready for a case: clicks cancellable, every face loaded, the emulated media what the case asked,
// settled
export async function ready(driver: Driver, options: Pick<PageOptions, "touch" | "forcedColors">): Promise<void> {
  await driver.evaluate(listenForCancelledClicks, undefined);
  const failed = await driver.evaluate(failedFaces, undefined);
  if (failed.length > 0) {
    throw new Error(`font faces did not load: ${failed.join("; ")}`);
  }
  const hover = await driver.evaluate(matchesMedia, "(hover: hover)");
  if (hover === options.touch) {
    throw new Error(`(hover: hover) is ${String(hover)} on a page of touch ${String(options.touch)}`);
  }
  const forced = await driver.evaluate(matchesMedia, "(forced-colors: active)");
  if (forced !== options.forcedColors) {
    throw new Error(`(forced-colors: active) is ${String(forced)} on a page asked for ${String(options.forcedColors)}`);
  }
  await settle(driver);
}
