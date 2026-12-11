// npm run pictures [-- <base>]: every example's picture at apple.com's widths at the base commit (origin/main, what a
// push changes, where none is named) and at HEAD, each side's dist/, fonts/ and components/ as its commit holds them
// (the working tree's are not read; the spec and the harness that draw both sides are the working tree's), compared
// pixel for pixel in Playwright's image (test/pictures/), and the pictures changed held to HEAD's Pictures-changed:
// lines, which name what the push changes (decision 102). Run at integration, before a push that changes CSS or
// examples. Each changed picture's before, after and diff are written to a directory of the run's own, named last.
// The result is kept under the two sides' tree ids, so a run after only HEAD's message was amended compares nothing
// again and checks the message alone (the spec and the harness are the working tree's: a change to them alone is not
// a new key).
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, relative } from "node:path";
import { everyExample } from "../test/harness/parts.ts";
import { sides, verdict } from "../test/pictures/verdict.ts";
import { widths } from "../test/harness/want.ts";
import { container, ensureContainer, root, workdir } from "./pw.ts";

function run(command: string, args: readonly string[], input?: Buffer): Buffer {
  const result = spawnSync(command, args, { cwd: root, input, maxBuffer: 1024 * 1024 * 1024 });
  if (result.status !== 0) {
    throw new Error(`pictures: ${command} ${args.join(" ")}: ${result.stderr.toString()}`);
  }
  return result.stdout;
}

interface Manifest {
  readonly compared: readonly string[];
  readonly changed: readonly string[];
  readonly base: number;
  readonly head: number;
}

function isManifest(value: unknown): value is Manifest {
  return (
    typeof value === "object" &&
    value !== null &&
    "compared" in value &&
    Array.isArray(value.compared) &&
    value.compared.every((one) => typeof one === "string") &&
    "changed" in value &&
    Array.isArray(value.changed) &&
    value.changed.every((one) => typeof one === "string") &&
    "base" in value &&
    typeof value.base === "number" &&
    "head" in value &&
    typeof value.head === "number"
  );
}

// a comparison's result, kept under the base's and HEAD's tree ids: a run after only HEAD's message was amended reads it
// and checks the message alone
interface Kept {
  readonly compared: number;
  readonly changed: readonly string[];
  // the directory of each changed picture's before, after and diff
  readonly out: string;
}

function isKept(value: unknown): value is Kept {
  return (
    typeof value === "object" &&
    value !== null &&
    "compared" in value &&
    typeof value.compared === "number" &&
    "changed" in value &&
    Array.isArray(value.changed) &&
    value.changed.every((one) => typeof one === "string") &&
    "out" in value &&
    typeof value.out === "string"
  );
}

// outside the trees' cache, which each run empties
const keptDir = join(root, "node_modules", ".cache", "ciderui-pictures-kept");

const git = (args: readonly string[]): string => run("git", args).toString().trim();

// every example at every width at both sides, compared in Playwright's image; undefined where the run or a control
// failed, said on stderr
function compare(base: string): Kept | undefined {
  const stamp = new Date().toISOString().replaceAll(/[:.]/g, "-");
  // under the checkout, which the container reads
  const cache = join(root, "node_modules", ".cache", "ciderui-pictures");
  // a run cut off before its cleanup left its trees: no run is using them now but this one
  rmSync(cache, { recursive: true, force: true });
  const trees = join(cache, stamp);
  const out = join(tmpdir(), `ciderui-pictures-${stamp}`);
  const inContainer = `/tmp/ciderui-pictures-${stamp}`;
  try {
    for (const [side, rev] of [
      ["base", base],
      ["head", "HEAD"],
    ] as const) {
      mkdirSync(join(trees, side), { recursive: true });
      run("tar", ["-x", "-C", join(trees, side)], run("git", ["archive", rev, "dist", "fonts", "components"]));
    }
    const examples = Object.fromEntries(sides.map((side) => [side, everyExample(join(trees, side)).length]));
    ensureContainer();
    const status = spawnSync(
      "docker",
      [
        "exec",
        "--env",
        `CIDERUI_PICTURES=${workdir}/${relative(root, trees)}`,
        "--env",
        `CIDERUI_PICTURES_OUT=${inContainer}`,
        "--env",
        `CIDERUI_RUN_DIR=${inContainer}/run`,
        container,
        "npx",
        "playwright",
        "test",
        "test/pictures/pictures.spec.ts",
        "--project=chromium",
      ],
      { stdio: "inherit" },
    ).status;
    if (status !== 0) {
      const copied = spawnSync("docker", ["cp", `${container}:${inContainer}`, out]).status === 0;
      console.error(`pictures: the run failed${copied ? `; its output is ${out}` : ", writing nothing"}`);
      return undefined;
    }
    run("docker", ["cp", `${container}:${inContainer}`, out]);
    const read = readdirSync(join(out, "manifest")).map((file) => {
      const manifest: unknown = JSON.parse(readFileSync(join(out, "manifest", file), "utf8"));
      if (!isManifest(manifest)) {
        throw new Error(
          `pictures: ${join(out, "manifest", file)} is no manifest test/pictures/pictures.spec.ts writes`,
        );
      }
      return manifest;
    });
    const taken = {
      base: read.reduce((sum, one) => sum + one.base, 0),
      head: read.reduce((sum, one) => sum + one.head, 0),
    };
    // the control: a run that compared nothing, or less than every example at every width, judges nothing
    for (const side of sides) {
      const want = (examples[side] ?? 0) * widths.length;
      if (want === 0 || taken[side] !== want) {
        console.error(`pictures: ${side} took ${String(taken[side])} pictures, want ${String(want)}`);
        return undefined;
      }
    }
    return {
      compared: read.reduce((sum, one) => sum + one.compared.length, 0),
      changed: [...new Set(read.flatMap((one) => one.changed))].toSorted(),
      out: join(out, "changed"),
    };
  } finally {
    rmSync(trees, { recursive: true, force: true });
    spawnSync("docker", ["exec", container, "rm", "-rf", inContainer]);
  }
}

function main(base: string): number {
  // the commits compared, as base names a branch that moves on with each push
  const baseCommit = git(["rev-parse", "--short", base]);
  const headCommit = git(["rev-parse", "--short", "HEAD"]);
  const keptPath = join(keptDir, `${git(["rev-parse", `${base}^{tree}`])}-${git(["rev-parse", "HEAD^{tree}"])}.json`);
  const before: unknown = existsSync(keptPath) ? JSON.parse(readFileSync(keptPath, "utf8")) : undefined;
  let result = isKept(before) ? before : undefined;
  if (result === undefined) {
    result = compare(base);
    if (result === undefined) {
      return 1;
    }
    mkdirSync(keptDir, { recursive: true });
    writeFileSync(keptPath, JSON.stringify(result));
  }
  const changed = new Set(result.changed);
  console.log(
    `pictures: ${String(result.compared)} compared between ${base} (${baseCommit}) and HEAD (${headCommit}), ${String(changed.size)} changed${isKept(before) ? " (kept from a run of the same trees)" : ""}`,
  );
  const wrong = verdict(changed, git(["log", "-1", "--format=%B", "HEAD"]));
  if (wrong !== "") {
    console.error(`pictures: HEAD's message: ${wrong}`);
  }
  if (changed.size > 0) {
    console.log(`pictures: before, after and diff of each changed picture are under ${result.out}`);
  }
  return wrong === "" ? 0 : 1;
}

if (import.meta.main) {
  try {
    process.exit(main(process.argv[2] ?? "origin/main"));
  } catch (error) {
    console.error(error instanceof Error ? error.message : String(error));
    process.exit(1);
  }
}
