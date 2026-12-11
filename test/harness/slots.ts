// The theme's color utilities and the slots each set binds them to, read off theme.css and a set's built sheet: a
// utility of theme.css (text-body, border-divider) reads a --cui-set-* variable, which each set's sheet binds to one of
// its own --cui-c-* slots, so a site's own sheet, built once, draws the colors of whichever set its page links. What a
// slot's utility (text-(--cui-c-text)) is written as instead is this table's. Nothing here imports a browser.

// theme.css's namespaces of a color and the utilities Tailwind makes of each
const namespaces: readonly { readonly variablePrefix: string; readonly prefixes: readonly string[] }[] = [
  { variablePrefix: "--text-color-", prefixes: ["text"] },
  { variablePrefix: "--background-color-", prefixes: ["bg"] },
  {
    variablePrefix: "--color-",
    prefixes: ["text", "bg", "border", "outline", "decoration", "fill", "stroke", "ring", "divide", "accent", "caret"],
  },
];

export interface ThemeColor {
  // theme.css's variable, --color-divider
  readonly themeVar: string;
  // the utility Tailwind makes of it, border-divider
  readonly utility: string;
  // the utility's prefix, border
  readonly prefix: string;
  // the set's variable it reads, --cui-set-divider
  readonly setVar: string;
}

const declarations = (block: string): [string, string][] =>
  [...block.matchAll(/(--[\w-]+)\s*:\s*([^;]+)(?:;|$)/g)].map(([, name = "", value = ""]) => [name, value.trim()]);

// the custom property a value is var() of alone, or undefined
const varOf = (value: string): string | undefined => /^var\((--[\w-]+)\)$/.exec(value)?.[1];

// the bodies of theme.css's @theme rules; one holding a rule of its own (an @keyframes) is refused, as this reader would
// stop at its first } and lose every color after it
function themeBlocks(text: string): string[] {
  return [...text.matchAll(/@theme[^{]*\{/g)].map((match) => {
    const start = match.index + match[0].length;
    const end = text.indexOf("}", start);
    const block = text.slice(start, end < 0 ? text.length : end);
    if (block.includes("{")) {
      throw new Error(
        `theme.css: an @theme rule holds a rule of its own (${block.slice(block.lastIndexOf(";", block.indexOf("{")) + 1, block.indexOf("{")).trim()}): test/harness/slots.ts reads declarations alone there; move the rule out of @theme or read its form here`,
      );
    }
    return block;
  });
}

// every color utility of theme.css's @theme rules that reads a --cui-set-* variable
export function themeColors(themeCSS: string): ThemeColor[] {
  return themeBlocks(themeCSS.replaceAll(/\/\*[\s\S]*?\*\//g, "")).flatMap((block) =>
    declarations(block).flatMap(([themeVar, value]) => {
      const setVar = varOf(value);
      if (setVar === undefined || !setVar.startsWith("--cui-set-")) {
        return [];
      }
      return namespaces.flatMap(({ variablePrefix, prefixes }) => {
        const name = themeVar.startsWith(variablePrefix) ? themeVar.slice(variablePrefix.length) : "";
        return name === ""
          ? []
          : prefixes.map((prefix) => ({ themeVar, utility: `${prefix}-${name}`, prefix, setVar }));
      });
    }),
  );
}

export interface Bindings {
  // the stylesheet a set's bindings are written in, site.css or console.css
  readonly sheet: string;
  // each --cui-set-* variable to its --cui-c-* slot
  readonly bindings: ReadonlyMap<string, string>;
  readonly refusals: readonly string[];
}

// a set's bindings of its --cui-set-* variables to --cui-c-* slots, read off its built sheet, each a declaration's
// (after a { or a ;); a variable bound to two slots is refused, naming sheet, where they are written
export function slotBindings(builtCSS: string, sheet: string): Bindings {
  const bindings = new Map<string, string>();
  const refusals: string[] = [];
  for (const [, setVar = "", value = ""] of builtCSS.matchAll(/[{;]\s*(--cui-set-[\w-]+)\s*:\s*([^;}]+)/g)) {
    const slot = varOf(value.trim());
    if (slot === undefined || !slot.startsWith("--cui-c-")) {
      continue;
    }
    const other = bindings.get(setVar);
    if (other !== undefined && other !== slot) {
      refusals.push(`${sheet}: ${setVar} is bound to two slots, ${other} and ${slot}`);
    }
    bindings.set(setVar, slot);
  }
  return { sheet, bindings, refusals };
}

// each slot's utility by its prefix, "<prefix>-(<slot>)" to the utility a page writes for it, over the bindings of one
// set or of several (a site's own sheet is drawn on either); a theme color a set does not bind, and two utilities for
// one prefix and slot, are refused
export function slotUtilities(
  colors: readonly ThemeColor[],
  ...sets: readonly Bindings[]
): { utilities: Map<string, string>; refusals: string[] } {
  const utilities = new Map<string, string>();
  const refusals: string[] = [];
  const where = sets.map((one) => one.sheet).join(" and ");
  for (const one of sets) {
    for (const color of colors) {
      const slot = one.bindings.get(color.setVar);
      if (slot === undefined) {
        refusals.push(
          `no --cui-c-* slot is bound to ${color.setVar}, which theme.css's ${color.themeVar} reads: bind one in ${one.sheet}, or take the variable out of theme.css`,
        );
        continue;
      }
      const key = `${color.prefix}-(${slot})`;
      const other = utilities.get(key);
      if (other !== undefined && other !== color.utility) {
        refusals.push(
          `${where}: ${key} has two utilities, ${other} and ${color.utility}: give the two variables different slots`,
        );
      }
      utilities.set(key, color.utility);
    }
  }
  return { utilities, refusals };
}

export const slotTablePath = "swift/Sources/CiderLintRules/SlotUtilities.generated.swift";

// the Swift source of CiderLint's table of each slot's utility, which npm run slots writes to slotTablePath
export function slotTableSwift(utilities: ReadonlyMap<string, string>): string {
  const rows = [...utilities].sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
  return [
    "// Code generated by `npm run slots` from theme.css and dist/'s sheets (test/harness/slots.ts). DO NOT EDIT.",
    "",
    "/// Each theme slot's utility to the utility a site writes for it, over both sets' bindings.",
    "let slotUtilities: [String: String] = [",
    ...rows.map(([slot, utility]) => `  ${JSON.stringify(slot)}: ${JSON.stringify(utility)},`),
    "]",
    "",
  ].join("\n");
}
