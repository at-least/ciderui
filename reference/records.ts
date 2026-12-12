// What the look tables and the sweeps read of the probes' records, so a probe writes those and no more: each
// apple.com probe a reader names (record(<page>, "<probe>", …), <page> imported by its own name from
// reference/apple.com/records/<page>.ts), each App Store Connect probe (asc(<page>, "<probe>"), from
// reference/asc/records/<page>.ts), and the string literals of a reader that imports the toolkit's tokens
// (reference/asc/records/tokens.ts), each a token's name or, ending in "-", the start of every name it reads. A reader
// is a components/**/*.ts or a test/**/*.ts but the harness's own (test/harness/, whose unit tests read pages of their
// own); a record read live in TypeScript of its own (reference/<probe>/records.ts) is its probe's.
import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join, relative } from "node:path";
import { format, resolveConfig } from "prettier";

export interface Reads {
  // each page's probes, by the name a reader imports it under
  readonly apple: Map<string, Set<string>>;
  readonly asc: Map<string, Set<string>>;
  readonly tokens: Set<string>;
}

const importLine = /import \{([^}]*)\} from "([^"]*)"/g;
const recordCall = /record\(\s*(\w+),\s*"([^"]+)"/g;
const ascCall = /asc\(\s*(\w+),\s*"([^"]+)"/g;
const literal = /"([A-Za-z][\w-]*)"/g;
const from = {
  apple: /\/reference\/apple\.com\/records\/[\w-]+\.ts$/,
  tokens: /\/reference\/asc\/records\/tokens\.ts$/,
  asc: /\/reference\/asc\/records\/[\w-]+\.ts$/,
  live: /\/reference\/[\w-]+\/records\.ts$/,
};

function add(read: Map<string, Set<string>>, page: string, probe: string): void {
  const probes = read.get(page) ?? new Set<string>();
  probes.add(probe);
  read.set(page, probes);
}

const noReads = (): Reads => ({ apple: new Map(), asc: new Map(), tokens: new Set() });

// what one reader reads, the file's text given; a call of a page it imports from nowhere a record is refused, naming the
// import to write
export function readsOf(file: string, text: string): Reads {
  const reads = noReads();
  const imported = {
    apple: new Set<string>(),
    tokens: new Set<string>(),
    asc: new Set<string>(),
    live: new Set<string>(),
  };
  for (const [, names = "", path = ""] of text.matchAll(importLine)) {
    const source = (["apple", "tokens", "asc", "live"] as const).find((key) => from[key].test(path));
    if (source !== undefined) {
      for (const name of names.split(",")) {
        imported[source].add(name.trim());
      }
    }
  }
  for (const [, page = "", probe = ""] of text.matchAll(recordCall)) {
    if (imported.live.has(page)) {
      continue;
    }
    if (!imported.apple.has(page)) {
      throw new Error(
        `${file}: record(${page}, …): import ${page} by its own name from reference/apple.com/records/<page>.ts, or from a live probe's reference/<probe>/records.ts`,
      );
    }
    add(reads.apple, page, probe);
  }
  for (const [, page = "", probe = ""] of text.matchAll(ascCall)) {
    if (!imported.asc.has(page)) {
      throw new Error(`${file}: asc(${page}, …): import ${page} by its own name from reference/asc/records/<page>.ts`);
    }
    add(reads.asc, page, probe);
  }
  if (imported.tokens.size > 0) {
    for (const [, name = ""] of text.matchAll(literal)) {
      reads.tokens.add(name);
    }
  }
  return reads;
}

function files(dir: string, skip: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      return path === skip ? [] : files(path, skip);
    }
    return entry.name.endsWith(".ts") ? [path] : [];
  });
}

// what every reader in the repository at root reads, read from its files
export function readsIn(root: string): Reads {
  const reads = noReads();
  const harness = join(root, "test", "harness");
  for (const dir of ["components", "test"]) {
    for (const file of files(join(root, dir), harness)) {
      const one = readsOf(relative(root, file), readFileSync(file, "utf8"));
      for (const source of ["apple", "asc"] as const) {
        for (const [page, probes] of one[source]) {
          for (const probe of probes) {
            add(reads[source], page, probe);
          }
        }
      }
      for (const token of one.tokens) {
        reads.tokens.add(token);
      }
    }
  }
  return reads;
}

// a record's text as the gate's prettier keeps it, written to path
export async function writeRecord(path: string, text: string): Promise<void> {
  const options = await resolveConfig(path);
  writeFileSync(path, await format(text, { ...options, filepath: path }));
}
