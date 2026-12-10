import type { ApplePage, ProbeAt } from "./record.ts";

export interface Want {
  readonly value: string;
  readonly source: string;
}

// a window width in CSS pixels: apple.com's (1600, 1200, 900, 390) or one each side of the 735px breakpoint
export type Width = 1600 | 1200 | 900 | 390 | 735 | 734;

// apple.com's widths but its 1600, which a case names where the window's max-width reads otherwise there
export const widths: readonly Width[] = [1200, 900, 390];

// only record() and kit() write one, so every value a table wants has its source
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

// a probe of a ported page, its name written as a literal: scripts/port-records ports the probes it finds so; apple.com
// drew SF where the image draws Inter, so a width is the text's and is no record's
export function record<P extends ApplePage>(
  page: P,
  probe: keyof P["probes"] & string,
  props: readonly string[],
  options: RecordOptions = {},
): Wanted {
  for (const prop of props) {
    if (textWidths.has(prop)) {
      throw new Error(`record(${page.name}, "${probe}"): a record reads no width (${prop}): it is the text's`);
    }
  }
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

const allWidths: readonly Width[] = [1600, 1200, 900, 390, 735, 734];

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
