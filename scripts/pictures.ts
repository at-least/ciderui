// npm run pictures [-- <base>]: every example's picture at apple.com's widths at the base commit (origin/main, what a
// push changes, where none is named) and at HEAD, each side's dist/, fonts/ and components/ as its commit holds them
// (the working tree's are not read; the spec and the harness that draw both sides are the working tree's), compared
// pixel for pixel in Playwright's image (test/pictures/), and the pictures changed held to HEAD's Pictures-changed:
// lines, which name what the push changes (decision 102). Run at integration, before a push that changes CSS or
// examples. Each changed picture's before, after and diff are written to a directory of the run's own, named last.
import { spawnSync } from "node:child_process";
import { mkdirSync, readdirSync, readFileSync, rmSync } from "node:fs";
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
    "changed" in value &&
    Array.isArray(value.changed) &&
    "base" in value &&
    typeof value.base === "number" &&
    "head" in value &&
    typeof value.head === "number"
  );
}

function main(base: string): number {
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
    // the commits compared, as base names a branch that moves on with each push
    const commit = (rev: string): string => run("git", ["rev-parse", "--short", rev]).toString().trim();
    const baseCommit = commit(base);
    const headCommit = commit("HEAD");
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
      return 1;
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
    const compared = read.flatMap((one) => one.compared);
    const taken = {
      base: read.reduce((sum, one) => sum + one.base, 0),
      head: read.reduce((sum, one) => sum + one.head, 0),
    };
    // the control: a run that compared nothing, or less than every example at every width, judges nothing
    for (const side of sides) {
      const want = (examples[side] ?? 0) * widths.length;
      if (want === 0 || taken[side] !== want) {
        console.error(`pictures: ${side} took ${String(taken[side])} pictures, want ${String(want)}`);
        return 1;
      }
    }
    const changed = new Set(read.flatMap((one) => one.changed));
    const message = run("git", ["log", "-1", "--format=%B", "HEAD"]).toString();
    const wrong = verdict(changed, message);
    console.log(
      `pictures: ${String(compared.length)} compared between ${base} (${baseCommit}) and HEAD (${headCommit}), ${String(changed.size)} changed${changed.size > 0 ? `: ${[...changed].toSorted().join(", ")}` : ""}`,
    );
    if (wrong !== "") {
      console.error(`pictures: HEAD's message: ${wrong}`);
    }
    if (changed.size > 0) {
      console.log(`pictures: before, after and diff of each changed picture are under ${join(out, "changed")}`);
    }
    return wrong === "" ? 0 : 1;
  } finally {
    rmSync(trees, { recursive: true, force: true });
    spawnSync("docker", ["exec", container, "rm", "-rf", inContainer]);
  }
}

if (import.meta.main) {
  process.exit(main(process.argv[2] ?? "origin/main"));
}
