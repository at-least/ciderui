import assert from "node:assert/strict";
import { mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { runInNewContext } from "node:vm";
import { test } from "node:test";
import { chooseDevice, deviceName, lockSafari, parseSimctl, safariLock } from "../../scripts/safari.ts";
import { call } from "../harness/driver.ts";
import { collect, kit } from "../harness/look.ts";
import { root } from "../harness/page.ts";
import { plan } from "../harness/plan.ts";
import type { Case, PlannedCase } from "../harness/plan.ts";
import { caseSkipped, lookFiles, safariCheckSkipped, screenLocked, widthsIn } from "./safari.ts";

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

test("the iPhone reads no case of a window height of its own, and no finger's press, which draws no :active there", () => {
  assert.match(
    caseSkipped(planned({ widths: [390], touch: true, height: 1400 }), "ios") ?? "",
    /the iPhone's window is its own height, where the case reads 1400px/,
  );
  assert.equal(caseSkipped(planned({ widths: [390], touch: true, height: 1400 }), "mac")?.includes("height"), false);
  assert.match(
    safariCheckSkipped({ target: "a", state: "press", want }, "ios") ?? "",
    /no :active under a held finger/,
  );
  assert.equal(safariCheckSkipped({ target: "a", state: "press", want }, "mac"), undefined);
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

test("Safari's lock refuses a second run, naming its holder, and is taken again once released", () => {
  const dir = join(mkdtempSync(join(tmpdir(), "ciderui-lock-")), "safari.lock");
  const release = lockSafari(dir, "run one");
  assert.throws(() => lockSafari(dir, "run two"), /held by another Safari run \(run one\); .* rm -r /);
  release();
  lockSafari(dir, "run two")();
});

test("the lock is internal/probe's, which the Go probes of Safari take", () => {
  const probe = readFileSync(join(root, "internal", "probe", "probe.go"), "utf8");
  assert.ok(
    probe.includes(`const safariLock = "${safariLock}"`),
    `internal/probe names another lock than ${safariLock}`,
  );
});
