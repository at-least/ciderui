// What reference/apple.com's probe reads on a page: its url and widths, and its probes, each an element (selected, or
// injected with markup of apple.com's classes), what of its computed style is read, and what is done to the page
// before (a hover, a tap, keys typed, a click, a value set, a scroll) and forced on it after (a state).

// a point in the window, at a window's width
export type Point = (width: number) => readonly [number, number];

export function at(x: number, y: number): Point {
  return () => [x, y];
}

// a change to the page put on before a probe is read, as the page's script would: the page hears no event of it
export type SetStep =
  | { readonly kind: "attr"; readonly selector: string; readonly name: string; readonly value: string }
  | { readonly kind: "noAttr"; readonly selector: string; readonly name: string }
  | { readonly kind: "value" | "addClass"; readonly selector: string; readonly value: string };

export function attr(selector: string, name: string, value: string): SetStep {
  return { kind: "attr", selector, name, value };
}

export function noAttr(selector: string, name: string): SetStep {
  return { kind: "noAttr", selector, name };
}

export function setValue(selector: string, value: string): SetStep {
  return { kind: "value", selector, value };
}

export function addClass(selector: string, value: string): SetStep {
  return { kind: "addClass", selector, value };
}

export interface Probe {
  readonly name: string;
  // " >>> " steps into a shadow root
  readonly select?: string;
  // markup appended to into (or body) before select runs, inside it
  readonly inject?: string;
  readonly into?: string;
  // where a state is forced, if not on the element read
  readonly stateOn?: string;
  // the frame whose URL holds this, where the element is
  readonly frame?: string;
  readonly pseudo?: string;
  readonly props?: readonly string[];
  readonly vars?: readonly string[];
  // a property whose value is a base64 SVG: its picture's viewBox, shapes and paint
  readonly image?: readonly string[];
  readonly keyframes?: boolean;
  // [section, attribute, row]: each section's attribute and its count of rows
  readonly sections?: readonly [string, string, string];
  readonly matches?: readonly string[];
  readonly box?: boolean;
  readonly position?: boolean;
  // pseudo-classes forced one at a time; "focus+focus-visible" forces both
  readonly states?: readonly string[];
  readonly scroll?: number;
  readonly blur?: boolean;
  readonly set?: readonly SetStep[];
  readonly hover?: string;
  readonly hoverAt?: Point;
  // ms waited after a hover; 1500 where unnamed
  readonly hovered?: number;
  readonly pointer?: Point;
  readonly tap?: string;
  readonly type?: readonly string[];
  // ms waited after typing; 2500 where unnamed
  readonly typed?: number;
  readonly click?: string;
  readonly clickAt?: Point;
  // ms waited after a click; where unnamed, the page settles instead
  readonly afterClick?: number;
  // the element within which the first width's animations are watched
  readonly animations?: string;
  // the widths read at, where not all the page's
  readonly widths?: readonly number[];
}

export interface Page {
  readonly url: string;
  // chromium where unnamed; chrome plays what needs Widevine (reference/chrome.Dockerfile's image)
  readonly browser?: "chromium" | "chrome";
  readonly colorScheme?: "dark" | "light";
  readonly touch?: boolean;
  // one width inside each of apple.com's bands where unnamed
  readonly widths?: readonly number[];
  // ms waited once the page loads
  readonly wait?: number;
  // ms waited after each resize; 800 where unnamed
  readonly settle?: number;
  readonly probes: readonly Probe[];
}

export const defaultWidths: readonly number[] = [1600, 1200, 900, 390];

// what the page's place and read functions are handed of a probe: its data, not its points or waits, each field
// left out where it is unset
export function given(probe: Probe): Record<string, unknown> {
  const fields = [
    "name",
    "select",
    "inject",
    "into",
    "stateOn",
    "pseudo",
    "props",
    "vars",
    "image",
    "keyframes",
    "sections",
    "matches",
    "box",
    "position",
    "scroll",
    "blur",
    "set",
  ] as const;
  const out: Record<string, unknown> = {};
  for (const field of fields) {
    const value = probe[field];
    const unset =
      value === undefined ||
      value === false ||
      value === 0 ||
      value === "" ||
      (Array.isArray(value) && value.length === 0);
    if (!unset) {
      out[field] = value;
    }
  }
  return out;
}

// A probe that clicks is named with the ones after it: they read what the click opened. The page read on a touch
// screen, its probes those named, each state of theirs one of states.
export function touched(page: Page, names: readonly string[], states: readonly string[]): Page {
  if (states.length === 0) {
    throw new Error(`touched(${page.url}): empty states`);
  }
  const probes = page.probes
    .filter((probe) => names.includes(probe.name))
    .map((probe) =>
      probe.states === undefined || probe.states.length === 0
        ? probe
        : { ...probe, states: probe.states.filter((state) => states.includes(state)) },
    );
  const missing = names.filter((name) => !probes.some((probe) => probe.name === name));
  if (missing.length > 0) {
    throw new Error(`no probe ${missing.join(" ")} in ${page.url}'s spec`);
  }
  return { ...page, touch: true, probes };
}

// the probes named, in the probes' order, not the names'
export function pick(probes: readonly Probe[], ...names: string[]): Probe[] {
  const out = probes.filter((probe) => names.includes(probe.name));
  const missing = names.filter((name) => !out.some((probe) => probe.name === name));
  if (missing.length > 0) {
    throw new Error(`pick: no probe ${missing.join(" ")}`);
  }
  return out;
}

// the property lists the specs read
export const typeProps: readonly string[] = [
  "font-family",
  "font-size",
  "line-height",
  "font-weight",
  "letter-spacing",
  "color",
];
export const boxProps: readonly string[] = [
  "padding-top",
  "padding-right",
  "padding-bottom",
  "padding-left",
  "margin-top",
  "margin-bottom",
  "border-top-width",
  "border-top-style",
  "border-top-color",
  "border-bottom-width",
  "border-bottom-style",
  "border-bottom-color",
  "border-top-left-radius",
  "background-color",
  "box-shadow",
  "min-width",
  "min-height",
  "max-width",
];
export const motionProps: readonly string[] = [
  "transition-property",
  "transition-duration",
  "transition-timing-function",
];
export const blurProps: readonly string[] = ["backdrop-filter", "-webkit-backdrop-filter"];
export const linkProps: readonly string[] = ["text-decoration-line", "text-decoration-color", "text-underline-offset"];
export const focusProps: readonly string[] = ["outline-style", "outline-color", "outline-width", "outline-offset"];
export const pageProps: readonly string[] = [
  ...typeProps,
  "background-color",
  "-webkit-font-smoothing",
  "font-synthesis",
  "text-rendering",
];
export const textProps: readonly string[] = [
  "display",
  "text-align",
  "white-space",
  "text-decoration-line",
  "cursor",
  "vertical-align",
  "opacity",
];
export const flexProps: readonly string[] = [
  "display",
  "flex-direction",
  "flex-wrap",
  "align-items",
  "justify-content",
  "row-gap",
  "column-gap",
];
export const animationProps: readonly string[] = [
  "animation-name",
  "animation-duration",
  "animation-delay",
  "animation-timing-function",
  "animation-fill-mode",
  "animation-iteration-count",
];
