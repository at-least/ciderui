// npm run pw -- [playwright test's arguments]: the looks and sweeps in Playwright's image, in a container kept running
// for this checkout (its tree mounted read-only), so a run after the first starts in a second, on the stylesheets the
// tree's CSS makes (dist.ts, run first) and the Zola theme's test site as the tree builds it (test/zola/site.ts, built
// on the host with the pinned Zola). A run's output (a failure's trace) goes to a directory of its own under the
// container's /tmp, named on the last line.
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { join } from "node:path";
import { buildTestSite } from "../test/zola/site.ts";
import { buildDist } from "./dist.ts";

// the official image at @playwright/test's version (package.json), pinned by digest: its browsers and fonts the same
// on every machine
export const image =
  "mcr.microsoft.com/playwright:v1.62.1-noble@sha256:dcc5531e97840b9b5e794f2814476b21571c5124a3fca2267d73041f56e7580e";

export const root = join(import.meta.dirname, "..");
export const workdir = "/src/ciderui";
export const container = `ciderui-pw-${createHash("sha256").update(root).digest("hex").slice(0, 12)}`;

function docker(args: readonly string[]): { status: number; stdout: string } {
  const result = spawnSync("docker", args, { encoding: "utf8", stdio: ["ignore", "pipe", "inherit"] });
  return { status: result.status ?? 1, stdout: result.stdout.trim() };
}

// the container of this checkout, started on the pinned image if none runs or it runs another
export function ensureContainer(): void {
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

// runs playwright test with args in the container, CIDERUI_FIREFOX passed through; its output streams through, and its
// status is the run's
export async function playwright(args: readonly string[]): Promise<number> {
  buildDist();
  await buildTestSite();
  ensureContainer();
  const runDir = `/tmp/ciderui-run-${new Date().toISOString().replaceAll(/[:.]/g, "-")}`;
  const env = { CIDERUI_FIREFOX: process.env["CIDERUI_FIREFOX"] ?? "", CIDERUI_RUN_DIR: runDir };
  const envArgs = Object.entries(env).flatMap(([key, value]) => ["--env", `${key}=${value}`]);
  const result = spawnSync("docker", ["exec", ...envArgs, container, "npx", "playwright", "test", ...args], {
    stdio: "inherit",
  });
  const status = result.status ?? 1;
  // what a trace in runDir was made from, so it is read without rerunning
  const head = spawnSync("git", ["rev-parse", "HEAD"], { cwd: root, encoding: "utf8" }).stdout.trim();
  const changed = spawnSync("git", ["status", "--porcelain"], { cwd: root, encoding: "utf8" }).stdout.trim() !== "";
  const record = { args, head, changed, firefox: env.CIDERUI_FIREFOX === "1", status };
  spawnSync("docker", ["exec", "-i", container, "sh", "-c", `mkdir -p ${runDir} && cat > ${runDir}/run.json`], {
    input: JSON.stringify(record, null, 1) + "\n",
  });
  console.log(`pw: the run's output is ${container}:${runDir}, its arguments and commit in run.json`);
  return status;
}

if (import.meta.main) {
  try {
    process.exit(await playwright(process.argv.slice(2)));
  } catch (error) {
    console.error(error instanceof Error ? error.message : String(error));
    process.exit(1);
  }
}
