// The kit's parts as the repository holds them, one directory each under components/<set>/ (rule 1): what Tailwind
// builds (scripts/dist.ts), what a Safari run reads (test/safari/) and what a sweep reads every example of. Nothing
// here imports a browser, so a script reads it too.
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

export const root = join(import.meta.dirname, "..", "..");

export const sets = ["site", "console"] as const;

export type Set = (typeof sets)[number];

export interface Part {
  readonly set: Set;
  readonly name: string;
  // components/<set>/<name>, from the repository's root
  readonly dir: string;
}

// every part, by name across both sets: the order a set's stylesheet imports them in, which equal-specificity rules
// are drawn in (decision 22); a file beside the parts' directories is none. From a tree other than this checkout's
// (another commit's, test/pictures/) where from names one
export function parts(from: string = root): Part[] {
  return sets
    .flatMap((set) =>
      readdirSync(join(from, "components", set), { withFileTypes: true })
        .filter((entry) => entry.isDirectory())
        .map((entry) => ({ set, name: entry.name, dir: `components/${set}/${entry.name}` })),
    )
    .sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));
}

// the Zola theme's own parts, which no set holds (decision 116): each a directory of test/zola holding its look,
// <name>.look.ts, and its examples, its rules zola/css/<name>.css
export function themeParts(): string[] {
  return readdirSync(join(root, "test", "zola"), { withFileTypes: true })
    .filter(
      (entry) => entry.isDirectory() && existsSync(join(root, "test", "zola", entry.name, `${entry.name}.look.ts`)),
    )
    .map((entry) => entry.name)
    .toSorted();
}

// one committed example of a part, as a sweep reads every one: a new part is held with no line of its own
export interface Example {
  readonly set: Set;
  readonly part: string;
  // the example's file name without .html
  readonly id: string;
  readonly markup: string;
}

// every example of every part, the parts in parts()'s order, each part's by file name
export function everyExample(from: string = root): Example[] {
  return parts(from).flatMap((part) =>
    readdirSync(join(from, part.dir, "examples"))
      .filter((file) => file.endsWith(".html"))
      .toSorted()
      .map((file) => ({
        set: part.set,
        part: part.name,
        id: file.slice(0, -".html".length),
        markup: readFileSync(join(from, part.dir, "examples", file), "utf8"),
      })),
  );
}

// a wrapper an example is shown in: a set's surface (a ground its parts are drawn on), or the frame a set's page gives
export interface Surface {
  readonly name: string;
  readonly open: string;
  readonly close: string;
}

// the grounds each set's parts are drawn on: the site set's page and a dark section, the console's page and a card,
// light and dark
export const surfaces: Readonly<Record<Set, readonly Surface[]>> = {
  site: [
    { name: "page", open: `<div class="cui-light">`, close: `</div>` },
    { name: "dark", open: `<div class="cui-dark">`, close: `</div>` },
  ],
  console: [
    { name: "page", open: `<div class="cui-console-page">`, close: `</div>` },
    { name: "dark", open: `<div class="cui-console-page cui-dark">`, close: `</div>` },
    { name: "card", open: `<div class="cui-console-page"><div class="cui-console-card">`, close: `</div></div>` },
    {
      name: "card dark",
      open: `<div class="cui-console-page cui-dark"><div class="cui-console-card">`,
      close: `</div></div>`,
    },
  ],
};

// an example as its set's page holds it: a console part inside the console's page, a site part as it is
export function framed(example: Example): string {
  return example.set === "console" ? `<div class="cui-console-page">${example.markup}</div>` : example.markup;
}

// an example on a surface
export function on(surface: Surface, example: Example): string {
  return surface.open + example.markup + surface.close;
}
