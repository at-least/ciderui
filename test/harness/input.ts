// The real input a look puts a state on with: the pointer, its button, the keyboard's Tab.
import type { Page } from "@playwright/test";
import { settle } from "./page.ts";
import type { Input, State } from "./plan.ts";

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
    await page.locator(target).first().hover();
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

// the pointer moved off to a corner of the window, where it must hover nothing but the page
export async function rest(page: Page): Promise<void> {
  const [x, y] = await page.evaluate(() => {
    // a corner of the window where the page alone is: a footer or a sidebar may fill another, a sheet in the top
    // layer every one
    const corners: [number, number][] = [
      [0, innerHeight - 1],
      [innerWidth - 1, innerHeight - 1],
      [innerWidth - 1, 0],
      [0, 0],
    ];
    const bare = corners.find(([cx, cy]) => {
      const found = document.elementFromPoint(cx, cy);
      return found === null || found === document.documentElement || found === document.body;
    });
    return bare ?? corners[0] ?? [0, 0];
  });
  await page.mouse.move(x, y);
  await settle(page);
  // a sheet in the top layer (a modal dialog's backdrop, an open popover the window's size) fills every corner, so
  // the pointer hovers it and what holds it wherever it rests, as a user's would: those are not counted
  const hovered = await page.evaluate(() =>
    [...document.querySelectorAll(":hover")]
      .filter((el) => el !== document.documentElement && el !== document.body)
      .filter((el) => !el.matches(":modal, :popover-open") && el.querySelector(":modal, :popover-open") === null)
      // the page's own blocks hover nothing a kit rule reads: a part is an element of a cui- class
      .filter((el) => [...el.classList].some((name) => name.startsWith("cui-")))
      .map((el) => [el.tagName.toLowerCase(), ...el.classList].join(".")),
  );
  if (hovered.length > 0) {
    throw new Error(
      `the pointer at rest (${String(x)}, ${String(y)}) hovers ${hovered.join(" > ")}: a later check would read it hovered`,
    );
  }
}

// an input lands on the page settled; after a click the pointer moves off, so a hover is drawn only where a check puts
// it on. At the first frame, what the last input started is held at its start instead of settled.
export async function give(page: Page, inputs: readonly Input[], firstFrame: boolean): Promise<void> {
  for (const [i, input] of inputs.entries()) {
    if ("click" in input) {
      await page.locator(input.click).first().click();
    } else if ("key" in input) {
      await page.keyboard.press(input.key);
    } else {
      await indeterminate(page, input.indeterminate);
    }
    if (firstFrame && i === inputs.length - 1) {
      await hold(page);
    }
    if ("click" in input) {
      await rest(page);
    } else {
      await settle(page);
    }
  }
}

// a checkbox's indeterminate, a property only a page's script sets
async function indeterminate(page: Page, selector: string): Promise<void> {
  await page
    .locator(selector)
    .first()
    .evaluate((el) => {
      if (!(el instanceof HTMLInputElement && el.type === "checkbox")) {
        throw new Error("indeterminate is a checkbox's: the selector found another element");
      }
      el.indeterminate = true;
    });
}

// every animation running held at its start, so the reads after cannot see a later frame
async function hold(page: Page): Promise<void> {
  await page.evaluate(() => {
    for (const animation of document.getAnimations()) {
      animation.pause();
      animation.currentTime = 0;
    }
  });
}
