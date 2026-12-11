import assert from "node:assert/strict";
import { spawn, spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { runInNewContext } from "node:vm";
import { test } from "node:test";
import {
  chooseDevice,
  deviceName,
  holdLight,
  holdLock,
  onScreen,
  parseArguments,
  parseSimctl,
  restoreLeft,
  screenLockPath,
} from "../../scripts/safari.ts";
import type { Appearance } from "../../scripts/safari.ts";
import { call } from "../harness/driver.ts";
import { collect, kit } from "../harness/look.ts";
import { root } from "../harness/parts.ts";
import { plan } from "../harness/plan.ts";
import type { Case, PlannedCase } from "../harness/plan.ts";
import { caseSkipped, wantAtRest, lookFiles, safariCheckSkipped, screenLocked, skipLines, widthsIn } from "./safari.ts";

const dir = join(root, "components", "console", "console-table");
const want = kit("a fixture", { display: "table" });

function planned(testCase: Omit<Case, "name" | "example" | "checks">): PlannedCase {
  const [one] = plan(dir, [
    { name: "fixture", example: "table", checks: [{ target: "table", want }], ...testCase },
  ]).cases;
  if (one === undefined) {
    throw new Error("plan wrote no case");
  }
  return one;
}

test("Safari on the Mac reads a case of a mouse at every width, and the iPhone a touch case at its 390px alone", () => {
  const mouse = planned({ widths: [1200, 390] });
  const touch = planned({ widths: [1200, 390], touch: true });
  assert.equal(caseSkipped(mouse, "mac"), undefined);
  assert.deepEqual(widthsIn(mouse, "mac"), [1200, 390]);
  assert.equal(caseSkipped(touch, "mac"), "a touch screen: the iOS simulator's (npm run safari -- --ios)");
  assert.equal(caseSkipped(touch, "ios"), undefined);
  assert.deepEqual(widthsIn(touch, "ios"), [390]);
  assert.equal(
    caseSkipped(mouse, "ios"),
    "the iPhone is a touch screen: a case of a mouse and keyboard is Safari's on the Mac",
  );
  assert.equal(
    caseSkipped(planned({ widths: [1200], touch: true }), "ios"),
    "the iPhone's window is 390px wide, a width the case does not read",
  );
});

test("Safari reads no case of forced colors or reduced motion, which it cannot be given", () => {
  for (const target of ["mac", "ios"] as const) {
    assert.match(caseSkipped(planned({ forcedColors: true, touch: target === "ios" }), target) ?? "", /forced colors/);
    assert.match(
      caseSkipped(planned({ reducedMotion: true, touch: target === "ios" }), target) ?? "",
      /reduced motion/,
    );
  }
});

test("Safari skips a check read in Chromium alone, and on the iPhone a hover or a Tab", () => {
  assert.equal(safariCheckSkipped({ target: "td", chromium: "a text's box", want }, "mac"), "a text's box");
  assert.equal(safariCheckSkipped({ target: "td", state: "hover", want }, "mac"), undefined);
  assert.equal(safariCheckSkipped({ target: "td", state: "focus", want }, "mac"), undefined);
  assert.equal(safariCheckSkipped({ target: "td", state: "hover", want }, "ios"), "a hover: a finger hovers nothing");
  assert.equal(
    safariCheckSkipped({ target: "td", state: "focus", want }, "ios"),
    "a Tab: the simulator's iPhone has no keyboard",
  );
});

test("a run refuses a locked screen, read off ioreg", () => {
  assert.equal(screenLocked("<key>CGSSessionScreenIsLocked</key>\n\t\t<true/>"), true);
  assert.equal(screenLocked("<key>CGSSessionScreenIsLocked</key>\n\t\t<false/>"), false);
  assert.equal(screenLocked("<key>IOConsoleLocked</key><false/>"), false);
});

test("a run reads the parts named, every part with none, and refuses a name of no part", () => {
  assert.deepEqual(lookFiles(["console-table"]), [join(dir, "console-table.look.ts")]);
  assert.ok(lookFiles([]).length > 30);
  assert.deepEqual(lookFiles(["list"]), [join(root, "test", "zola", "list", "list.look.ts")]);
  assert.throws(() => lookFiles(["console-tabel"]), /no part console-tabel/);
});

test("the tables collected are the tables look() plans, and no Playwright test is declared", async () => {
  const looks = await collect(async () => {
    await import(join(dir, "console-table.look.ts"));
  });
  assert.deepEqual(
    looks.map((one) => one.part),
    ["console-table"],
  );
  assert.ok((looks[0]?.cases.length ?? 0) > 10);
});

test("a function is sent as its source called on its argument's JSON, which a page runs alone", () => {
  const sent = call((x: { a: string }) => `${x.a}!`, { a: "b" });
  assert.match(sent, /\)\(\{"a":"b"\}\)$/);
  assert.equal(runInNewContext(sent), "b!");
  assert.equal(runInNewContext(call(() => 1, undefined)), 1);
});

