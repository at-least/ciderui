// npm run dist: writes dist/site.css, dist/console.css and zola/static/ciderui-zola.css with Tailwind (the lockfile's),
// each set's sheet Tailwind's base, Inter, every part of the set by name, the set's slots, every class of the type and
// of the parts' @utility rules, and every utility an example writes (decision 34), the sweeps' own sheets
// (test/harness/sheets.ts) into node_modules/.cache, each from its entry in test/harness/built.ts, the manifest of what
// each was built from (built.ts's manifestPath, which a run refuses a stale sheet by), and CiderLint's table of each
// theme slot's utility (test/harness/slots.ts's slotTablePath) from theme.css and both sets' built sheets (decision
// 104). pw.ts runs it before each run, so a run reads the stylesheets as the tree's CSS makes them. It prints each
// committed file it rewrote, which the gate refuses (decision 106).
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { builds, manifestPath, readBuiltHash, readSources } from "../test/harness/built.ts";
import { root, sets } from "../test/harness/parts.ts";
import { sweepDir } from "../test/harness/sheets.ts";
import { slotBindings, slotTablePath, slotTableSwift, slotUtilities, themeColors } from "../test/harness/slots.ts";

// the start of the line naming a committed file a build rewrote: the gate's dist step fails on one
export const rewrote = "dist: rewrote ";

function tailwind(input: string, output: string): void {
  const result = spawnSync(join(root, "node_modules", ".bin", "tailwindcss"), ["-i", input, "-o", output, "--minify"], {
    encoding: "utf8",
  });
  if (result.error !== undefined || result.status !== 0) {
    throw new Error(`tailwindcss -i ${input}: ${result.error?.message ?? result.stderr}`);
  }
}

const read = (path: string): string => (existsSync(path) ? readFileSync(path, "utf8") : "");

// CiderLint's table, from theme.css and both sets' built sheets; a set's refusal throws
function slotTable(): string {
  const { utilities, refusals } = slotUtilities(
    themeColors(read(join(root, "theme.css"))),
    ...sets.map((set) => slotBindings(read(join(root, "dist", `${set}.css`)), `${set}.css`)),
  );
  if (refusals.length > 0) {
    throw new Error(`dist: the sets' slots: ${refusals.join("; ")}`);
  }
  return slotTableSwift(utilities);
}

// writes every file; returns the committed ones (dist/, the Zola theme's sheet, the slot table, from the root) whose
// bytes changed. Each sheet is built to a temporary file first, so a failed build leaves the last one whole; the
// entries sit under node_modules, where their @import "tailwindcss" resolves. The slot table is written only where it
// changed, so a run that changed nothing leaves CiderLint's sources as they were.
export function buildDist(): string[] {
  const cache = join(root, "node_modules", ".cache");
  mkdirSync(cache, { recursive: true });
  mkdirSync(sweepDir, { recursive: true });
  const work = mkdtempSync(join(cache, "ciderui-dist-"));
  try {
    const built = builds().map((build, i) => {
      // hashed before Tailwind reads them, so a file changed during the build is stale after it
      const read = readSources(build);
      let input = join(work, `${String(i)}.entry.css`);
      if ("text" in build.entry) {
        writeFileSync(input, build.entry.text);
      } else {
        input = join(root, build.entry.file);
      }
      const from = join(work, `${String(i)}.css`);
      tailwind(input, from);
      return { build, from, read };
    });
    const changed: string[] = [];
    for (const { build, from } of built) {
      const to = join(root, build.output);
      if (!to.startsWith(sweepDir) && read(from) !== read(to)) {
        changed.push(build.output);
      }
      mkdirSync(dirname(to), { recursive: true });
      renameSync(from, to);
    }
    const manifest = Object.fromEntries(
      built.map(({ build, read: hashes }) => [build.output, { sheet: readBuiltHash(build.output), sources: hashes }]),
    );
    writeFileSync(join(root, manifestPath), `${JSON.stringify(manifest, null, 1)}\n`);
    const table = slotTable();
    if (table !== read(join(root, slotTablePath))) {
      writeFileSync(join(root, slotTablePath), table);
      changed.push(slotTablePath);
    }
    return changed;
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}

if (import.meta.main) {
  try {
    for (const path of buildDist()) {
      console.log(`${rewrote}${path}`);
    }
  } catch (error) {
    console.error(error instanceof Error ? error.message : String(error));
    process.exit(1);
  }
}
