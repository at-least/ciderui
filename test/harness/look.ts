import { readFileSync } from "node:fs";
import { test } from "@playwright/test";
import type { Page } from "@playwright/test";
import { expect } from "./matcher.ts";
import { open, settle } from "./page.ts";
import { plan } from "./plan.ts";
import type { Case, State } from "./plan.ts";

// a look table imports from here alone
export { kit, record } from "./want.ts";
export type { Wanted, Width } from "./want.ts";
export type { Case, Check, State } from "./plan.ts";

const height = 800;

async function put(page: Page, target: string, state: State | undefined): Promise<void> {
  if (state === undefined) {
    return;
  }
  await page.locator(target).hover();
  if (state === "press") {
    await page.mouse.down();
  }
  await settle(page);
}

// a press is released where it was held, its click cancelled (page.ts) and its focus dropped, so it changes nothing a
// later check reads; moving off with the button held would drag a link, after which WebKit keeps the link's :active.
// The pointer then rests where it hovers nothing but the page.
async function release(page: Page, state: State | undefined): Promise<void> {
  if (state === undefined) {
    return;
  }
  if (state === "press") {
    await page.evaluate(() => {
      window.cuiCancelClicks = true;
    });
    await page.mouse.up();
    await page.evaluate(() => {
      window.cuiCancelClicks = false;
      if (document.activeElement instanceof HTMLElement) {
        document.activeElement.blur();
      }
    });
  }
  await page.mouse.move(0, height - 1);
  await settle(page);
  const hovered = await page.evaluate(() =>
    [...document.querySelectorAll(":hover")]
      .filter((el) => el !== document.documentElement && el !== document.body)
      .map((el) => [el.tagName.toLowerCase(), ...el.classList].join(".")),
  );
  if (hovered.length > 0) {
    throw new Error(
      `the pointer at rest (0, ${String(height - 1)}) hovers ${hovered.join(" > ")}: a later check would read it hovered`,
    );
  }
}

// look declares a part's cases, a test each: dir is the part's directory (import.meta.dirname), its examples the
// committed ones, its stylesheet dist/<set>.css as it ships
export function look(dir: string, cases: readonly Case[]): void {
  const { set, part, css, cases: planned } = plan(dir, cases);
  for (const testCase of planned) {
    test(`${part} ${testCase.name}`, async ({ browser }) => {
      const body = { example: readFileSync(testCase.example, "utf8").trim(), dark: testCase.dark, lang: testCase.lang };
      const page = await open(browser, set, body, { width: testCase.first, height, touch: testCase.touch });
      for (const [width, checks] of testCase.steps) {
        if (width !== testCase.first) {
          await page.setViewportSize({ width, height });
          await settle(page);
        }
        for (const { check, wants } of checks) {
          await put(page, check.target, check.state);
          const state = check.state === undefined ? "" : ` ${check.state}ed`;
          await expect.soft(page).toMatchLook({
            label: `${part} ${testCase.name} at ${String(width)}px: ${check.target}${check.pseudo ?? ""}${state}`,
            target: check.target,
            pseudo: check.pseudo ?? null,
            wants,
            css,
          });
          await release(page, check.state);
        }
      }
      await page.context().close();
    });
  }
}
