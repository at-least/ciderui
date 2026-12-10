import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { Browser, BrowserContext, Page } from "@playwright/test";

export const root = join(import.meta.dirname, "..", "..");

declare global {
  interface Window {
    // while true, a click is cancelled before the page sees it: look.ts's release of a press
    cuiCancelClicks: boolean;
  }
}

export type Set = "site" | "console";

// Chromium on Linux hints each glyph to a whole pixel without it; apple.com's records and the Go tests' reads were
// taken with it (reference/tracking/)
export const chromiumArgs: readonly string[] = ["--font-render-hinting=none"];

// the fonts come from an origin the context answers while the page stays about:blank, so (0, 0) hovers nothing and a
// #fragment link stays on the page
const fontsOrigin = "http://ciderui.test/fonts/";

const sheets = new Map<Set, string>();

// dist/<set>.css as it ships, its fonts' urls moved to fontsOrigin; a form left unmoved would load from about:blank and
// fail with no error, the text drawn in a fallback face
function sheet(set: Set): string {
  const cached = sheets.get(set);
  if (cached !== undefined) {
    return cached;
  }
  const css = readFileSync(join(root, "dist", `${set}.css`), "utf8").replaceAll("url(fonts/", `url(${fontsOrigin}`);
  if (/url\(["']?(\.\.\/)*fonts\//.test(css)) {
    throw new Error(`dist/${set}.css names its fonts in a form page.ts does not move to ${fontsOrigin}`);
  }
  sheets.set(set, css);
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
// in one), in the page's language
export function html(set: Set, body: Body): string {
  const shown = body.dark ? `<section class="cui-dark">${body.example}</section>` : body.example;
  return `<!doctype html><html lang="${body.lang}"><head><meta charset="utf-8"><style>${sheet(set)}</style></head><body>${shown}</body></html>`;
}

export interface PageOptions {
  readonly width: number;
  readonly height: number;
  readonly touch: boolean;
  readonly forcedColors: boolean;
  readonly reducedMotion: boolean;
}

// waits two frames, then for every finite animation and transition running, then two frames more
export async function settle(page: Page): Promise<void> {
  await page.evaluate(async () => {
    const frames = (): Promise<void> =>
      new Promise((resolve) => {
        requestAnimationFrame(() => {
          requestAnimationFrame(() => {
            resolve();
          });
        });
      });
    await frames();
    const running = document
      .getAnimations()
      .filter((a) => a.playState === "running" && a.effect?.getComputedTiming().endTime !== Infinity);
    await Promise.all(
      running.map((a) =>
        a.finished.catch((error: unknown) => {
          if (!(error instanceof DOMException && error.name === "AbortError")) {
            throw error;
          }
        }),
      ),
    );
    await frames();
  });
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
  await page.evaluate(() => {
    window.cuiCancelClicks = false;
    addEventListener(
      "click",
      (event) => {
        if (window.cuiCancelClicks) {
          event.preventDefault();
          event.stopImmediatePropagation();
        }
      },
      { capture: true },
    );
  });
  const failed = await page.evaluate(() =>
    document.fonts.ready.then((faces) =>
      [...faces]
        .filter((face) => face.status === "error")
        .map((face) => [face.family, face.style, face.weight, face.unicodeRange].join(" ")),
    ),
  );
  if (failed.length > 0) {
    throw new Error(`font faces did not load: ${failed.join("; ")}`);
  }
  const hover = await page.evaluate(() => matchMedia("(hover: hover)").matches);
  if (hover === options.touch) {
    throw new Error(`(hover: hover) is ${String(hover)} on a page of touch ${String(options.touch)}`);
  }
  const forced = await page.evaluate(() => matchMedia("(forced-colors: active)").matches);
  if (forced !== options.forcedColors) {
    throw new Error(`(forced-colors: active) is ${String(forced)} on a page asked for ${String(options.forcedColors)}`);
  }
  await settle(page);
  return page;
}