test("the simulator's device is this checkout's own, named for its folder", () => {
  assert.equal(deviceName("/Volumes/projects/ciderui"), "ciderui-ciderui");
  assert.equal(deviceName("/Volumes/projects/ciderui-tables"), "ciderui-ciderui-tables");
});

test("the iPhone reads no case of a window height of its own, and a finger's press as the target at rest", () => {
  assert.match(
    caseSkipped(planned({ widths: [390], touch: true, height: 1400 }), "ios") ?? "",
    /the iPhone's window is its own height, where the case reads 1400px/,
  );
  assert.equal(caseSkipped(planned({ widths: [390], touch: true, height: 1400 }), "mac")?.includes("height"), false);
  assert.equal(safariCheckSkipped({ target: "a", state: "press", want }, "ios"), undefined);
  assert.match(
    wantAtRest({ target: "a", state: "press", want }, "ios") ?? "",
    /reference\/press\/ios-records\.ts: Safari on an iPhone drew no :active under a held finger on apple\.com's pills/,
  );
  assert.equal(wantAtRest({ target: "a", state: "press", want }, "mac"), undefined);
  assert.equal(wantAtRest({ target: "a", state: "hover", want }, "ios"), undefined);
});

test("a check Safari draws otherwise than the image's engines is not read in Safari, with its reason", () => {
  assert.equal(
    safariCheckSkipped({ target: "dl", safari: "a text's width in SF", want }, "mac"),
    "a text's width in SF",
  );
});

const simctl = {
  devices: {
    "com.apple.CoreSimulator.SimRuntime.iOS-27-0": [
      { name: "ciderui-ciderui", udid: "OLD", state: "Shutdown", isAvailable: true },
    ],
    "com.apple.CoreSimulator.SimRuntime.iOS-27-2": [
      { name: "ciderui-ciderui", udid: "NEW", state: "Booted", isAvailable: true },
      { name: "ciderui-other", udid: "GONE", state: "Shutdown", isAvailable: false },
    ],
    "com.apple.CoreSimulator.SimRuntime.iOS-26-5": [
      { name: "ciderui-other", udid: "REMOVED", state: "Shutdown", isAvailable: true },
    ],
  },
  runtimes: [
    { identifier: "com.apple.CoreSimulator.SimRuntime.iOS-27-2", platform: "iOS", version: "27.2", isAvailable: true },
    { identifier: "com.apple.CoreSimulator.SimRuntime.iOS-27-0", platform: "iOS", version: "27.0", isAvailable: true },
    { identifier: "com.apple.CoreSimulator.SimRuntime.iOS-26-5", platform: "iOS", version: "26.5", isAvailable: false },
    {
      identifier: "com.apple.CoreSimulator.SimRuntime.watchOS-27-2",
      platform: "watchOS",
      version: "28.0",
      isAvailable: true,
    },
  ],
};

test("the checkout's device is the newest iOS runtime's of its name, available, else one is created there", () => {
  const listed = parseSimctl(simctl);
  assert.deepEqual(chooseDevice(listed, "ciderui-ciderui"), {
    device: { name: "ciderui-ciderui", udid: "NEW", state: "Booted", isAvailable: true },
  });
  assert.deepEqual(chooseDevice(listed, "ciderui-other"), { create: "com.apple.CoreSimulator.SimRuntime.iOS-27-2" });
  assert.throws(() => parseSimctl({ devices: {} }), /wrote no devices and runtimes/);
  assert.throws(() => parseSimctl({ devices: { x: [{ name: "a" }] }, runtimes: [] }), /wrote no udid/);
  assert.throws(() => chooseDevice(parseSimctl({ devices: {}, runtimes: [] }), "a"), /no iOS simulator runtime/);
});

