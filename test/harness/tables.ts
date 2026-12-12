// The look tables, found as the parts are: each part's <name>.look.ts, a Zola theme part's too, each exporting its
// table as a value (`export const table = look(...)`). Playwright's look spec (test/look/look.spec.ts) and a Safari
// run (test/safari/) import the same values. No browser package is imported here.
import { join, relative } from "node:path";
import { pathToFileURL } from "node:url";
import { parts, root, themeParts } from "./parts.ts";
import { PlannedLook } from "./plan.ts";
import type { PlannedCase } from "./plan.ts";

// the look files of the parts named, each a directory of components/<set>/ or test/zola/, or of every part; a name of
// none refused
export function lookFiles(names: readonly string[]): string[] {
  const all = [
    ...parts().map((part) => ({ name: part.name, dir: part.dir })),
    ...themeParts().map((name) => ({ name, dir: `test/zola/${name}` })),
  ];
  const unknown = names.filter((name) => !all.some((part) => part.name === name));
  if (unknown.length > 0) {
    throw new Error(
      `no part ${unknown.join(", ")}: a part is a directory of components/site, components/console or, the Zola theme's, test/zola`,
    );
  }
  return all
    .filter((part) => names.length === 0 || names.includes(part.name))
    .map((part) => join(root, part.dir, `${part.name}.look.ts`));
}

// the table a look file exports; a file whose table is not look()'s refused
export async function tableOf(file: string): Promise<PlannedLook> {
  const module: unknown = await import(pathToFileURL(file).href);
  const table: unknown = typeof module === "object" && module !== null ? Reflect.get(module, "table") : undefined;
  if (!(table instanceof PlannedLook)) {
    throw new Error(
      `${relative(root, file)} exports no table: write export const table = look(import.meta.dirname, [...])`,
    );
  }
  return table;
}

// the tables of the parts named, or of every part, in the parts' order
export async function tables(names: readonly string[]): Promise<PlannedLook[]> {
  const found: PlannedLook[] = [];
  for (const file of lookFiles(names)) {
    found.push(await tableOf(file));
  }
  return found;
}

// a case's test title: npm run pw -- test/look -g 'look.spec.ts <part> ' runs a part's cases, and
// -g ' <part> <case>$' one (in the line -g matches, the file's name, then the part's describe, then the title)
export function caseTitle(table: PlannedLook, testCase: PlannedCase): string {
  return `${table.part} ${testCase.name}`;
}
