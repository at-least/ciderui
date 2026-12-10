import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, test } from "@playwright/test";
import type { Browser, Page } from "@playwright/test";
import { focus, give, height } from "./input.ts";
import { open, root } from "./page.ts";
import type { Set } from "./page.ts";
import { computeTokens } from "./read.ts";

// the harness's input and its in-page reads, on committed examples
async function example(browser: Browser, set: Set, part: string, id: string): Promise<Page> {
  const markup = readFileSync(join(root, "components", set, part, "examples", `${id}.html`), "utf8");
  return open(
    browser,
    set,
    { example: markup, dark: false, lang: "en" },
    { width: 1200, height, touch: false, forcedColors: false },
  );
}

test("focus presses Tab from the page's start, wherever the focus was, and draws :focus-visible", async ({
  browser,
}) => {
  const page = await example(browser, "console", "console-tabs", "tabs");
  await page.locator('[href="#releases"]').focus();
  expect(await focus(page, '[href="#issues"]')).toBe(2);
  const read = await page.evaluate(() => ({
    focused: document.activeElement?.getAttribute("href"),
    visible: document.activeElement?.matches(":focus-visible"),
    mark: document.getElementById("cui-tab-start"),
  }));
  expect(read).toEqual({ focused: "#issues", visible: true, mark: null });
  await expect(focus(page, ".cui-console-tabs")).rejects.toThrow(
    ".cui-console-tabs took no focus in 60 presses of Tab: is it a control the keyboard reaches?",
  );
  await page.context().close();
});

test("a click input opens what it clicks, and the pointer then rests on nothing", async ({ browser }) => {
  const page = await example(browser, "console", "console-disclosure", "disclosure");
  await give(page, [{ click: ".cui-console-disclosure:last-child > summary" }]);
  const read = await page.evaluate(() => ({
    open: document.querySelector(".cui-console-disclosure:last-child")?.hasAttribute("open"),
    hovered: [...document.querySelectorAll(":hover")].filter(
      (el) => el !== document.documentElement && el !== document.body,
    ).length,
  }));
  expect(read).toEqual({ open: true, hovered: 0 });
  await page.context().close();
});

test("a token is computed beside the target, an em its parent's", async ({ browser }) => {
  const page = await example(browser, "console", "console-tabs", "tabs");
  await page.evaluate(() => {
    const nav = document.querySelector("nav");
    if (nav !== null) {
      nav.style.fontSize = "40px";
    }
  });
  const [width, color] = await page.evaluate(computeTokens, {
    selector: '[href="#issues"]',
    pairs: [["width", "2em"] as const, ["color", "oklch(0% 0 0 / 0.85)"] as const],
  });
  expect(width).toBe("80px");
  expect(color).toBe("oklch(0 0 0 / 0.85)");
  expect(await page.evaluate(() => document.querySelector("cui-tb-probe"))).toBeNull();
  await page.context().close();
});
