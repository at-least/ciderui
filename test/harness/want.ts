import type { ApplePage, AscPage, AscTokens, ProbeAt } from "./record.ts";

export interface Want {
  readonly value: string;
  readonly source: string;
  // a token's value, computed in the page on this property of an element beside the target before it is compared
  readonly computed?: string;
}

// a window width in CSS pixels: apple.com's (1600, 1200, 900, 390), one each side of a breakpoint (apple.com's 735 and
// 834; the console's 640, 735, 1023 and 1024, the last of a band; App Store Connect's older look's 1068), and App Store
// Connect's windows (1920, 1440) and a small phone's (375)
export type Width =
  | 1920
  | 1600
  | 1440
  | 1200
  | 1069
  | 1068
  | 1025
  | 1024
  | 1023
  | 900
  | 834
  | 833
  | 736
  | 735
  | 734
  | 641
  | 640
  | 390
  | 375;

// apple.com's widths but its 1600, which a case names where the window's max-width reads otherwise there
export const widths: readonly Width[] = [1200, 900, 390];

// only record(), asc(), tb() and kit() write one, so every value a table wants has its source
const sourced: unique symbol = Symbol("sourced");

export interface Wanted {
  readonly [sourced]: true;
  readonly props: readonly string[];
  // the widths its values name one by one, each one the case must read
  readonly widths: readonly Width[];
  at(width: Width): ReadonlyMap<string, Want>;
}

export interface RecordOptions {
  readonly state?: string;
  // the width of the record read at the case's width, where apple.com's step is elsewhere
  readonly at?: Partial<Record<Width, number>>;
  // the record's property read for the case's, where apple.com draws it on another
  readonly as?: Readonly<Record<string, string>>;
}

const textWidths = new Set(["width", "box-width"]);

// a record of a page that drew SF, where the image draws Inter: a width is the text's and is no record's
function refuseWidths(call: string, props: readonly string[]): void {
  for (const prop of props) {
    if (textWidths.has(prop)) {
      throw new Error(`${call}: a record reads no width (${prop}): it is the text's`);
    }
  }
}

// a probe of a recorded page, its name written as a literal: reference/records.ts finds the probes a record holds so; apple.com
// drew SF where the image draws Inter, so a width is the text's and is no record's
export function record<P extends ApplePage>(
  page: P,
  probe: keyof P["probes"] & string,
  props: readonly string[],
  options: RecordOptions = {},
): Wanted {
  refuseWidths(`record(${page.name}, "${probe}")`, props);
  return {
    [sourced]: true,
    props,
    widths: widthKeys(options.at ?? {}),
    at(width) {
      const recordWidth = options.at?.[width] ?? width;
      const where = `${page.name}:${probe}${options.state === undefined ? "" : `:${options.state}`}`;
      const read = page.probes[probe]?.[recordWidth];
      if (read === undefined) {
        throw new Error(`${page.file} has no ${probe} at ${String(recordWidth)}px`);
      }
      const styles = options.state === undefined ? read.styles : read.states[options.state];
      if (styles === undefined) {
        throw new Error(`${page.file} has no ${where} at ${String(recordWidth)}px`);
      }
      const wants = new Map<string, Want>();
      for (const prop of props) {
        const theirs = options.as?.[prop] ?? prop;
        const value = boxValue(read.box, theirs, options.state) ?? styles[theirs];
        if (value === undefined) {
          throw new Error(`${page.file} has no ${theirs} in ${where} at ${String(recordWidth)}px`);
        }
        const source = `${page.file} ${where} ${theirs} at ${String(recordWidth)}px (${page.browser}, ${page.date.slice(0, 10)})`;
        wants.set(prop, { value, source });
      }
      return wants;
    },
  };
}

// the probe read its box at rest alone
function boxValue(box: ProbeAt["box"], prop: string, state: string | undefined): string | undefined {
  if (!prop.startsWith("box-") || box === undefined || state !== undefined) {
    return undefined;
  }
  const lengths: Record<string, number | undefined> = {
    "box-height": box.height,
    "box-width": box.width,
    "box-top": box.top,
    "box-left": box.left,
    "box-right": box.left === undefined ? undefined : box.left + box.width,
  };
  const length = lengths[prop];
  return length === undefined ? undefined : `${String(length)}px`;
}

const allWidths: readonly Width[] = [
  1920, 1600, 1440, 1200, 1025, 1024, 1023, 900, 834, 833, 736, 735, 734, 641, 640, 390, 375,
];

function widthKeys(byWidth: Readonly<Partial<Record<Width, unknown>>>): Width[] {
  return allWidths.filter((width) => width in byWidth);
}