// an appearance a file holds, so no test switches the Mac's own
function fileAppearance(path: string): Appearance {
  return {
    dark: () => readFileSync(path, "utf8") === "dark",
    setDark: (dark) => {
      writeFileSync(path, dark ? "dark" : "light");
    },
  };
}

function free(lock: string): boolean {
  return spawnSync("/usr/bin/lockf", ["-k", "-t", "0", lock, "/usr/bin/true"]).status === 0;
}

// lockf's holder ends once the pipe of the process it holds for closes, a moment after
async function freed(lock: string): Promise<boolean> {
  for (let tries = 0; tries < 50; tries += 1) {
    if (free(lock)) {
      return true;
    }
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  return false;
}

const scratch = (): string => mkdtempSync(join(tmpdir(), "ciderui-safari-"));

test("the screen's lock holds off another holder until released, saying it waits while another holds it", async () => {
  const lock = join(scratch(), "ui.lock");
  const waited: string[] = [];
  const release = await holdLock(lock, (line) => waited.push(line));
  assert.equal(waited.length, 0, "a run waited on a free lock");
  assert.equal(free(lock), false, "lockf took the lock a run holds");
  let settled = false;
  const second = holdLock(lock, (line) => waited.push(line)).then((releaseSecond) => {
    settled = true;
    return releaseSecond;
  });
  // the waiting line is the second holder's attempt refused: until the first releases, it holds nothing
  assert.match(waited.join(), /waiting for another run on this Mac's screen/);
  assert.equal(settled, false, "a second holder took the lock the first holds");
  await release();
  await (
    await second
  )();
  assert.ok(free(lock), "the lock is still held once each holder released it");
});

test("a dark Mac is held light and given back, and a light one is not switched", () => {
  const dir = scratch();
  const marker = join(dir, "marker");
  const mac = join(dir, "appearance");
  writeFileSync(mac, "dark");
  const giveBack = holdLight(marker, fileAppearance(mac), "run one");
  assert.equal(readFileSync(mac, "utf8"), "light");
  assert.ok(existsSync(marker), "no marker while the Mac is held light");
  giveBack();
  assert.equal(readFileSync(mac, "utf8"), "dark");
  assert.equal(existsSync(marker), false, "the marker outlives the appearance given back");
  writeFileSync(mac, "light");
  holdLight(marker, fileAppearance(mac), "run two")();
  assert.equal(readFileSync(mac, "utf8"), "light");
  assert.equal(existsSync(marker), false);
});

test("a run killed outright releases the screen's lock, and the next run gives back the dark it left light", async (context) => {
  const dir = scratch();
  const lock = join(dir, "ui.lock");
  const marker = join(dir, "marker");
  const mac = join(dir, "appearance");
  writeFileSync(mac, "dark");
  const module = pathToFileURL(join(root, "scripts", "safari.ts")).href;
  const run = spawn(
    process.execPath,
    [
      "--input-type=module",
      "-e",
      `import { readFileSync, writeFileSync } from "node:fs";
      import { holdLight, holdLock } from ${JSON.stringify(module)};
      const { LOCK, MARKER, MAC } = process.env;
      await holdLock(LOCK, () => {});
      holdLight(MARKER, { dark: () => readFileSync(MAC, "utf8") === "dark", setDark: (dark) => writeFileSync(MAC, dark ? "dark" : "light") }, "killed");
      console.log("switched");
      setInterval(() => {}, 1000);`,
    ],
    { env: { ...process.env, LOCK: lock, MARKER: marker, MAC: mac }, stdio: ["ignore", "pipe", "inherit"] },
  );
  // a run a failed assertion leaves running would hold the test run open
  context.after(() => run.kill("SIGKILL"));
  await new Promise<void>((resolve, reject) => {
    run.stdout.once("data", () => {
      resolve();
    });
    run.once("exit", (code) => {
      reject(new Error(`the run exited ${String(code)} before it switched`));
    });
  });
  run.kill("SIGKILL");
  assert.ok(await freed(lock), "the lock is held after its run was killed");
  assert.equal(readFileSync(mac, "utf8"), "light");
  assert.ok(existsSync(marker), "a run killed left no marker");
  const giveBack = holdLight(marker, fileAppearance(mac), "the next run");
  assert.equal(readFileSync(mac, "utf8"), "light", "the next run holds the Mac light");
  giveBack();
  assert.equal(readFileSync(mac, "utf8"), "dark", "the dark the killed run took is not given back");
  writeFileSync(marker, "an iPhone run's start");
  assert.ok(restoreLeft(marker, fileAppearance(mac)));
  assert.equal(existsSync(marker), false);
});

test("a run stopped by a signal gives the Mac's dark back and releases the screen's lock", async (context) => {
  const dir = scratch();
  const lock = join(dir, "ui.lock");
  const marker = join(dir, "marker");
  const mac = join(dir, "appearance");
  writeFileSync(mac, "dark");
  const module = pathToFileURL(join(root, "scripts", "safari.ts")).href;
  const run = spawn(
    process.execPath,
    [
      "--input-type=module",
      "-e",
      `import { readFileSync, writeFileSync } from "node:fs";
      import { onScreen } from ${JSON.stringify(module)};
      const { LOCK, MARKER, MAC } = process.env;
      const appearance = { dark: () => readFileSync(MAC, "utf8") === "dark", setDark: (dark) => writeFileSync(MAC, dark ? "dark" : "light") };
      await onScreen({ lock: LOCK, marker: MARKER, appearance, light: true, owner: "stopped" }, () => {
        console.log("switched");
        return new Promise(() => setInterval(() => {}, 1000));
      });`,
    ],
    { env: { ...process.env, LOCK: lock, MARKER: marker, MAC: mac }, stdio: ["ignore", "pipe", "inherit"] },
  );
  // a run a failed assertion leaves running would hold the test run open
  context.after(() => run.kill("SIGKILL"));
  const exited = new Promise<number | null>((resolve) => {
    run.once("exit", resolve);
  });
  await new Promise<void>((resolve) => {
    run.stdout.once("data", () => {
      resolve();
    });
  });
  assert.equal(readFileSync(mac, "utf8"), "light", "the run did not hold the Mac light");
  assert.equal(free(lock), false, "the run did not hold the screen's lock");
  run.kill("SIGTERM");
  assert.equal(await exited, 1);
  assert.equal(readFileSync(mac, "utf8"), "dark", "the stopped run did not give the dark back");
  assert.equal(existsSync(marker), false, "the stopped run left its marker");
  assert.ok(await freed(lock), "the stopped run left the lock held");
});

test("an iPhone run gives back the dark a killed Mac run left light, holds the lock, and holds nothing light", async () => {
  const dir = scratch();
  const lock = join(dir, "ui.lock");
  const marker = join(dir, "marker");
  const mac = join(dir, "appearance");
  writeFileSync(mac, "light");
  writeFileSync(marker, "a Mac run killed outright");
  const seen = await onScreen(
    { lock, marker, appearance: fileAppearance(mac), light: false, owner: "an iPhone run" },
    () => Promise.resolve({ mac: readFileSync(mac, "utf8"), marker: existsSync(marker), held: !free(lock) }),
  );
  assert.deepEqual(seen, { mac: "dark", marker: false, held: true });
  assert.equal(readFileSync(mac, "utf8"), "dark");
  assert.ok(free(lock), "the iPhone run left the lock held");
});

test("a run's report lists every reason by count", () => {
  const lines = skipLines(
    new Map([
      ["a hover", 3],
      ["a window", 1],
      ["a Tab", 7],
    ]),
  );
  assert.deepEqual(lines, ["safari: 7 not read: a Tab", "safari: 3 not read: a hover", "safari: 1 not read: a window"]);
});

test("the screen's lock is the one the mini's xcodebuild takes", () => {
  assert.equal(screenLockPath, join(homedir(), "Library", "Caches", "macos-ui-tests.lock"));
});

test("npm run safari reads the Mac then the iPhone, --mac or --ios one alone, and refuses another option", () => {
  assert.deepEqual(parseArguments([]), { targets: ["mac", "ios"], parts: [] });
  assert.deepEqual(parseArguments(["btn", "--ios"]), { targets: ["ios"], parts: ["btn"] });
  assert.deepEqual(parseArguments(["--mac", "btn", "field"]), { targets: ["mac"], parts: ["btn", "field"] });
  assert.throws(() => parseArguments(["--mac", "--ios"]), /--mac and --ios together: write neither to read both/);
  assert.throws(() => parseArguments(["--iphone"]), /no option --iphone: write --mac, --ios or neither/);
});
