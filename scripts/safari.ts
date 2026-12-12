// npm run safari -- [--mac | --ios] [<part>...]: the parts' look tables in real Safari on this Mac's host, then in
// Safari on the iOS simulator's iPhone, a device of this checkout's own, at integration (decision 66); --mac or --ios
// reads one alone. The screen must be unlocked and shown: a locked screen's Safari draws no frame and takes no input.
import { spawn, spawnSync } from "node:child_process";
import { existsSync, rmSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { basename, join } from "node:path";
import { runDist } from "./dist.ts";
import { refuseStale } from "../test/harness/built.ts";
import { root } from "../test/harness/parts.ts";
import type { PlannedLook } from "../test/harness/plan.ts";
import { tables } from "../test/harness/tables.ts";
import type { Parts } from "../test/harness/tables.ts";
import { runSafari, screenLocked, skipLines } from "../test/safari/safari.ts";
import type { Tally, Target } from "../test/safari/safari.ts";

// the simulator's device of this checkout, <project>-<checkout folder>: a device another checkout boots or erases
// would be taken from under a run
export function deviceName(checkout: string): string {
  return `ciderui-${basename(checkout)}`;
}

// an iPhone that lays out 390px wide, apple.com's phone width
const deviceType = "com.apple.CoreSimulator.SimDeviceType.iPhone-17e";

function run(command: string, args: readonly string[]): string {
  const result = spawnSync(command, args, { encoding: "utf8" });
  if (result.status !== 0) {
    throw new Error(`safari: ${command} ${args.join(" ")} failed: ${result.stderr.trim()}`);
  }
  return result.stdout;
}

interface SimDevice {
  readonly name: string;
  readonly udid: string;
  readonly state: string;
  readonly isAvailable: boolean;
}

export interface SimRuntime {
  readonly identifier: string;
  readonly platform: string;
  readonly version: string;
  readonly isAvailable: boolean;
}

interface Simctl {
  // each runtime's devices, by the runtime's identifier
  readonly devices: ReadonlyMap<string, readonly SimDevice[]>;
  readonly runtimes: readonly SimRuntime[];
}

function field(value: unknown, key: string): unknown {
  if (typeof value !== "object" || value === null) {
    return undefined;
  }
  const read: unknown = Reflect.get(value, key);
  return read;
}

function text(value: unknown, key: string): string {
  const read = field(value, key);
  if (typeof read !== "string") {
    throw new Error(`safari: xcrun simctl list --json wrote no ${key} where a device or a runtime has one`);
  }
  return read;
}

// xcrun simctl list --json devices runtimes, each device and runtime read field by field
export function parseSimctl(json: unknown): Simctl {
  const devices = field(json, "devices");
  const runtimes = field(json, "runtimes");
  if (typeof devices !== "object" || devices === null || !Array.isArray(runtimes)) {
    throw new Error("safari: xcrun simctl list --json wrote no devices and runtimes");
  }
  const lists: [string, unknown][] = Object.entries(devices);
  const listed: unknown[] = runtimes;
  return {
    devices: new Map(
      lists.map(([runtime, list]) => [
        runtime,
        items(list).map((one): SimDevice => ({
          name: text(one, "name"),
          udid: text(one, "udid"),
          state: text(one, "state"),
          isAvailable: field(one, "isAvailable") === true,
        })),
      ]),
    ),
    runtimes: listed.map((one): SimRuntime => ({
      identifier: text(one, "identifier"),
      platform: text(one, "platform"),
      version: text(one, "version"),
      isAvailable: field(one, "isAvailable") === true,
    })),
  };
}

function items(list: unknown): unknown[] {
  return Array.isArray(list) ? list : [];
}

function newer(a: SimRuntime, b: SimRuntime): number {
  return b.version.localeCompare(a.version, "en", { numeric: true });
}

// the device of the name on the newest iOS runtime installed that has one, or the runtime to create it on: a device of
// a runtime removed is not available, and the newest runtime's is taken before an older one's
export function chooseDevice(
  listed: Simctl,
  name: string,
): { readonly device: SimDevice } | { readonly create: string } {
  const runtimes = listed.runtimes.filter((one) => one.platform === "iOS" && one.isAvailable).toSorted(newer);
  for (const runtime of runtimes) {
    const device = listed.devices.get(runtime.identifier)?.find((one) => one.name === name && one.isAvailable);
    if (device !== undefined) {
      return { device };
    }
  }
  const newest = runtimes[0];
  if (newest === undefined) {
    throw new Error("safari: no iOS simulator runtime is installed (Xcode's Settings, Components)");
  }
  return { create: newest.identifier };
}

// the checkout's device, created if it is not there, booted, light, Safari's remote automation on; its UDID
export function bootDevice(checkout: string): string {
  const name = deviceName(checkout);
  const listed: unknown = JSON.parse(run("xcrun", ["simctl", "list", "--json", "devices", "runtimes"]));
  const chosen = chooseDevice(parseSimctl(listed), name);
  const udid =
    "device" in chosen
      ? chosen.device.udid
      : run("xcrun", ["simctl", "create", name, deviceType, chosen.create]).trim();
  if (!("device" in chosen) || chosen.device.state !== "Booted") {
    run("xcrun", ["simctl", "boot", udid]);
  }
  // the console follows the system's appearance (decision 35); a case reads a light page, as Playwright's are
  run("xcrun", ["simctl", "ui", udid, "appearance", "light"]);
  const automation = ["com.apple.mobilesafari", "RemoteAutomationEnabled", "-bool", "true"];
  run("xcrun", ["simctl", "spawn", udid, "defaults", "write", ...automation]);
  return udid;
}

const appearanceScript = 'tell application "System Events" to tell appearance preferences to';

// the Mac's appearance, dark or not: the console follows it (decision 35), and a case reads a light page, as
// Playwright's are
export interface Appearance {
  dark(): boolean;
  setDark(dark: boolean): void;
}

const macAppearance: Appearance = {
  dark: () => run("osascript", ["-e", `${appearanceScript} get dark mode`]).trim() === "true",
  setDark: (dark) => {
    run("osascript", ["-e", `${appearanceScript} set dark mode to ${String(dark)}`]);
  },
};

// written while a run holds a dark Mac light, removed once it gives the dark back: a run killed before it could
// (SIGKILL, a crash of node itself) leaves it, and the next run gives the dark back first. One per Mac, as the
// appearance is
const appearanceMarker = join(homedir(), "Library", "Caches", "ciderui-safari-dark-mode");

// gives back the dark a run cut off left light, if a marker says one did; true where it did
export function restoreLeft(marker: string, appearance: Appearance): boolean {
  if (!existsSync(marker)) {
    return false;
  }
  appearance.setDark(true);
  rmSync(marker);
  return true;
}

// the appearance light while work runs, a marker naming owner left while it is held; the returned function gives the
// dark back, which the caller calls however the work ends: done, thrown, or a signal
export function holdLight(marker: string, appearance: Appearance, owner: string): () => void {
  if (!appearance.dark()) {
    return () => undefined;
  }
  writeFileSync(marker, `${owner}\n`);
  appearance.setDark(false);
  return () => {
    restoreLeft(marker, appearance);
  };
}

// one run on the Mac's screen at a time: the lock every project's macOS UI tests take (the mini's xcodebuild, by
// /usr/bin/lockf, which is flock(2)) and reference/tracking/probe.ts's Safari runs, as XCUITest clicks the one screen,
// a run switches the Mac's appearance and a Safari session quits a Safari another runs
export const screenLockPath = join(homedir(), "Library", "Caches", "macos-ui-tests.lock");

// holds the lock at path until the returned release, saying so through waiting while another holds it. A child lockf
// holds it until this process's pipe to it closes, so the lock is released however this process ends, a SIGKILL too;
// in a process group of its own, so a ^C does not end it before this run's handler has given the appearance back,
// which another run would find half switched
export async function holdLock(path: string, waiting: (line: string) => void): Promise<() => Promise<void>> {
  if (spawnSync("/usr/bin/lockf", ["-k", "-t", "0", path, "/usr/bin/true"]).status !== 0) {
    waiting(`safari: waiting for another run on this Mac's screen to finish (${path}: macOS UI tests share it)`);
  }
  const holder = spawn("/usr/bin/lockf", ["-k", path, "/bin/sh", "-c", "echo held; exec cat >/dev/null"], {
    detached: true,
    stdio: ["pipe", "pipe", "inherit"],
  });
  const exited = new Promise<void>((resolve) => {
    holder.once("exit", () => {
      resolve();
    });
  });
  await new Promise<void>((resolve, reject) => {
    holder.stdout.once("data", () => {
      resolve();
    });
    holder.once("error", reject);
    holder.once("exit", (code) => {
      reject(new Error(`safari: lockf ${path} exited ${String(code)} before it held the lock`));
    });
  });
  return async () => {
    holder.stdin.end();
    await exited;
  };
}

interface Screen {
  readonly lock: string;
  readonly marker: string;
  readonly appearance: Appearance;
  // the Mac's appearance while the work runs: held light (the Mac's Safari run), or as it is (the iPhone's)
  readonly held: "light" | "as it is";
  readonly owner: string;
}

// SIGINT and SIGTERM: a run stopped by either gives the screen back and exits 1
export const stopSignals: readonly NodeJS.Signals[] = ["SIGINT", "SIGTERM"];

// work run holding the screen's lock and the appearance as screen.held says, a dark Mac a run killed outright left
// light given back first; the appearance given back and the lock released however it ends: done, thrown, or one of
// exitOn's signals, on which the process exits 1
export async function onScreen<T>(
  screen: Screen,
  exitOn: readonly NodeJS.Signals[],
  work: () => Promise<T>,
): Promise<T> {
  const release = await holdLock(screen.lock, (line) => {
    console.error(line);
  });
  let giveBack = (): void => undefined;
  // exiting closes the pipe to the lock's holder, which releases it
  const stop = (): void => {
    giveBack();
    process.exit(1);
  };
  for (const signal of exitOn) {
    process.once(signal, stop);
  }
  try {
    restoreLeft(screen.marker, screen.appearance);
    if (screen.held === "light") {
      giveBack = holdLight(screen.marker, screen.appearance, screen.owner);
    }
    return await work();
  } finally {
    giveBack();
    for (const signal of exitOn) {
      process.off(signal, stop);
    }
    await release();
  }
}

function report(target: Target, tally: Tally, seconds: number): void {
  for (const line of tally.failures) {
    console.log(line);
  }
  for (const line of skipLines(tally.skips)) {
    console.log(line);
  }
  const skipped = [...tally.skips.values()].reduce((a, b) => a + b, 0);
  console.log(
    `safari ${target}: ${String(tally.passed)} passed, ${String(tally.failed)} failed, ${String(skipped)} skipped in ${seconds.toFixed(0)}s`,
  );
}

// this Mac's screen, as a run on it holds it: owner names the run in the marker a dark Mac held light leaves
export function macScreen(owner: string, held: Screen["held"]): Screen {
  return { lock: screenLockPath, marker: appearanceMarker, appearance: macAppearance, held, owner };
}

// whether this Mac's screen is locked, where Safari draws no frame and takes no input
export function macScreenLocked(): boolean {
  return screenLocked(run("ioreg", ["-n", "Root", "-d1", "-a"]));
}

export const lockedScreen =
  "the screen is locked: Safari draws no frame and takes no input until it is unlocked and shown";

interface Arguments {
  readonly targets: readonly Target[];
  readonly parts: Parts;
}

// the command's arguments: the Mac and then the iPhone, or the one --mac or --ios names, and the parts named
export function parseArguments(args: readonly string[]): Arguments {
  const flags = args.filter((arg) => arg.startsWith("-"));
  const unknown = flags.filter((flag) => flag !== "--mac" && flag !== "--ios");
  if (unknown.length > 0) {
    throw new Error(`safari: no option ${unknown.join(", ")}: write --mac, --ios or neither (both, the Mac first)`);
  }
  if (flags.includes("--mac") && flags.includes("--ios")) {
    throw new Error("safari: --mac and --ios together: write neither to read both");
  }
  const targets: Target[] = flags.includes("--mac") ? ["mac"] : flags.includes("--ios") ? ["ios"] : ["mac", "ios"];
  const [first, ...rest] = args.filter((arg) => !arg.startsWith("-"));
  return { targets, parts: first === undefined ? "every part" : [first, ...rest] };
}

// a target's run; false where a case failed or the screen was locked
async function runTarget(target: Target, looks: readonly PlannedLook[]): Promise<boolean> {
  const started = Date.now();
  const screen = macScreen(
    `npm run safari in ${root}, pid ${String(process.pid)}`,
    target === "mac" ? "light" : "as it is",
  );
  const tally = await onScreen(screen, stopSignals, async () =>
    macScreenLocked()
      ? undefined
      : runSafari(target === "mac" ? { target } : { target, device: bootDevice(root) }, looks),
  );
  if (tally === undefined) {
    console.error(`safari: ${lockedScreen}`);
    return false;
  }
  report(target, tally, (Date.now() - started) / 1000);
  return tally.failed === 0;
}

if (import.meta.main) {
  try {
    const { targets, parts } = parseArguments(process.argv.slice(2));
    const looks = await tables(parts).catch((error: unknown) => {
      throw new Error(`safari: ${error instanceof Error ? error.message : String(error)}`, { cause: error });
    });
    runDist();
    refuseStale();
    let passed = true;
    for (const target of targets) {
      passed = (await runTarget(target, looks)) && passed;
    }
    process.exit(passed ? 0 : 1);
  } catch (error) {
    console.error(error instanceof Error ? error.message : String(error));
    process.exit(1);
  }
}
