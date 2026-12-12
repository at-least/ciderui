// Which of a case a target reads and which it does not, each not read with its reason: every rule of it, for every
// target, in one function of values. A run reads what select gives (run.ts's runCase) and reports what it skips:
// Playwright's engines as a skipped test or a test's annotation, Safari as its report's counts.
import { iosPress } from "../../reference/press/ios-records.ts";
import { defaultHeight } from "./plan.ts";
import type { Check, PlannedCase } from "./plan.ts";
import type { Want, Width } from "./want.ts";

// Playwright's engines, and Safari on the Mac and on the iOS simulator's iPhone
export type Target = "chromium" | "webkit" | "firefox" | "mac" | "ios";

// the simulator's iPhone (an iPhone 17e) lays out this wide, as apple.com's phone width
export const phoneWidth: Width = 390;

// a check read at a width: its wants, or where atRest names a reason, what its target reads before its state is put on
export interface Reading {
  readonly check: Check;
  readonly wants: ReadonlyMap<string, Want>;
  readonly atRest?: string;
}

// a check at a width a target does not read, and why
export interface Unread {
  readonly width: Width;
  readonly target: string;
  readonly reason: string;
}

export type Selection =
  | { readonly skip: string }
  | {
      // the width the page loads at, the first of steps
      readonly first: Width;
      // each width the window is given, in order, and the checks read at it
      readonly steps: ReadonlyMap<Width, readonly Reading[]>;
      readonly unread: readonly Unread[];
    };

// a finger's press on the iPhone reads as the target at rest: Safari on iOS draws no :active under a held finger on a
// page with no touch listener, and drew none on apple.com's pills (rule 5 keeps the hover apple.com draws there behind
// (hover: hover))
const fingerPress = `reference/press/ios-records.ts: Safari on an iPhone drew no :active under a held finger on apple.com's pills (${iosPress.browser}, ${iosPress.date.slice(0, 10)}), nor on the kit, which writes no script (decision 11)`;

const safari = (target: Target): boolean => target === "mac" || target === "ios";

// why a case is not read on the target, or undefined where it is
function caseSkip(testCase: PlannedCase, target: Target): string | undefined {
  if (!safari(target)) {
    return testCase.forcedColors && target !== "chromium"
      ? "forced colors are Chromium's emulation alone (WebKit has none; Firefox's override is a launch preference)"
      : undefined;
  }
  if (testCase.forcedColors) {
    return "forced colors: Safari has no emulation of a high-contrast theme";
  }
  if (testCase.reducedMotion) {
    return "reduced motion is the system's setting, which a run does not change";
  }
  if (target === "mac" && testCase.touch) {
    return "a touch screen: the iOS simulator's (npm run safari -- --ios)";
  }
  if (target === "ios" && !testCase.touch) {
    return "the iPhone is a touch screen: a case of a mouse and keyboard is Safari's on the Mac";
  }
  if (target === "ios" && !testCase.steps.has(phoneWidth)) {
    return `the iPhone's window is ${String(phoneWidth)}px wide, a width the case does not read`;
  }
  if (target === "ios" && testCase.height !== defaultHeight) {
    return `the iPhone's window is its own height, where the case reads ${String(testCase.height)}px`;
  }
  return undefined;
}

// why a check is not read at a width on the target, or undefined where it is: the width first, then the check
function checkSkip(check: Check, width: Width, target: Target): string | undefined {
  if (target === "ios" && width !== phoneWidth) {
    return `the iPhone's window is ${String(phoneWidth)}px wide: a touch case's other widths are read in Playwright alone`;
  }
  if (check.chromium !== undefined && target !== "chromium") {
    return check.chromium;
  }
  if (check.safari !== undefined && safari(target)) {
    return check.safari;
  }
  if (target === "ios" && check.state === "hover") {
    return "a hover: a finger hovers nothing";
  }
  if (target === "ios" && check.state === "focus") {
    return "a Tab: the simulator's iPhone has no keyboard";
  }
  return undefined;
}

// what the target reads of the case: none, with the reason, or the widths its window is given and at each the checks
// read, every check not read listed with its reason; a case none of whose checks is read is not read
export function select(testCase: PlannedCase, target: Target): Selection {
  const skip = caseSkip(testCase, target);
  if (skip !== undefined) {
    return { skip };
  }
  const steps = new Map<Width, Reading[]>();
  const unread: Unread[] = [];
  for (const [width, planned] of testCase.steps) {
    const readings: Reading[] = [];
    for (const { check, wants } of planned) {
      const reason = checkSkip(check, width, target);
      if (reason !== undefined) {
        unread.push({ width, target: check.target, reason });
      } else if (target === "ios" && check.state === "press") {
        readings.push({ check, wants, atRest: fingerPress });
      } else {
        readings.push({ check, wants });
      }
    }
    if (target !== "ios" || width === phoneWidth) {
      steps.set(width, readings);
    }
  }
  const [first] = steps.keys();
  if (first === undefined || [...steps.values()].every((readings) => readings.length === 0)) {
    return { skip: "a case none of whose checks is read here" };
  }
  return { first, steps, unread };
}
