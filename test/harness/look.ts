import { readFileSync } from "node:fs";
import { test } from "@playwright/test";
import { playwrightDriver } from "./driver.ts";
import type { Driver } from "./driver.ts";
import { expect } from "./matcher.ts";
import type { Look } from "./matcher.ts";
import { give, put, release, settle } from "./input.ts";
import { open } from "./page.ts";
import type { Body } from "./page.ts";
import { plan } from "./plan.ts";
import type { Case, Check, PlannedCase, PlannedLook } from "./plan.ts";
import { readValues } from "./read.ts";
import type { Want, Width } from "./want.ts";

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

// why a check is not read in an engine, or undefined where it is
export function checkSkipped(check: Check, browserName: string): string | undefined {
  return check.chromium !== undefined && browserName !== "chromium" ? check.chromium : undefined;
}

// the example's document, as a case shows it
export function body(testCase: PlannedCase): Body {
  return { example: readFileSync(testCase.example, "utf8").trim(), dark: testCase.dark, lang: testCase.lang };
}

export interface Run {
  readonly driver: Driver;
  // the widths the browser reads the case at: its own, or those of them a fixed window can take
  readonly widths: readonly Width[];
  // why a check is not read here, or undefined where it is
  readonly skip: (check: Check) => string | undefined;
  // a check's look, judged as the run reports it
  readonly judge: (look: Look) => Promise<void>;
  readonly note: (target: string, reason: string) => void;
  // the reason a check's want is the target as it reads before its state is put on, or undefined: a finger's press on
  // an iPhone, which draws no :active there (test/safari/safari.ts)
  readonly wantAtRest?: (check: Check) => string | undefined;
}

// a case on a page loaded at its first width: its inputs, then at each width each check, its state put on by real
// input and taken off again
export async function runCase(part: string, css: string, testCase: PlannedCase, run: Run): Promise<void> {
  const { driver } = run;
  await give(driver, testCase.inputs, testCase.firstFrame);
  for (const [width, checks] of testCase.steps) {
    if (!run.widths.includes(width)) {
      continue;
    }
    if (width !== testCase.first) {
      await driver.resize(width, testCase.height);
      await settle(driver);
    }
    for (const { check, wants } of checks) {
      const reason = run.skip(check);
      if (reason !== undefined) {
        run.note(check.target, reason);
        continue;
      }
      const atRest = run.wantAtRest?.(check);
      const wanted = atRest === undefined ? wants : await restWants(driver, check, wants, atRest);
      await put(driver, check.on ?? check.target, check.state);
      const state =
        check.state === undefined
          ? ""
          : ` ${check.state === "focus" ? "focused" : `${check.state}ed`}${check.on === undefined ? "" : ` on ${check.on}`}`;
      await run.judge({
        label: `${part} ${testCase.name} at ${String(width)}px: ${check.target}${check.pseudo ?? ""}${state}`,
        target: check.target,
        pseudo: check.pseudo ?? null,
        wants: wanted,
        css,
      });
      await release(driver, check.state);
    }
  }
}

// each of a check's properties as the target reads before its state is put on, wanted with the reason
async function restWants(
  driver: Driver,
  check: Check,
  wants: ReadonlyMap<string, Want>,
  reason: string,
): Promise<ReadonlyMap<string, Want>> {
  const read = await driver.evaluate(readValues, {
    selector: check.target,
    pseudo: check.pseudo ?? null,
    props: [...wants.keys()],
  });
  return new Map(
    [...wants.keys()].map((prop) => {
      const value = read[prop];
      if (value === undefined) {
        throw new Error(`${check.target}: ${prop} read nothing at rest`);
      }
      return [prop, { value, source: reason }];
    }),
  );
}

// while a run collects (test/safari/), look() hands it each table instead of declaring Playwright's tests
let collecting: PlannedLook[] | undefined;

// the planned tables of the look files load() imports, as look() declares them
export async function collect(load: () => Promise<void>): Promise<readonly PlannedLook[]> {
  collecting = [];
  try {
    await load();
    return collecting;
  } finally {
    collecting = undefined;
  }
}

// look declares a part's cases, a test each: dir is the part's directory (import.meta.dirname), its examples the
// committed ones, its stylesheet dist/<set>.css as it ships, or a Zola theme part's the theme's pages' two
export function look(dir: string, cases: readonly Case[]): void {
  const planned = plan(dir, cases);
  if (collecting !== undefined) {
    collecting.push(planned);
    return;
  }
  const { set, part, css } = planned;
  for (const testCase of planned.cases) {
    test(`${part} ${testCase.name}`, async ({ browser, browserName }) => {
      const skip = skipped(testCase, browserName);
      test.skip(skip !== undefined, skip);
      const page = await open(browser, set, body(testCase), {
        width: testCase.first,
        height: testCase.height,
        touch: testCase.touch,
        forcedColors: testCase.forcedColors,
        reducedMotion: testCase.reducedMotion,
      });
      await runCase(part, css, testCase, {
        driver: playwrightDriver(page),
        widths: [...testCase.steps.keys()],
        skip: (check) => checkSkipped(check, browserName),
        judge: (look) => expect.soft(page).toMatchLook(look),
        note: (target, reason) => {
          test.info().annotations.push({ type: "chromium alone", description: `${target}: ${reason}` });
        },
      });
      await page.context().close();
    });
  }
}
