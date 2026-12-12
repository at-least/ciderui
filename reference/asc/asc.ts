// What reference/asc's probe checks and writes, apart from the browser (probe.ts): the argument a spec's page reader is
// given, the verdict on what the page handed back (a result is written only once it passes), and the records a look
// table or a sweep reads, records/<page>.ts and records/tokens.ts. The readers, reader.js and tokens.js, run in App
// Store Connect's page; a result carries the SHA-256 of each, of the argument and of itself, as the page computed them.
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { writeRecord } from "../records.ts";
import type { Reads } from "../records.ts";
import { join } from "node:path";
import type { Probe, Spec } from "./pages.ts";

export const here = import.meta.dirname;
export const recordsDir = join(here, "records");

// a reader's text as the page holds it, whose digest a result carries: the file's, without its last newline
function readerText(file: string): string {
  return readFileSync(join(here, file), "utf8").replace(/\n$/, "");
}

export const probeReader = readerText("reader.js");
export const tokensReader = readerText("tokens.js");

// what the spec's page reader is given, as JSON: its probes, or the tokens it reads
export function specGiven(spec: Spec): readonly Probe[] | { prefixes: readonly string[]; exclude: readonly string[] } {
  return "tokens" in spec ? spec.tokens : spec.probes;
}

// JSON with every object's keys sorted, as the page's canon() writes it (Array.prototype.sort's UTF-16 order)
export function canonical(value: unknown): string {
  if (Array.isArray(value)) {
    return `[${value.map(canonical).join(",")}]`;
  }
  if (typeof value === "object" && value !== null) {
    const entries = Object.entries(value)
      .filter(([, v]) => v !== undefined)
      .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
    return `{${entries.map(([key, v]) => `${JSON.stringify(key)}:${canonical(v)}`).join(",")}}`;
  }
  return JSON.stringify(value);
}

// SHA-256 of the text's UTF-8, its bytes as numbers, as the page's sha() gives it
export function digest(text: string): number[] {
  return [...createHash("sha256").update(text, "utf8").digest()];
}

// the script that reads the spec's page, its value the reader's output: a probes reader's { result, sha256 }; a
// tokens reader downloads <name>.json and gives a count
export function pageCall(name: string, spec: Spec): string {
  return "tokens" in spec
    ? `(${tokensReader})(${JSON.stringify(spec.tokens)}, ${JSON.stringify(`${name}.json`)})`
    : `(${probeReader})(${JSON.stringify(spec.probes)})`;
}

// nothing of the account in what was read: no id (six digits or more, not a fraction's), no UUID, no address
export function holdsIDOrAddress(text: string): boolean {
  return /(?<![\d.])\d{6,}/.test(text) || /[0-9a-f]{8}-[0-9a-f]{4}-|@/.test(text);
}

export function maskPathIDs(path: string): string {
  return path
    .replace(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/g, "<team>")
    .replace(/\d{6,}/g, "<app>");
}

// where the page was sent, if not the spec's path (the sign-in's redirect can come after the load): the message names
// the spec's path and the page's with its ids masked, never an id
export function wrongPage(name: string, spec: Spec, filled: string, pageURL: string): string | undefined {
  const reached = new URL(pageURL);
  if (reached.pathname === filled) {
    return undefined;
  }
  return `${name}: not on ${spec.path} (sent to ${reached.host}${maskPathIDs(reached.pathname)}): sign in again (node reference/asc/probe.ts --login)`;
}

// a probes reader's output, { result, sha256 }, as a record's file holds it: the result with its sha256 beside it
export function unwrap(name: string, handed: unknown): Record<string, unknown> {
  if (!isObject(handed) || !isObject(handed["result"]) || handed["sha256"] === undefined) {
    throw new Error(`${name}: the reader handed back no result and sha256`);
  }
  return { ...handed["result"], sha256: handed["sha256"] };
}

// the spec's path with its <app> and <team> filled from ids.json's
export function fillPath(path: string, ids: Readonly<Record<string, string>>, idsFile: string): string {
  return path.replace(/<(app|team)>/g, (_, key: string) => {
    const id = ids[key];
    if (id === undefined || id === "") {
      throw new Error(`${idsFile} has no asc.${key} for ${path}`);
    }
    return id;
  });
}

// a value as a template literal writes it
function text(value: unknown): string {
  if (typeof value === "string") {
    return value;
  }
  if (value === undefined) {
    return "undefined";
  }
  if (Array.isArray(value)) {
    return value.map(text).join(",");
  }
  return JSON.stringify(value);
}

export function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export type Verdict = { readonly ok: string } | { readonly fails: readonly string[] };

