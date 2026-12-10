// npm run safari -- [--ios] [<part>...]: the parts' look tables in real Safari on this Mac's host, at integration
// (decision 66); --ios in Safari on the iOS simulator's iPhone, a device of this checkout's own. The screen must be
// unlocked and shown: a locked screen's Safari draws no frame and takes no input.
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { basename, join } from "node:path";
import { buildDist } from "./dist.ts";
import { root } from "../test/harness/page.ts";
import { lookFiles, runSafari, screenLocked } from "../test/safari/safari.ts";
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

export interface SimDevice {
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

export interface Simctl {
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

// this checkout's device, created if it is not there, booted, light, Safari's remote automation on
function device(): string {
  const name = deviceName(root);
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

const appearance = 'tell application "System Events" to tell appearance preferences to';

// the Mac's appearance, dark or light: the console follows it (decision 35), and a case reads a light page, as
// Playwright's are, so a run sets it light and gives it back after
function darkMode(): boolean {
  return run("osascript", ["-e", `${appearance} get dark mode`]).trim() === "true";
}

function setDarkMode(dark: boolean): void {
  run("osascript", ["-e", `${appearance} set dark mode to ${String(dark)}`]);
}

// one Safari WebDriver session at a time on the Mac, and one run setting its appearance: the lock internal/probe's
// Safari probes take (a directory, its owner file naming the holder), as a session quits a Safari another runs; a lock
// left by a run cut off is removed by hand, as the probes' is
export const safariLock = "/tmp/ciderui-safari.lock";

export function lockSafari(dir: string, owner: string): () => void {
  try {
    mkdirSync(dir);
  } catch (error) {
    if (!(error instanceof Error && "code" in error && error.code === "EEXIST")) {
      throw error;
    }
    let holder = "its owner file unreadable";
    try {
      holder = readFileSync(join(dir, "owner"), "utf8").trim();
    } catch {
      // the holder is named where its file reads
    }
    throw new Error(
      `safari: ${dir} is held by another Safari run (${holder}); a lock left by a run cut off is removed with rm -r ${dir}`,
      { cause: error },
    );
  }
  writeFileSync(join(dir, "owner"), owner);
  return () => {
    rmSync(dir, { recursive: true, force: true });
  };
}

function report(target: Target, tally: Tally): void {
  for (const line of tally.failures) {
    console.log(line);
  }
  for (const [reason, count] of [...tally.skips].sort(([, a], [, b]) => b - a)) {
    console.log(`safari: ${String(count)} not read: ${reason}`);
  }
  const skipped = [...tally.skips.values()].reduce((a, b) => a + b, 0);
  console.log(
    `safari ${target}: ${String(tally.passed)} passed, ${String(tally.failed)} failed, ${String(skipped)} skipped`,
  );
}

if (import.meta.main) {
  const args = process.argv.slice(2);
  const target: Target = args.includes("--ios") ? "ios" : "mac";
  const parts = args.filter((arg) => arg !== "--ios");
  if (screenLocked(run("ioreg", ["-n", "Root", "-d1", "-a"]))) {
    console.error(
      "safari: the screen is locked: Safari draws no frame and takes no input until it is unlocked and shown",
    );
    process.exit(1);
  }
  const files = lookFiles(parts);
  buildDist();
  const unlock = lockSafari(safariLock, `npm run safari in ${root}, pid ${String(process.pid)}`);
  const dark = target === "mac" && darkMode();
  // the Mac's appearance and the lock given back however the run ends: done, failed, or stopped by a signal
  const giveBack = (): void => {
    if (dark) {
      setDarkMode(true);
    }
    unlock();
  };
  for (const signal of ["SIGINT", "SIGTERM"] as const) {
    process.once(signal, () => {
      giveBack();
      process.exit(1);
    });
  }
  let tally: Tally;
  try {
    if (dark) {
      setDarkMode(false);
    }
    tally = await runSafari(target === "mac" ? { target } : { target, device: device() }, files);
  } finally {
    giveBack();
  }
  report(target, tally);
  process.exit(tally.failed === 0 ? 0 : 1);
}
