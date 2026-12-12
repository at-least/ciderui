import { existsSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { root } from "./parts.ts";
import type { Set } from "./parts.ts";
import { widths } from "./want.ts";
import type { Want, Wanted, Width } from "./want.ts";

// the window's height where a case names none
export const defaultHeight = 800;

export type Lang = "en" | "zh-Hant";

// the sheets a look's page links: a set's, or the Zola theme's pages' two (decision 116)
export type Sheet = Set | "zola";

// a state is put on by real input: hover moves the pointer onto the target, press moves it there and holds the
// button down, so a pressed target is hovered too (on a touch screen, a finger's press: no hover rule applies); focus
// presses Tab from the page's start until the target has it, as the keyboard focuses
export type State = "hover" | "press" | "focus";

export interface Check {
  readonly target: string;
  readonly pseudo?: "::before" | "::after" | "::placeholder" | "::details-content" | "::backdrop";
  readonly state?: State;
  // where the state is put on, where it is not the target: a label read while its input has the focus
  readonly on?: string;
  // why the check is read in Chromium alone: a value of a text's box (its width, its line's height, a measure in
  // ch), which WebKit on Linux draws in Inter a fraction wider and Safari in SF
  readonly chromium?: string;
  // why the check is not read in Safari, where WebKit on Linux reads it: a text's box, which Safari draws in the
  // system's font (SF) and every engine of the image in Inter
  readonly safari?: string;
  readonly want: Wanted;
}

// what the page is given before its checks, in order: a click on the first element its selector finds (the pointer
// then moved off), a key pressed on the page as it is (on a page loaded, Tab reaches the first stop), or a checkbox's
// indeterminate set on the first its selector finds, as a page's script sets it (no input or markup can)
export type Input =
  { readonly click: string } | { readonly key: "Tab" | "Escape" } | { readonly indeterminate: string };

export interface Case {
  readonly name: string;
  readonly example: string;
  readonly widths?: readonly [Width, ...Width[]];
  readonly touch?: boolean;
  // the example inside a cui-dark section, a dark part of a light page, as a page sets one
  readonly dark?: boolean;
  // the page's language, which a part's :lang(zh) rules and tokens.css's [lang|="zh"] read
  readonly lang?: Lang;
  // forced colors, a system setting: Chromium's emulation alone
  readonly forcedColors?: boolean;
  // the window's height, where a part's place reads it (defaultHeight otherwise)
  readonly height?: number;
  // the system's setting that stills motion, which base.css answers
  readonly reducedMotion?: boolean;
  readonly inputs?: readonly Input[];
  // read at the first frame of what the inputs started: every animation held at its start
  readonly firstFrame?: boolean;
  readonly checks: readonly [Check, ...Check[]];
}

export interface Planned {
  readonly check: Check;
  readonly wants: ReadonlyMap<string, Want>;
}

export interface PlannedCase {
  readonly name: string;
  // the committed example's markup
  readonly markup: string;
  readonly forcedColors: boolean;
  readonly height: number;
  readonly reducedMotion: boolean;
  readonly inputs: readonly Input[];
  readonly firstFrame: boolean;
  readonly touch: boolean;
  readonly dark: boolean;
  readonly lang: Lang;
  readonly steps: ReadonlyMap<Width, readonly Planned[]>;
}

// a part's look table as a value: a class, so a run that imports a table's file (tables.ts) tells it from any other
// value its export could hold
export class PlannedLook {
  readonly set: Sheet;
  readonly part: string;
  // the stylesheet a read that is not its want mends
  readonly css: string;
  readonly cases: readonly PlannedCase[];

  constructor(set: Sheet, part: string, css: string, cases: readonly PlannedCase[]) {
    this.set = set;
    this.part = part;
    this.css = css;
    this.cases = cases;
  }
}

// look plans a part's cases: dir is the part's directory (import.meta.dirname), its examples the committed ones, its
// stylesheet dist/<set>.css as it ships, or a Zola theme part's the theme's pages' two. Every wanted value is resolved
// when the table loads, so a record's missing probe, width or property, an example missing or two cases of one name
// fail before a browser opens; it reads the part's files and nothing else
export function look(dir: string, cases: readonly Case[]): PlannedLook {
  const where = relative(root, dir).split(sep);
  const [top, set, part] = where;
  // a set's part, its sheet the set's, or the Zola theme's (decision 116), its sheet the theme's pages' two
  const sheet: Sheet | undefined =
    top === "components" && (set === "site" || set === "console")
      ? set
      : top === "test" && set === "zola"
        ? set
        : undefined;
  if (where.length !== 3 || sheet === undefined || part === undefined) {
    throw new Error(
      `look: ${dir} is no part's directory (components/<set>/<name>) and no Zola theme part's (test/zola/<name>): pass import.meta.dirname`,
    );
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
    if (testCase.firstFrame === true && (testCase.inputs ?? []).length === 0) {
      throw new Error(`${part} ${testCase.name}: a first frame is what an input started, and the case gives none`);
    }
    for (const check of testCase.checks) {
      if (check.on !== undefined && check.state === undefined) {
        throw new Error(`${part} ${testCase.name}: ${check.target} names where its state goes (on) and no state`);
      }
      const unread = check.want.widths.filter((width) => !caseWidths.includes(width));
      if (unread.length > 0) {
        throw new Error(
          `${part} ${testCase.name}: ${check.target} names a value at ${unread.join(", ")}px, a width the case does not read (${caseWidths.join(", ")})`,
        );
      }
    }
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
    return {
      name: testCase.name,
      markup: readFileSync(example, "utf8").trim(),
      forcedColors: testCase.forcedColors ?? false,
      height: testCase.height ?? defaultHeight,
      reducedMotion: testCase.reducedMotion ?? false,
      inputs: testCase.inputs ?? [],
      firstFrame: testCase.firstFrame ?? false,
      touch: testCase.touch ?? false,
      dark: testCase.dark ?? false,
      lang: testCase.lang ?? "en",
      steps,
    };
  });
  const css = sheet === "zola" ? `zola/css/${part}.css` : `components/${sheet}/${part}/${part}.css`;
  return new PlannedLook(sheet, part, css, planned);
}