// a result as the page handed it back (its sha256 beside it), checked against the spec it was read by: its digest its
// own, given the spec's argument and run by this reader, on the spec's path in a window of its width, every probe or
// token read, nothing of the account in it
export function verify(name: string, spec: Spec, file: Readonly<Record<string, unknown>>): Verdict {
  const { sha256, ...result } = file;
  const same = (a: unknown, b: unknown): boolean => JSON.stringify(a) === JSON.stringify(b);
  const tokens = "tokens" in spec;
  const kind = tokens ? "tokens" : "probes";
  const read = result[kind];
  const fails: string[] = [];
  if (!same(digest(canonical(result)), sha256)) {
    fails.push("the result is not what the page handed back (its digest differs)");
  }
  if (!same(result["probesDigest"], digest(canonical(specGiven(spec))))) {
    fails.push(`the page was given other ${kind} than pages.ts's ${name}`);
  }
  if (!same(result["readerDigest"], digest(tokens ? tokensReader : probeReader))) {
    fails.push(`the page ran another reader than ${tokens ? "tokens.js" : "reader.js"}`);
  }
  if (!/^chrome \d+\.\d+\.\d+\.\d+ on [a-z0-9]+$/.test(text(result["browser"]))) {
    fails.push(
      `browser ${text(result["browser"])} is not "chrome <full version> on <os>": run the reader as it is now`,
    );
  }
  if (text(result["path"]) !== spec.path) {
    fails.push(`read on ${text(result["path"])}, not ${spec.path}`);
  }
  const entries = isObject(read) ? Object.entries(read) : [];
  if (!isObject(read)) {
    fails.push(`${kind} is not an object`);
  }
  for (const [key, value] of entries) {
    if (value === null || value === "") {
      fails.push(`${key} matched nothing`);
    }
  }
  if ("tokens" in spec) {
    for (const prefix of spec.tokens.prefixes) {
      if (!entries.some(([key]) => key.startsWith(prefix))) {
        fails.push(`no token begins ${prefix}`);
      }
    }
  }
  const window = Array.isArray(result["window"]) ? result["window"] : [];
  if (window.length === 0 || text(window[0]) !== String(spec.width)) {
    fails.push(`read in a window ${text(window)}, not pages.ts's ${name}'s ${String(spec.width)} wide`);
  }
  if (holdsIDOrAddress(text(result["path"]) + JSON.stringify(read))) {
    fails.push("it holds what may be the account's: an id or an address");
  }
  if (fails.length > 0) {
    return { fails };
  }
  return {
    ok: `ok ${name}: ${String(entries.length)} ${kind}, ${text(result["path"])}, ${text(result["browser"])}, ${window.map(text).join(" x ")}, ${text(result["date"])}`,
  };
}

// a result that passed: what a record is written from
export interface Read {
  readonly name: string;
  readonly path: string;
  readonly browser: string;
  readonly date: string;
  readonly width: number;
  readonly probes: ReadonlyMap<string, { readonly styles: ReadonlyMap<string, string>; readonly box?: Box }>;
  readonly tokens: ReadonlyMap<string, string>;
}

interface Box {
  readonly width: number;
  readonly height: number;
}

function textAt(value: unknown, at: string): string {
  if (typeof value !== "string") {
    throw new Error(`${at} is not a string`);
  }
  return value;
}

function numberAt(value: unknown, at: string): number {
  if (typeof value !== "number") {
    throw new Error(`${at} is not a number`);
  }
  return value;
}

function objectAt(value: unknown, at: string): Record<string, unknown> {
  if (!isObject(value)) {
    throw new Error(`${at} is not an object`);
  }
  return value;
}

// a result that passed verify, as a record is written from it; a value of another shape is refused, naming where
export function readOf(name: string, file: Readonly<Record<string, unknown>>): Read {
  const window = file["window"];
  if (!Array.isArray(window) || window.length !== 3) {
    throw new Error(`${name}: window is not its three values`);
  }
  const probes = new Map<string, { styles: Map<string, string>; box?: Box }>();
  for (const [probe, value] of Object.entries(isObject(file["probes"]) ? file["probes"] : {})) {
    const at = `${name}: ${probe}`;
    const fields = objectAt(value, at);
    const styles = new Map(
      Object.entries(objectAt(fields["styles"], `${at}: styles`)).map(([property, v]) => [
        property,
        textAt(v, `${at}: ${property}`),
      ]),
    );
    const box = fields["box"];
    if (box === undefined) {
      probes.set(probe, { styles });
    } else {
      const { width, height } = objectAt(box, `${at}: box`);
      probes.set(probe, {
        styles,
        box: { width: numberAt(width, `${at}: box's width`), height: numberAt(height, `${at}: box's height`) },
      });
    }
  }
  const tokens = new Map(
    Object.entries(isObject(file["tokens"]) ? file["tokens"] : {}).map(([token, value]) => [
      token,
      textAt(value, `${name}: ${token}`),
    ]),
  );
  return {
    name,
    path: textAt(file["path"], `${name}: path`),
    browser: textAt(file["browser"], `${name}: browser`),
    date: textAt(file["date"], `${name}: date`),
    width: numberAt(window[0], `${name}: window's width`),
    probes,
    tokens,
  };
}

