// The real input a look puts a state on with: the pointer, its button, the keyboard's Tab, through a Driver.
import {
  bareCorner,
  blurFocus,
  cancelClicks,
  dropTabMark,
  focused,
  holdAnimations,
  hoveredParts,
  markTabStart,
  setIndeterminate,
  settleFrames,
} from "./driver.ts";
import type { Driver } from "./driver.ts";
import type { Input, State } from "./plan.ts";

// Tab presses from the page's start before a focus is refused: more than any example's controls
const tabLimit = 60;

// waits two frames, then for every finite animation and transition running, then two frames more
export async function settle(driver: Driver): Promise<void> {
  await driver.evaluate(settleFrames, undefined);
}

// the keyboard's focus: Tab pressed from the page's start (a mark focused there, in no tab order, then gone) until the
// target has it, so a check reads what the keyboard reaches and :focus-visible as the keyboard draws it; the presses it
// took
export async function focus(driver: Driver, target: string): Promise<number> {
  await driver.evaluate(markTabStart, undefined);
  for (let presses = 1; presses <= tabLimit; presses++) {
    await driver.key("Tab");
    await driver.evaluate(dropTabMark, undefined);
    if (await driver.evaluate(focused, target)) {
      return presses;
    }
  }
  throw new Error(
    `${target} took no focus in ${String(tabLimit)} presses of Tab: is it a control the keyboard reaches?`,
  );
}

export async function put(driver: Driver, target: string, state: State | undefined): Promise<void> {
  if (state === undefined) {
    return;
  }
  if (state === "focus") {
    await focus(driver, target);
  } else {
    await driver.hover(target);
    if (state === "press") {
      await driver.down();
    }
  }
  await settle(driver);
}

// a press is released where it was held, its click cancelled (driver.ts) and its focus dropped, so it changes nothing
// a later check reads; moving off with the button held would drag a link, after which WebKit keeps the link's :active.
// The pointer then rests where it hovers nothing but the page.
export async function release(driver: Driver, state: State | undefined): Promise<void> {
  if (state === undefined) {
    return;
  }
  if (state === "focus") {
    await driver.evaluate(blurFocus, undefined);
    await settle(driver);
    return;
  }
  if (state === "press") {
    await driver.evaluate(cancelClicks, true);
    await driver.up();
    await driver.evaluate(cancelClicks, false);
    await driver.evaluate(blurFocus, undefined);
  }
  await rest(driver);
}

// the pointer moved off to a corner of the window, where it must hover nothing but the page. Safari on the iPhone keeps
// :hover on the element a finger last tapped, as a user's would, so where the driver's hover sticks it is not counted:
// no kit rule reads :hover on a touch screen (rule 5 puts each behind (hover: hover))
export async function rest(driver: Driver): Promise<void> {
  const [x, y] = await driver.evaluate(bareCorner, undefined);
  await driver.move(x, y);
  await settle(driver);
  if (driver.stickyHover) {
    return;
  }
  const hovered = await driver.evaluate(hoveredParts, undefined);
  if (hovered.length > 0) {
    throw new Error(
      `the pointer at rest (${String(x)}, ${String(y)}) hovers ${hovered.join(" > ")}: a later check would read it hovered`,
    );
  }
}

// an input lands on the page settled; after a click the pointer moves off, so a hover is drawn only where a check puts
// it on. At the first frame, what the last input started is held at its start instead of settled.
export async function give(driver: Driver, inputs: readonly Input[], firstFrame: boolean): Promise<void> {
  for (const [i, input] of inputs.entries()) {
    if ("click" in input) {
      await driver.click(input.click);
    } else if ("key" in input) {
      await driver.key(input.key);
    } else {
      await driver.evaluate(setIndeterminate, input.indeterminate);
    }
    if (firstFrame && i === inputs.length - 1) {
      await driver.evaluate(holdAnimations, undefined);
    }
    if ("click" in input) {
      await rest(driver);
    } else {
      await settle(driver);
    }
  }
}