export type KitValue = string | Readonly<Partial<Record<Width, string>>>;

// the kit's own value where no record is the standard: the reason says why, or names the decision that does
export function kit(reason: string, values: Readonly<Record<string, KitValue>>): Wanted {
  if (reason.trim() === "") {
    throw new Error("kit: a value of the kit's own needs its reason");
  }
  const props = Object.keys(values);
  return {
    [sourced]: true,
    props,
    widths: [...new Set(Object.values(values).flatMap((value) => (typeof value === "string" ? [] : widthKeys(value))))],
    at(width) {
      const wants = new Map<string, Want>();
      for (const prop of props) {
        const value = values[prop];
        const at = typeof value === "string" ? value : value?.[width];
        if (at === undefined) {
          throw new Error(`kit("${reason}"): ${prop} has no value at ${String(width)}px`);
        }
        wants.set(prop, { value: at, source: `kit: ${reason}` });
      }
      return wants;
    },
  };
}

// the console's steps, each the last width of a band (decision 20): the page scale's phone to 640px, the stacked table
// to 735px, the sidebar's sheet to 1023px, the toolkit's Content's middle room to 1024px
export const consoleSteps: readonly Width[] = [640, 735, 1023, 1024];

// App Store Connect's desktop window, where a record holds a part's own sizes, which do not move with the window's
const desktop = 1920;

function band(width: number): number {
  return consoleSteps.filter((step) => step < width).length;
}

// a band's widths, as an error names them
function bandName(band: number): string {
  const low = band === 0 ? 0 : (consoleSteps[band - 1] ?? 0) + 1;
  const high = consoleSteps[band];
  if (high === undefined) {
    return `from ${String(low)}px`;
  }
  return low === high ? `at ${String(low)}px` : `from ${String(low)}px to ${String(high)}px`;
}

// a probe of App Store Connect's page, read at its one window's width: one read at a desktop's a value that does not
// move with the window's (a console part's own sizes), one read at another the layout of its band alone, between the
// same console steps; its text was SF, so a width is no record's
export function asc<P extends AscPage>(page: P, probe: keyof P["probes"] & string, props: readonly string[]): Wanted {
  refuseWidths(`asc(${page.name}, "${probe}")`, props);
  return {
    [sourced]: true,
    props,
    widths: [],
    at(width) {
      const read = band(page.width);
      if (page.width !== desktop && read !== band(width)) {
        throw new Error(
          `asc(${page.name}, "${probe}"): read in a window ${String(page.width)}px wide, a layout the console draws ${bandName(read)} alone, not at ${String(width)}px: move the check to a case of widths ${bandName(read)}, or read ${page.name} again at a width of the case's band`,
        );
      }
      const probed = page.probes[probe];
      if (probed === undefined) {
        throw new Error(`${page.file} has no ${probe}`);
      }
      const wants = new Map<string, Want>();
      for (const prop of props) {
        const box = prop === "box-height" ? probed.box?.height : undefined;
        const value = box === undefined ? probed.styles[prop] : `${String(box)}px`;
        if (value === undefined) {
          throw new Error(`${page.file} has no ${prop} in ${page.name}:${probe}`);
        }
        const source = `${page.file} ${page.name}:${probe} ${prop} at ${String(page.width)}px (${page.browser}, ${page.date.slice(0, 10)})`;
        wants.set(prop, { value, source });
      }
      return wants;
    },
  };
}

// a box length (read.ts's box-*) is read as a token on a block's height or width; box-shadow is a property
const boxLengths = new Set(["box-width", "box-top", "box-left", "box-right", "box-x", "box-y"]);

function tokenProperty(prop: string): string {
  if (prop === "box-height") {
    return "height";
  }
  return boxLengths.has(prop) ? "width" : prop;
}

// App Store Connect's token for each property, its value computed in the page beside the target (a length in em or a
// color as the engine spells it): the one want resolved in the page, not when the table loads
export function tb<T extends AscTokens>(page: T, byProp: Readonly<Record<string, keyof T["tokens"] & string>>): Wanted {
  const props = Object.keys(byProp);
  return {
    [sourced]: true,
    props,
    widths: [],
    at() {
      const wants = new Map<string, Want>();
      for (const prop of props) {
        const name = byProp[prop] ?? "";
        const value = page.tokens[name];
        if (value === undefined) {
          throw new Error(`${page.file} has no --tb-${name}`);
        }
        const source = `${page.file} --tb-${name}: ${value} (${page.browser}, ${page.date.slice(0, 10)})`;
        wants.set(prop, { value, source, computed: tokenProperty(prop) });
      }
      return wants;
    },
  };
}
