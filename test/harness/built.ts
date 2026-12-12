// What each stylesheet npm run dist builds is built from, and whether the built sheets are still what their sources
// make. scripts/dist.ts builds each sheet from its entry here and writes the manifest: each sheet's content hash and
// those of the files Tailwind read for it (the entry's @import files, theirs in turn, and the files of its @source
// directories), with its entry's own text. Playwright's run (test/harness/setup.ts) and a Safari run refuse a sheet
// whose sources moved since, before any test reads it. Content hashes, not times: a checkout or a mount keeps neither.
// No browser package is imported here.
import { createHash } from "node:crypto";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative, resolve } from "node:path";
import { parts, root, sets } from "./parts.ts";
import { readSweepEntries, sweepDir } from "./sheets.ts";

// a sheet npm run dist builds: its entry, a text written for Tailwind or a file of the tree, and where it goes
export interface Build {
  // from the root
  readonly output: string;
  readonly entry: { readonly text: string } | { readonly file: string };
}

function utilities(sheet: string): string[] {
  return [...readFileSync(join(root, sheet), "utf8").matchAll(/^@utility (cui-[\w-]+)/gm)].map(([, name = ""]) => name);
}

// a set's sheet: Tailwind's base, Inter, every part of the set by name, the set's slots, every class of the type and of
// the parts' @utility rules, and every utility an example writes (decision 34)
function setEntry(set: string): string {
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

// every sheet npm run dist builds: each set's, the Zola theme's and the sweeps' own (sheets.ts)
export function builds(): Build[] {
  return [
    ...sets.map((set) => ({ output: `dist/${set}.css`, entry: { text: setEntry(set) } })),
    { output: "zola/static/ciderui-zola.css", entry: { file: "zola/css/ciderui-zola.css" } },
    ...Object.entries(readSweepEntries()).map(([name, text]) => ({
      output: relative(root, join(sweepDir, `${name}.css`)),
      entry: { text },
    })),
  ];
}

export const manifestPath = "node_modules/.cache/ciderui-dist.json";

// each built sheet's hash and its sources', by path from the root; "entry" is a written entry's text, the root taken
// out, so it reads alike in any checkout
export type Manifest = Readonly<
  Record<string, { readonly sheet: string; readonly sources: Readonly<Record<string, string>> }>
>;

const hash = (text: string | Buffer): string => createHash("sha256").update(text).digest("hex");

// the files of the tree a CSS text has Tailwind read: its @import files (Tailwind's own, "tailwindcss…", are none) and
// theirs, and each file of its @source directories, from the root; a form this does not follow is refused, so no file
// Tailwind reads is left out of the hashes
function readBy(css: string, from: string, found: Set<string>): void {
  for (const [statement, path = ""] of css.matchAll(/@(?:import|source)\s+(?:"([^"]*)")?[^;]*;/g)) {
    if (path.startsWith("tailwindcss") || /^@source\s+inline\(/.test(statement)) {
      continue;
    }
    if (!path.startsWith("/") && !path.startsWith(".")) {
      throw new Error(
        `built.ts follows an @import or @source of a quoted path from / or ., or of tailwindcss: write ${statement} so`,
      );
    }
    const absolute = resolve(from, path);
    if (statSync(absolute).isDirectory()) {
      for (const file of readdirSync(absolute, { recursive: true, withFileTypes: true })) {
        if (file.isFile()) {
          found.add(relative(root, join(file.parentPath, file.name)));
        }
      }
    } else if (!found.has(relative(root, absolute))) {
      found.add(relative(root, absolute));
      readBy(readFileSync(absolute, "utf8"), dirname(absolute), found);
    }
  }
}

// the sources of a build as the tree holds them now, each with its hash
export function readSources(build: Build): Record<string, string> {
  const found = new Set<string>();
  const hashes: Record<string, string> = {};
  if ("text" in build.entry) {
    hashes["entry"] = hash(build.entry.text.replaceAll(root, ""));
    readBy(build.entry.text, root, found);
  } else {
    found.add(build.entry.file);
    readBy(readFileSync(join(root, build.entry.file), "utf8"), dirname(join(root, build.entry.file)), found);
  }
  for (const path of [...found].toSorted()) {
    hashes[path] = hash(readFileSync(join(root, path)));
  }
  return hashes;
}

// a built sheet's hash, or undefined where it is not built
function readSheetHash(output: string): string | undefined {
  const path = join(root, output);
  return existsSync(path) ? hash(readFileSync(path)) : undefined;
}

// a sheet npm run dist has just built: its hash
export function readBuiltHash(output: string): string {
  const digest = readSheetHash(output);
  if (digest === undefined) {
    throw new Error(`dist: ${output} was not written`);
  }
  return digest;
}

// what a manifest of the tree now would hold, read from the tree: each build's sources now, and its sheet as built
function readTreeManifest(): Manifest {
  return Object.fromEntries(
    builds().map((build) => [build.output, { sheet: readSheetHash(build.output) ?? "", sources: readSources(build) }]),
  );
}

// each sheet the recorded manifest does not hold as the tree now makes it, a line each naming the first file that
// moved; none where every sheet is fresh
export function stale(recorded: Manifest, now: Manifest): string[] {
  const mend = "run npm run dist";
  return Object.entries(now).flatMap(([output, { sheet, sources: nowSources }]) => {
    const was = recorded[output];
    if (was === undefined) {
      return [`${output} is not in ${manifestPath}: ${mend}`];
    }
    if (was.sheet !== sheet) {
      return [`${output} is not the sheet npm run dist built: ${mend}`];
    }
    for (const [path, digest] of Object.entries(nowSources)) {
      const before = was.sources[path];
      if (before === undefined) {
        return [`${output} was built before ${path} was among its sources: ${mend}`];
      }
      if (before !== digest) {
        return [`${output} was built from another ${path}: ${mend}`];
      }
    }
    const gone = Object.keys(was.sources).find((path) => nowSources[path] === undefined);
    return gone === undefined ? [] : [`${output} was built from ${gone}, which it no longer reads: ${mend}`];
  });
}

function isManifest(value: unknown): value is Manifest {
  const isHashes = (hashes: unknown): boolean =>
    typeof hashes === "object" &&
    hashes !== null &&
    Object.values(hashes).every((digest) => typeof digest === "string");
  return (
    typeof value === "object" &&
    value !== null &&
    Object.values(value).every(
      (one: unknown) =>
        typeof one === "object" &&
        one !== null &&
        "sheet" in one &&
        typeof one.sheet === "string" &&
        "sources" in one &&
        isHashes(one.sources),
    )
  );
}

// throws, naming each stale sheet and npm run dist, where a built sheet is not what the tree's sources make now
export function refuseStale(): void {
  const path = join(root, manifestPath);
  if (!existsSync(path)) {
    throw new Error(`${manifestPath} is not written: run npm run dist, which builds the sheets a run reads`);
  }
  const recorded: unknown = JSON.parse(readFileSync(path, "utf8"));
  if (!isManifest(recorded)) {
    throw new Error(`${manifestPath} is no manifest npm run dist writes: run npm run dist`);
  }
  const lines = stale(recorded, readTreeManifest());
  if (lines.length > 0) {
    throw new Error(`the built stylesheets are stale:\n${lines.join("\n")}`);
  }
}
