// The real input a look puts a state on with: the pointer, its button, the keyboard's Tab.
import type { Page } from "@playwright/test";
import { settle } from "./page.ts";
import type { Input, State } from "./plan.ts";

export const height = 800;

// Tab presses from the page's start before a focus is refused: more than any example's controls
const tabLimit = 60;

// the keyboard's focus: Tab pressed from the page's start (a mark focused there, in no tab order, then gone) until the
// target has it, so a check reads what the keyboard reaches and :focus-visible as the keyboard draws it; the presses it
// took
export async function focus(page: Page, target: string): Promise<number> {
  await page.evaluate(() => {
    const mark = document.createElement("span");
    mark.id = "cui-tab-start";
    mark.tabIndex = -1;
    document.body.prepend(mark);
    mark.focus();
  });
  for (let presses = 1; presses <= tabLimit; presses++) {
    await page.keyboard.press("Tab");
    await page.evaluate(() => document.getElementById("cui-tab-start")?.remove());
    if (await page.evaluate((selector) => document.activeElement === document.querySelector(selector), target)) {
      return presses;
    }
  }
  throw new Error(
    `${target} took no focus in ${String(tabLimit)} presses of Tab: is it a control the keyboard reaches?`,
  );
}

export async function put(page: Page, target: string, state: State | undefined): Promise<void> {
  if (state === undefined) {
    return;
  }
  if (state === "focus") {
    await focus(page, target);
  } else {
    await page.locator(target).hover();
    if (state === "press") {
      await page.mouse.down();
    }
  }
  await settle(page);
}

// a press is released where it was held, its click cancelled (page.ts) and its focus dropped, so it changes nothing a
// later check reads; moving off with the button held would drag a link, after which WebKit keeps the link's :active.
// The pointer then rests where it hovers nothing but the page.
export async function release(page: Page, state: State | undefined): Promise<void> {
  if (state === undefined) {
    return;
  }
  if (state === "focus") {
    await page.evaluate(() => {
      if (document.activeElement instanceof HTMLElement) {
        document.activeElement.blur();
      }
    });
    await settle(page);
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
  await rest(page);
}

// the pointer moved off to the window's bottom left, where it must hover nothing but the page
export async function rest(page: Page): Promise<void> {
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

// a click lands on the page settled, the pointer then moved off, so a hover is drawn only where a check puts it on
export async function give(page: Page, inputs: readonly Input[]): Promise<void> {
  for (const input of inputs) {
    await page.locator(input.click).click();
    await rest(page);
  }
}
