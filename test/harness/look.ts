import { readFileSync } from "node:fs";
import { test } from "@playwright/test";
import { expect } from "./matcher.ts";
import { give, put, release } from "./input.ts";
import { open, settle } from "./page.ts";
import { plan } from "./plan.ts";
import type { Case, PlannedCase } from "./plan.ts";

// a look table imports from here alone
export { asc, kit, record, tb } from "./want.ts";
export type { Wanted, Width } from "./want.ts";
export type { Case, Check, Input, State } from "./plan.ts";

// why a case is not read in an engine, or undefined where it is
export function skipped(testCase: Pick<PlannedCase, "forcedColors">, browserName: string): string | undefined {
  if (testCase.forcedColors && browserName !== "chromium") {
    return "forced colors are Chromium's emulation alone (WebKit has none; Firefox's override is a launch preference)";
  }
  return undefined;
}

// look declares a part's cases, a test each: dir is the part's directory (import.meta.dirname), its examples the
// committed ones, its stylesheet dist/<set>.css as it ships
export function look(dir: string, cases: readonly Case[]): void {
  const { set, part, css, cases: planned } = plan(dir, cases);
  for (const testCase of planned) {
    test(`${part} ${testCase.name}`, async ({ browser, browserName }) => {
      const skip = skipped(testCase, browserName);
      test.skip(skip !== undefined, skip);
      const body = { example: readFileSync(testCase.example, "utf8").trim(), dark: testCase.dark, lang: testCase.lang };
      const page = await open(browser, set, body, {
        width: testCase.first,
        height: testCase.height,
        touch: testCase.touch,
        forcedColors: testCase.forcedColors,
        reducedMotion: testCase.reducedMotion,
      });
      await give(page, testCase.inputs, testCase.firstFrame);
      for (const [width, checks] of testCase.steps) {
        if (width !== testCase.first) {
          await page.setViewportSize({ width, height: testCase.height });
          await settle(page);
        }
        for (const { check, wants } of checks) {
          if (check.chromium !== undefined && browserName !== "chromium") {
            test.info().annotations.push({ type: "chromium alone", description: `${check.target}: ${check.chromium}` });
            continue;
          }
          await put(page, check.on ?? check.target, check.state);
          const state =
            check.state === undefined
              ? ""
              : ` ${check.state === "focus" ? "focused" : `${check.state}ed`}${check.on === undefined ? "" : ` on ${check.on}`}`;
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
