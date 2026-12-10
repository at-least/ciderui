import { existsSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { root } from "./page.ts";
import type { Set } from "./page.ts";
import { widths } from "./want.ts";
import type { Want, Wanted, Width } from "./want.ts";

// a state is put on by real input: hover moves the pointer onto the target, press moves it there and holds the
// button down, so a pressed target is hovered too
export type State = "hover" | "press";

export interface Check {
  readonly target: string;
  readonly pseudo?: "::before" | "::after";
  readonly state?: State;
  readonly want: Wanted;
}

export interface Case {
  readonly name: string;
  readonly example: string;
  readonly widths?: readonly [Width, ...Width[]];
  readonly touch?: boolean;
  readonly checks: readonly [Check, ...Check[]];
}

export interface Planned {
  readonly check: Check;
  readonly wants: ReadonlyMap<string, Want>;
}

export interface PlannedCase {
  readonly name: string;
  readonly example: string;
  readonly touch: boolean;
  readonly first: Width;
  readonly steps: ReadonlyMap<Width, readonly Planned[]>;
}

export interface PlannedLook {
  readonly set: Set;
  readonly part: string;
  readonly css: string;
  readonly cases: readonly PlannedCase[];
}

// a look's table, every wanted value resolved when it loads, so a record's missing probe, width or property, an
// example missing or two cases of one name fail before a browser opens
export function plan(dir: string, cases: readonly Case[]): PlannedLook {
  const where = relative(root, dir).split(sep);
  const [top, set, part] = where;
  if (where.length !== 3 || top !== "components" || (set !== "site" && set !== "console") || part === undefined) {
    throw new Error(`look: ${dir} is no part's directory (components/<set>/<name>): pass import.meta.dirname`);
  }
  const names = new Set<string>();
  const planned = cases.map((testCase): PlannedCase => {
    if (names.has(testCase.name)) {
      throw new Error(`${part}: two cases are named "${testCase.name}"`);
    }
    names.add(testCase.name);
    const example = join(dir, "examples", `${testCase.example}.html`);
    if (!existsSync(example)) {
      throw new Error(`${part} ${testCase.name}: no example ${relative(root, example)}`);
    }
    const caseWidths = testCase.widths ?? widths;
    const steps = new Map<Width, readonly Planned[]>();
    for (const width of caseWidths) {
      steps.set(
        width,
        testCase.checks.map((check) => {
          try {
            return { check, wants: check.want.at(width) };
          } catch (error) {
            throw new Error(
              `${part} ${testCase.name}: ${check.target}: ${error instanceof Error ? error.message : String(error)}`,
              { cause: error },
            );
          }
        }),
      );
    }
    return { name: testCase.name, example, touch: testCase.touch ?? false, first: caseWidths[0] ?? 1200, steps };
  });
  return { set, part, css: `components/${set}/${part}/${part}.css`, cases: planned };
}
