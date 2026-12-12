// Every part's example at 390px on an emulated touch screen, each control's target held to the HIG's control sizes
// (verdict.ts): a new part is held with no line of its own.
import type { Browser } from "@playwright/test";
import { expect, test } from "@playwright/test";
import { open } from "../harness/page.ts";
import { everyExample } from "../harness/parts.ts";
import type { Example } from "../harness/parts.ts";
import { fails, verdictOf } from "./verdict.ts";
import { defaultHeight } from "../harness/plan.ts";

interface Reading {
  readonly name: string;
  readonly inText: boolean;
  readonly box: [number, number];
  readonly target: [number, number];
}

// every function it calls is inside it: page.evaluate sends its source alone
function readTargets(): Reading[] {
  const selector =
    'a[href], button, input:not([type=hidden]), select, textarea, summary, [role=button], [tabindex]:not([tabindex="-1"])';
  const area = (one: Element): number => one.getBoundingClientRect().width * one.getBoundingClientRect().height;
  // a form control's labels, wrapping it or naming it by for=
  const labelsOf = (e: HTMLElement): HTMLLabelElement[] =>
    "labels" in e && e.labels instanceof NodeList
      ? [...e.labels].filter((l): l is HTMLLabelElement => l instanceof HTMLLabelElement)
      : [];
  return (
    [...document.querySelectorAll<HTMLElement>(selector)]
      // what a finger can tap now: shown, not disabled, and taking the pointer itself or through a label
      .filter(
        (e) =>
          e.checkVisibility({ visibilityProperty: true }) &&
          !e.matches(":disabled") &&
          (labelsOf(e).length > 0 || getComputedStyle(e).pointerEvents !== "none"),
      )
      // a scroll box takes tabindex for the keyboard; a finger drags it and presses nothing
      .filter(
        (e) =>
          e.matches("a[href], button, input, select, textarea, summary, [role=button]") ||
          !/auto|scroll/.test(getComputedStyle(e).overflow),
      )
      .map((e) => {
        const r = e.getBoundingClientRect();
        // a link inside a sentence: WCAG 2.5.8's inline exception, listed, not counted (its line's height is the text's)
        let block: HTMLElement = e.parentElement ?? document.body;
        while (getComputedStyle(block).display === "inline" && block.parentElement !== null) {
          block = block.parentElement;
        }
        const inText =
          e.tagName === "A" &&
          getComputedStyle(e).display === "inline" &&
          block.textContent.replace(e.textContent, "").trim() !== "";
        // its labels (wrapping it or naming it by for=) are its target too: a tap on one acts on it (a floating label)
        const labels = labelsOf(e).filter((l) => l.checkVisibility());
        const tiny = r.width <= 1 || r.height <= 1;
        const type = e instanceof HTMLInputElement ? e.type : "";
        const label =
          labels.length > 0 && (tiny || type === "checkbox" || type === "radio")
            ? labels.reduce((big, l) => (area(l) > area(big) ? l : big))
            : null;
        const anchor = label ?? e;
        // a control hidden until it is focused (the skip link): read focused, then blurred, as shown it covers the bar
        // after it (the global nav's wordmark)
        const focused = label === null && tiny;
        if (focused) {
          e.focus();
        }
        anchor.scrollIntoView({ block: "center", inline: "center" });
        const a = anchor.getBoundingClientRect();
        const x = a.left + a.width / 2;
        const y = a.top + a.height / 2;
        // the target as a finger meets it: from the anchor's center, each way, as far as a tap still lands on the
        // control (a ::after drawn round it counts; one clipped by a scroll box or under a neighbour's does not), every
        // 0.5px up to 40px: each way reads up to 0.5px short, so 43 holds a 44px target
        const ours = (px: number, py: number): boolean => {
          if (px < 0 || py < 0 || px >= innerWidth || py >= innerHeight) {
            return false;
          }
          const hit = document.elementFromPoint(px, py);
          return hit !== null && (e.contains(hit) || labels.some((l) => l.contains(hit)));
        };
        const reach = (dx: number, dy: number): number => {
          let d = 0;
          while (d < 40 && ours(x + dx * (d + 0.5), y + dy * (d + 0.5))) {
            d += 0.5;
          }
          return d;
        };
        const w = ours(x, y) ? reach(-1, 0) + reach(1, 0) : 0;
        const h = ours(x, y) ? reach(0, -1) + reach(0, 1) : 0;
        if (focused) {
          e.blur();
        }
        const first = typeof e.className === "string" ? e.className.trim().split(/\s+/)[0] : undefined;
        const name =
          e.tagName.toLowerCase() +
          (first === undefined || first === "" ? "" : `.${first}`) +
          (e instanceof HTMLInputElement ? `[${type}]` : "");
        return {
          name,
          inText,
          box: [Number(r.width.toFixed(1)), Number(r.height.toFixed(1))],
          target: [w, h],
        };
      })
  );
}

const pair = ([x, y]: readonly [number, number]): string => `${String(x)}x${String(y)}`;

const chromiumAlone = "the HIG's sizes are a layout's: Chromium reads every example once";

// each control's line, its verdict first, read off the example at 390px on a touch screen, with room round it so a
// target at its edge is not read short where it runs out of the window (a tap there lands nowhere)
async function controlsOf(browser: Browser, example: Example): Promise<{ line: string; fails: boolean }[]> {
  const page = await open(
    browser,
    example.set,
    { example: `<div style="padding: 48px 24px">${example.markup}</div>`, dark: false, lang: "en" },
    { width: 390, height: defaultHeight, touch: true, forcedColors: false, reducedMotion: false },
  );
  const read = await page.evaluate(readTargets);
  await page.context().close();
  return read.map((control) => {
    const verdict = verdictOf(control.target, control.inText);
    return {
      line: `${verdict} ${example.part}/${example.id} ${control.name} box ${pair(control.box)} target ${pair(control.target)}`,
      fails: fails(verdict),
    };
  });
}

const examples = everyExample();

// the control: a sweep that reads no control passes every example having held nothing
test("the sweep reads a button's target", async ({ browser, browserName }) => {
  test.skip(browserName !== "chromium", chromiumAlone);
  const button = examples.find((example) => example.part === "btn" && example.id === "default");
  expect(button, "components/site/btn/examples/default.html is gone: name another example with a button").toBeDefined();
  if (button !== undefined) {
    expect(await controlsOf(browser, button)).not.toEqual([]);
  }
});

for (const example of examples) {
  test(`${example.part}/${example.id}: every control is a target of 44pt on a touch screen`, async ({
    browser,
    browserName,
  }) => {
    test.skip(browserName !== "chromium", chromiumAlone);
    const controls = await controlsOf(browser, example);
    // every control's line kept in the run's report (--reporter=json), where a dated count is taken
    test.info().annotations.push(...controls.map(({ line }) => ({ type: "control", description: line })));
    expect(controls.filter((control) => control.fails).map(({ line }) => `${line}, want a target of 44x44`)).toEqual(
      [],
    );
  });
}
