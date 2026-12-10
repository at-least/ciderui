// npm run dist: writes dist/site.css, dist/console.css and zola/static/ciderui-zola.css with Tailwind (the lockfile's),
// each set's sheet Tailwind's base, Inter, every part of the set by name, the set's slots, every class of the type and
// of the parts' @utility rules, and every utility an example writes (decision 34). pw.ts runs it before each run, so a
// run reads the stylesheets as the tree's CSS makes them.
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readdirSync, readFileSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dirname, "..");
const sets = ["site", "console"] as const;

interface Part {
  readonly set: string;
  readonly name: string;
  readonly dir: string;
}

// sorted by name across both sets: the import order of equal-specificity rules
function parts(): Part[] {
  return sets
    .flatMap((set) =>
      readdirSync(join(root, "components", set), { withFileTypes: true })
        .filter((entry) => entry.isDirectory())
        .map((entry) => ({ set, name: entry.name, dir: `components/${set}/${entry.name}` })),
    )
    .sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0));
}

function utilities(sheet: string): string[] {
  return [...readFileSync(join(root, sheet), "utf8").matchAll(/^@utility (cui-[\w-]+)/gm)].map(([, name = ""]) => name);
}

function entry(set: string): string {
  const own = parts().filter((part) => part.set === set);
  const sheets = own.map((part) => `${part.dir}/${part.name}.css`);
  const classes = ["type.css", ...sheets].flatMap(utilities).join(" ");
  return [
    `@import "tailwindcss" source(none);`,
    `@source inline(${JSON.stringify(classes)});`,
    ...own.map((part) => `@source ${JSON.stringify(join(root, part.dir, "examples"))};`),
    ...["fonts.css", "index.css", ...sheets, `${set}.css`].map(
      (sheet) => `@import ${JSON.stringify(join(root, sheet))};`,
    ),
    "",
  ].join("\n");
}

function tailwind(input: string, output: string): void {
  const result = spawnSync(join(root, "node_modules", ".bin", "tailwindcss"), ["-i", input, "-o", output, "--minify"], {
    encoding: "utf8",
  });
  if (result.error !== undefined || result.status !== 0) {
    throw new Error(`tailwindcss -i ${input}: ${result.error?.message ?? result.stderr}`);
  }
}

// each sheet built to a temporary file first, so a failed build leaves the last one whole; the entries sit under
// node_modules, where their @import "tailwindcss" resolves
export function buildDist(): void {
  const cache = join(root, "node_modules", ".cache");
  mkdirSync(cache, { recursive: true });
  const work = mkdtempSync(join(cache, "ciderui-dist-"));
  try {
    const built: [string, string][] = sets.map((set) => {
      const input = join(work, `${set}.entry.css`);
      writeFileSync(input, entry(set));
      tailwind(input, join(work, `${set}.css`));
      return [join(work, `${set}.css`), join(root, "dist", `${set}.css`)];
    });
    tailwind(join(root, "zola", "css", "ciderui-zola.css"), join(work, "ciderui-zola.css"));
    built.push([join(work, "ciderui-zola.css"), join(root, "zola", "static", "ciderui-zola.css")]);
    for (const [from, to] of built) {
      renameSync(from, to);
    }
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}

if (import.meta.main) {
  buildDist();
}
