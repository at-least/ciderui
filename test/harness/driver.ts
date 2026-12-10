// A browser as the harness drives it: real input and code run in the page. Playwright's page (every gate's Chromium
// and WebKit, Firefox at integration) and a WebDriver session of Safari (test/safari/) each implement it, so a look
// table is read by one loop (look.ts's runCase), one input (input.ts) and one matcher in every browser.
import type { Page } from "@playwright/test";

// what a page is sent as a function's argument: JSON, which both drivers send, so tsc refuses a value JSON would change
// (undefined inside an object, a Map, NaN)
export type Json = string | number | boolean | null | readonly Json[] | { readonly [key: string]: Json };

export interface Driver {
  // runs fn in the page, its source alone sent: every function it calls is inside it
  evaluate<A extends Json | undefined, R>(fn: (arg: A) => R | Promise<R>, arg: A): Promise<R>;
  // whether the element a finger last tapped keeps :hover, as Safari on the iPhone keeps it until another is tapped
  readonly stickyHover: boolean;
  // the pointer onto the center of the first element the selector finds
  hover(selector: string): Promise<void>;
  // a click on the first element the selector finds
  click(selector: string): Promise<void>;
  // the pointer's button (a finger on a touch screen) held down where the pointer is, and let go
  down(): Promise<void>;
  up(): Promise<void>;
  // the pointer to a point of the window
  move(x: number, y: number): Promise<void>;
  // a key pressed on the page as it is: Tab moves the focus to the next control, links among them
  key(key: "Tab" | "Escape"): Promise<void>;
  // the window's content resized
  resize(width: number, height: number): Promise<void>;
}

// a call of fn on arg as the page runs it: fn's source and arg's JSON, which is all either driver sends
export function call<A extends Json | undefined, R>(fn: (arg: A) => R | Promise<R>, arg: A): string {
  return `(${fn.toString()})(${arg === undefined ? "" : JSON.stringify(arg)})`;
}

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

declare global {
  interface Window {
    // while true, a click is cancelled before the page sees it: input.ts's release of a press
    cuiCancelClicks: boolean;
  }
}

// What both drivers run in the page, each function whole: page.evaluate and WebDriver send a function's source alone.

// a click cancelled while window.cuiCancelClicks is set, so a press released on a link follows nothing
export function listenForCancelledClicks(): void {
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
}

export function cancelClicks(on: boolean): void {
  window.cuiCancelClicks = on;
}

// the faces that failed to load, once every face asked for has settled
export function failedFaces(): Promise<string[]> {
  return document.fonts.ready.then((faces) =>
    [...faces]
      .filter((face) => face.status === "error")
      .map((face) => [face.family, face.style, face.weight, face.unicodeRange].join(" ")),
  );
}

export function matchesMedia(query: string): boolean {
  return matchMedia(query).matches;
}

// two frames, then every finite animation and transition running to its end, then two frames more
export async function settleFrames(): Promise<void> {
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
}

// a mark focused at the page's start, in no tab order, which the next Tab leaves
export function markTabStart(): void {
  const mark = document.createElement("span");
  mark.id = "cui-tab-start";
  mark.tabIndex = -1;
  document.body.prepend(mark);
  mark.focus();
}

export function dropTabMark(): void {
  document.getElementById("cui-tab-start")?.remove();
}

export function focused(selector: string): boolean {
  return document.activeElement === document.querySelector(selector);
}

export function blurFocus(): void {
  if (document.activeElement instanceof HTMLElement) {
    document.activeElement.blur();
  }
}

// a corner of the window where the page alone is: a footer or a sidebar may fill another, a sheet in the top layer
// every one
export function bareCorner(): [number, number] {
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
}

// the kit's parts the pointer hovers, but a sheet in the top layer (a modal dialog's backdrop, an open popover the
// window's size) and what holds it, which fill every corner, as a user's pointer would hover them wherever it rests;
// the page's own blocks hover nothing a kit rule reads: a part is an element of a cui- class
export function hoveredParts(): string[] {
  return [...document.querySelectorAll(":hover")]
    .filter((el) => el !== document.documentElement && el !== document.body)
    .filter((el) => !el.matches(":modal, :popover-open") && el.querySelector(":modal, :popover-open") === null)
    .filter((el) => [...el.classList].some((name) => name.startsWith("cui-")))
    .map((el) => [el.tagName.toLowerCase(), ...el.classList].join("."));
}

// every animation running held at its start, so the reads after cannot see a later frame
export function holdAnimations(): void {
  for (const animation of document.getAnimations()) {
    animation.pause();
    animation.currentTime = 0;
  }
}

// a checkbox's indeterminate, a property only a page's script sets, on the first element the selector finds
export function setIndeterminate(selector: string): void {
  const el = document.querySelector(selector);
  if (!(el instanceof HTMLInputElement && el.type === "checkbox")) {
    throw new Error("indeterminate is a checkbox's: the selector found another element");
  }
  el.indeterminate = true;
}

// the center of the first element the selector finds, in the window, scrolled into view first where it is not: where
// a pointer moved onto it lands, as Playwright's hover lands
export function centerOf(selector: string): [number, number] {
  const el = document.querySelector(selector);
  if (el === null) {
    throw new Error(`no element for ${selector}`);
  }
  el.scrollIntoView({ block: "nearest", inline: "nearest" });
  const box = el.getBoundingClientRect();
  return [box.left + box.width / 2, box.top + box.height / 2];
}
