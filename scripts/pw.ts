// npm run pw -- [playwright test's arguments]: the looks and sweeps in Playwright's image, in a container kept running
// for this checkout (its tree mounted read-only), so a run after the first starts in a second, on the stylesheets the
// tree's CSS makes (dist.ts, run first) and the Zola theme's test site as the tree builds it (test/zola/site.ts, built
// on the host with the pinned Zola). A run's output (a failure's trace) goes to a directory of its own under the
// container's /tmp, named on the last line. The container and git are run from here alone: npm run gate and npm run
// pictures run them through this file's functions.
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { relative } from "node:path";
import { environment } from "../test/harness/environment.ts";
import { root } from "../test/harness/parts.ts";
import { buildTestSite } from "../test/zola/site.ts";
import { runDist } from "./dist.ts";

// the official image at @playwright/test's version (package.json), pinned by digest: its browsers and fonts the same
// on every machine
export const image =
  "mcr.microsoft.com/playwright:v1.62.1-noble@sha256:dcc5531e97840b9b5e794f2814476b21571c5124a3fca2267d73041f56e7580e";

const workdir = "/src/ciderui";
export const container = `ciderui-pw-${createHash("sha256").update(root).digest("hex").slice(0, 12)}`;

// a path of the checkout as the container reads it, its tree mounted at workdir
export function containerPathOf(path: string): string {
  return `${workdir}/${relative(root, path)}`;
}

// git in the checkout: its output, trimmed; a failure is refused, the message beginning with who ran it
export function git(args: readonly string[], who: string): string {
  const result = spawnSync("git", args, { cwd: root, encoding: "utf8" });
  if (result.status !== 0) {
    throw new Error(`${who}: git ${args.join(" ")}: ${result.stderr}`);
  }
  return result.stdout.trim();
}

function docker(args: readonly string[]): { status: number; stdout: string } {
  const result = spawnSync("docker", args, { encoding: "utf8", stdio: ["ignore", "pipe", "inherit"] });
  return { status: result.status ?? 1, stdout: result.stdout.trim() };
}

// the container of this checkout, started on the pinned image if none runs or it runs another
function ensureContainer(): void {
  const running = docker(["inspect", "--format", "{{.State.Running}} {{.Config.Image}}", container]);
  if (running.status === 0 && running.stdout === `true ${image}`) {
    return;
  }
  if (running.status === 0) {
    docker(["rm", "-f", container]);
  }
  const started = docker([
    "run",
    "--detach",
    "--init",
    "--ipc=host",
    "--name",
    container,
    "--volume",
    `${root}:${workdir}:ro`,
    "--workdir",
    workdir,
    image,
    "sleep",
    "infinity",
  ]);
  // another run of this checkout may have started it first
  if (started.status !== 0 && docker(["inspect", "--format", "{{.State.Running}}", container]).stdout !== "true") {
    throw new Error(`pw: docker run ${image} failed: is Docker (OrbStack) running?`);
  }
}

// playwright test with args in this checkout's container, started first where it is not running, the environment env
// set; its output streams through, and its status is the run's
export function playwrightInContainer(args: readonly string[], env: Readonly<Record<string, string>>): number {
  ensureContainer();
  const envArgs = Object.entries(env).flatMap(([key, value]) => ["--env", `${key}=${value}`]);
  const result = spawnSync("docker", ["exec", ...envArgs, container, "npx", "playwright", "test", ...args], {
    stdio: "inherit",
  });
  return result.status ?? 1;
}

// the container's path copied to the host's; docker's error, or undefined where it copied
export function copyFromContainer(path: string, to: string): string | undefined {
  const result = spawnSync("docker", ["cp", `${container}:${path}`, to], { encoding: "utf8" });
  return result.status === 0 ? undefined : result.stderr;
}

// the container's path removed, whatever it holds; a path not there is none
export function removeInContainer(path: string): void {
  spawnSync("docker", ["exec", container, "rm", "-rf", path]);
}

// text written to the container's file at path, its directory made first; docker's error, or undefined where it wrote
function writeInContainer(path: string, text: string): string | undefined {
  const dir = path.slice(0, path.lastIndexOf("/"));
  const result = spawnSync("docker", ["exec", "-i", container, "sh", "-c", `mkdir -p ${dir} && cat > ${path}`], {
    input: text,
    encoding: "utf8",
  });
  return result.status === 0 ? undefined : result.stderr;
}

export interface Run {
  // playwright test's arguments
  readonly args: readonly string[];
  // CIDERUI_FIREFOX's value, which playwright.config.ts refuses unless it is 1 or empty
  readonly firefox: string;
}

// a run of the stylesheets and the test site the caller built: playwright test in the container, its output in a
// directory of its own, beside run.json, what the run was made from (its arguments, the commit and whether the tree
// had changed, read before the run), so a trace there is read without rerunning; the run's status
export function playwright(run: Run): number {
  const runDir = `/tmp/ciderui-run-${new Date().toISOString().replaceAll(/[:.]/g, "-")}`;
  const head = git(["rev-parse", "HEAD"], "pw");
  const changed = git(["status", "--porcelain"], "pw") !== "";
  const status = playwrightInContainer(run.args, {
    [environment.firefox]: run.firefox,
    [environment.runDir]: runDir,
  });
  const record = { args: run.args, head, changed, firefox: run.firefox === "1", status };
  const unwritten = writeInContainer(`${runDir}/run.json`, JSON.stringify(record, null, 1) + "\n");
  console.log(
    unwritten === undefined
      ? `pw: the run's output is ${container}:${runDir}, its arguments and commit in run.json`
      : `pw: the run's output is ${container}:${runDir}; its run.json was not written: ${unwritten.trim()}`,
  );
  return status;
}

if (import.meta.main) {
  try {
    runDist();
    await buildTestSite();
    process.exit(playwright({ args: process.argv.slice(2), firefox: process.env[environment.firefox] ?? "" }));
  } catch (error) {
    console.error(error instanceof Error ? error.message : String(error));
    process.exit(1);
  }
}
