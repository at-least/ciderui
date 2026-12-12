// Playwright's side of the harness: a browser's page opened on a document (document.ts) and driven as a Driver. One of
// the harness's two drivers, with test/safari/safari.ts, which alone import a browser package (eslint.config.js), but
// what Playwright loads itself (a spec, the reporter) and the sweeps' sweep.ts.
import { join } from "node:path";
import type { Browser, BrowserContext, Page } from "@playwright/test";
import { call, matchesMedia } from "./driver.ts";
import type { Driver, Json } from "./driver.ts";
import { fontsOrigin, html, readSheet } from "./document.ts";
import type { Body } from "./document.ts";
import { root } from "./parts.ts";
import type { Sheet } from "./plan.ts";
import { ready } from "./run.ts";

// Chromium on Linux hints each glyph to a whole pixel without it; apple.com's records were taken with it
// (reference/tracking/)
export const chromiumArgs: readonly string[] = ["--font-render-hinting=none"];

export function playwrightDriver(page: Page): Driver {
  return {
    evaluate: <A extends Json | undefined, R>(fn: (arg: A) => R | Promise<R>, arg: A) =>
      page.evaluate<R>(call(fn, arg)),
    stickyHover: false,
    hover: (selector) => page.locator(selector).first().hover(),
    click: (selector) => page.locator(selector).first().click(),
    down: () => page.mouse.down(),
    up: () => page.mouse.up(),
    move: (x, y) => page.mouse.move(x, y),
    key: (key) => page.keyboard.press(key),
    resize: (width, height) => page.setViewportSize({ width, height }),
  };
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

// a page of body on the set's stylesheet as the tree holds it, every face loaded and the emulated media what the
// options asked
export async function open(browser: Browser, set: Sheet, body: Body, options: PageOptions): Promise<Page> {
  return openDocument(browser, html(readSheet(set, fontsOrigin), body), options);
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
  const driver = playwrightDriver(page);
  await ready(driver, options);
  const dark = await driver.evaluate(matchesMedia, "(prefers-color-scheme: dark)");
  const moreContrast = await driver.evaluate(matchesMedia, "(prefers-contrast: more)");
  if (dark !== settings.systemDark || moreContrast !== settings.moreContrast) {
    throw new Error(
      `a page asked for ${JSON.stringify(settings)} matches dark ${String(dark)}, more contrast ${String(moreContrast)}`,
    );
  }
  return page;
}
