// The kit's parts as the repository holds them, one directory each under components/<set>/ (rule 1): what Tailwind
// builds (scripts/dist.ts), what a Safari run reads (test/safari/) and what a sweep reads every example of. Nothing
// here imports a browser, so a script reads it too.
import { readdirSync, readFileSync } from "node:fs";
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
// are drawn in (decision 22); a file beside the parts' directories is none
export function parts(): Part[] {
  return sets
    .flatMap((set) =>
      readdirSync(join(root, "components", set), { withFileTypes: true })
        .filter((entry) => entry.isDirectory())
        .map((entry) => ({ set, name: entry.name, dir: `components/${set}/${entry.name}` })),
    )
    .sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));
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
export function everyExample(): Example[] {
  return parts().flatMap((part) =>
    readdirSync(join(root, part.dir, "examples"))
      .filter((file) => file.endsWith(".html"))
      .toSorted()
      .map((file) => ({
        set: part.set,
        part: part.name,
        id: file.slice(0, -".html".length),
        markup: readFileSync(join(root, part.dir, "examples", file), "utf8"),
      })),
  );
}
