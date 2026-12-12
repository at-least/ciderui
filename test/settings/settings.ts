// What the settings sweeps share: every example, a page of a set's sheet as it ships under the settings asked, an
// example swapped in, and a color as the page computes it.
import type { Browser, Page } from "@playwright/test";
import { settle } from "../harness/input.ts";
import type { PageOptions, Settings } from "../harness/page.ts";
import { openDocument, playwrightDriver } from "../harness/page.ts";
import { everyExample, framed } from "../harness/parts.ts";
import type { Example, Set } from "../harness/parts.ts";
import { defaultHeight } from "../harness/plan.ts";
import { shipped, sweepDocument } from "../harness/document.ts";

export const chromiumAlone = "a setting's emulation is Chromium's: one engine reads every example once";

export const desktop: PageOptions = {
  width: 1200,
  height: defaultHeight,
  touch: false,
  forcedColors: false,
  reducedMotion: false,
};

export const examples = everyExample();

export async function setPage(browser: Browser, set: Set, settings?: Settings): Promise<Page> {
  return openDocument(browser, sweepDocument(shipped(set), ""), desktop, settings);
}

// an example swapped in for the page's body, as its set's page holds it, settled
export async function show(page: Page, example: Example): Promise<void> {
  await page.evaluate((markup) => {
    document.body.innerHTML = markup;
  }, framed(example));
  await settle(playwrightDriver(page));
}

// a color as the page computes it
export async function colorOf(page: Page, value: string): Promise<string> {
  return page.evaluate((v) => {
    const probe = document.createElement("i");
    probe.style.color = v;
    document.body.append(probe);
    const color = getComputedStyle(probe).color;
    probe.remove();
    return color;
  }, value);
}
