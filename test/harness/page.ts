import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { Browser, BrowserContext, Page } from "@playwright/test";
import { failedFaces, listenForCancelledClicks, matchesMedia, playwrightDriver } from "./driver.ts";
import type { Driver } from "./driver.ts";
import { settle } from "./input.ts";
import { root } from "./parts.ts";
import type { Set } from "./parts.ts";

// Chromium on Linux hints each glyph to a whole pixel without it; apple.com's records were taken with it
// (reference/tracking/)
export const chromiumArgs: readonly string[] = ["--font-render-hinting=none"];

// Playwright's fonts come from an origin the context answers while the page stays about:blank, so (0, 0) hovers
// nothing and a #fragment link stays on the page; Safari's from the run's own server (test/safari/)
const fontsOrigin = "http://ciderui.test/fonts/";

const sheets = new Map<string, string>();

// a stylesheet's fonts' urls moved to fonts; a form left unmoved would load from the page's own address and fail with
// no error, the text drawn in a fallback face
function served(css: string, named: string, fonts: string): string {
  const moved = css.replaceAll("url(fonts/", `url(${fonts}`);
  if (/url\(["']?(\.\.\/)*fonts\//.test(moved)) {
    throw new Error(`${named} names its fonts in a form page.ts does not move to ${fonts}`);
  }
  return moved;
}

// the sheets a look's page links: a set's, or the Zola theme's pages' two (decision 116)
export type Sheet = Set | "zola";

// each file a page of the sheet links, in order, as it ships
const sheetFiles = (name: Sheet): string[] =>
  name === "zola" ? ["dist/site.css", "zola/static/ciderui-zola.css"] : [`dist/${name}.css`];

// the sheet as it ships, its fonts served from fonts
function sheet(name: Sheet, fonts: string): string {
  const key = `${name} ${fonts}`;
  const cached = sheets.get(key);
  if (cached !== undefined) {
    return cached;
  }
  const css = sheetFiles(name)
    .map((file) => served(readFileSync(join(root, file), "utf8"), file, fonts))
    .join("\n");
  sheets.set(key, css);
  return css;
}

// a document of a sweep: markup on a stylesheet of its own (a set's as it ships, or one test/harness/sheets.ts built),
// in English, its fonts served as a case's are
export function sweepDocument(css: string, body: string): string {
  return `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><style>${served(css, "a sweep's sheet", fontsOrigin)}</style></head><body>${body}</body></html>`;
}

// dist/<set>.css as it ships, for a sweep's document
export function shipped(set: Set): string {
  return readFileSync(join(root, "dist", `${set}.css`), "utf8");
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
export function html(set: Sheet, body: Body, fonts: string = fontsOrigin): string {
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

async function routeFonts(context: BrowserContext, fonts: string): Promise<void> {
  await context.route(`${fontsOrigin}*`, (route) =>
    route.fulfill({
      path: join(fonts, route.request().url().slice(fontsOrigin.length)),
      contentType: "font/woff2",
      headers: { "access-control-allow-origin": "*" },
    }),
  );
}

// the system's settings a sweep reads a page under, beyond a case's: its appearance and Increase Contrast (Reduce
// Transparency is a browser's launch flag, test/settings/)
export interface Settings {
  readonly systemDark: boolean;
  readonly moreContrast: boolean;
}

const asSet: Settings = { systemDark: false, moreContrast: false };

// a page of body on the set's stylesheet, every face loaded and the emulated media what the options asked
export async function open(browser: Browser, set: Sheet, body: Body, options: PageOptions): Promise<Page> {
  return openDocument(browser, html(set, body), options);
}

// a page of a document (html() or sweepDocument()), every face loaded from fonts (this checkout's, or another commit's
// tree's, test/pictures/) and the emulated media what the options and the settings asked
export async function openDocument(
  browser: Browser,
  shown: string,
  options: PageOptions,
  settings: Settings = asSet,
  fonts: string = join(root, "fonts"),
): Promise<Page> {
  const context = await browser.newContext({
    viewport: { width: options.width, height: options.height },
    hasTouch: options.touch,
    forcedColors: options.forcedColors ? "active" : "none",
    reducedMotion: options.reducedMotion ? "reduce" : "no-preference",
    colorScheme: settings.systemDark ? "dark" : "light",
    contrast: settings.moreContrast ? "more" : "no-preference",
  });
  await routeFonts(context, fonts);
  const page = await context.newPage();
  await page.setContent(shown);
  await ready(playwrightDriver(page), options);
  const scheme = await page.evaluate(() => [
    matchMedia("(prefers-color-scheme: dark)").matches,
    matchMedia("(prefers-contrast: more)").matches,
  ]);
  if (scheme[0] !== settings.systemDark || scheme[1] !== settings.moreContrast) {
    throw new Error(
      `a page asked for ${JSON.stringify(settings)} matches dark ${String(scheme[0])}, more contrast ${String(scheme[1])}`,
    );
  }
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