// a page's name as the identifier a look imports it by: testflight-narrow is testflightNarrow
export function ident(name: string): string {
  return name.replace(/-(\w)/g, (_, letter: string) => letter.toUpperCase());
}

function styles(indent: string, list: ReadonlyMap<string, string>): string {
  const lines = [...list].map(
    ([property, value]) => `${indent}  ${JSON.stringify(property)}: ${JSON.stringify(value)},`,
  );
  return ["{", ...lines, `${indent}}`].join("\n");
}

// records/<page>.ts: the probes a look table or a sweep reads, before prettier; a probe read that the result lacks is
// refused
export function pageRecord(read: Read, probes: ReadonlySet<string>): string {
  const lines = [
    `// Written by node reference/asc/probe.ts from App Store Connect's ${read.name} page: the probes a look table or a sweep reads.`,
    'import type { AscPage } from "../../../test/harness/record.ts";',
    "",
    `export const ${ident(read.name)} = {`,
    `  file: ${JSON.stringify(`reference/asc/records/${read.name}.ts`)},`,
    `  name: ${JSON.stringify(read.name)},`,
    `  path: ${JSON.stringify(read.path)},`,
    `  browser: ${JSON.stringify(read.browser)},`,
    `  date: ${JSON.stringify(read.date)},`,
    `  width: ${String(read.width)},`,
    "  probes: {",
  ];
  for (const name of [...probes].sort()) {
    const probe = read.probes.get(name);
    if (probe === undefined) {
      throw new Error(`asc(${ident(read.name)}, "${name}"): the ${read.name} page's result has no such probe`);
    }
    lines.push(`    ${JSON.stringify(name)}: {`, `      styles: ${styles("      ", probe.styles)},`);
    if (probe.box !== undefined) {
      lines.push(`      box: { width: ${String(probe.box.width)}, height: ${String(probe.box.height)} },`);
    }
    lines.push("    },");
  }
  lines.push("  },", "} as const satisfies AscPage;", "");
  return lines.join("\n");
}

// records/tokens.ts: the toolkit's tokens a reader names (a string literal, a token's name its own without --tb-),
// or whose name a literal ending in "-" starts, in the result's order; undefined where a reader names none
export function tokensRecord(read: Read, literals: ReadonlySet<string>): string | undefined {
  const prefixes = [...literals].filter((literal) => literal.endsWith("-"));
  const named = [...read.tokens]
    .map(([token, value]) => [token.replace(/^--tb-/, ""), value] as const)
    .filter(([token]) => literals.has(token) || prefixes.some((prefix) => token.startsWith(prefix)));
  if (named.length === 0) {
    return undefined;
  }
  return [
    "// Written by node reference/asc/probe.ts from App Store Connect's toolkit: the tokens a look table or a sweep names.",
    'import type { AscTokens } from "../../../test/harness/record.ts";',
    "",
    "export const tokens = {",
    '  file: "reference/asc/records/tokens.ts",',
    `  browser: ${JSON.stringify(read.browser)},`,
    `  date: ${JSON.stringify(read.date)},`,
    "  tokens: {",
    ...named.map(([token, value]) => `    ${JSON.stringify(token)}: ${JSON.stringify(value)},`),
    "  },",
    "} as const satisfies AscTokens;",
    "",
  ].join("\n");
}

// what the page handed back judged, and the record its readers read made of it where it passes: the lines to print
// (the verdict, or that nothing is to be written) and the record's path in dir and text, where a reader reads it
export function recordOf(
  name: string,
  spec: Spec,
  file: unknown,
  reads: Reads,
  dir: string,
): {
  readonly pass: boolean;
  readonly lines: string[];
  readonly record?: { readonly path: string; readonly text: string };
} {
  if (!isObject(file)) {
    throw new Error(`${name}: what the page handed back is no object`);
  }
  const verdict = verify(name, spec, file);
  if ("fails" in verdict) {
    return { pass: false, lines: verdict.fails.map((fail) => `FAIL ${name}: ${fail}`) };
  }
  const read = readOf(name, file);
  const probes = reads.asc.get(ident(name));
  const text = "tokens" in spec ? tokensRecord(read, reads.tokens) : probes && pageRecord(read, probes);
  if (text === undefined) {
    return { pass: true, lines: [verdict.ok, `${name}: no look table or sweep reads it: nothing written`] };
  }
  return {
    pass: true,
    lines: [verdict.ok],
    record: { path: join(dir, `${"tokens" in spec ? "tokens" : name}.ts`), text },
  };
}

// recordOf's record written, where there is one: its lines (the verdict, what was written or that nothing was) and
// whether it passed
export async function save(
  name: string,
  spec: Spec,
  file: unknown,
  reads: Reads,
  dir: string,
): Promise<{ pass: boolean; lines: string[] }> {
  const { pass, lines, record } = recordOf(name, spec, file, reads, dir);
  if (record === undefined) {
    return { pass, lines };
  }
  await writeRecord(record.path, record.text);
  return { pass, lines: [...lines, `${name}: wrote ${record.path}`] };
}
