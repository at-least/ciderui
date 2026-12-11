// The look tables in real Safari, at integration on the mini's host (decision 102): Safari on macOS through its
// safaridriver, and Safari on the iOS simulator's iPhone through the same driver, each a WebDriver session WebdriverIO
// opens. Each case is read by look.ts's runCase, input.ts's real input and matcher.ts's judge, as in Playwright; what
// Safari cannot be given (a touch screen on the Mac, a pointer on the iPhone, forced colors, reduced motion) is skipped
// with its reason, and every skip is counted in the run's report.
import { createServer } from "node:http";
import type { Server } from "node:http";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { Key, remote } from "webdriverio";
import { call, centerOf } from "../harness/driver.ts";
import type { Driver } from "../harness/driver.ts";
import { rest } from "../harness/input.ts";
import { body, checkSkipped, collect, runCase } from "../harness/look.ts";
import { judge } from "../harness/matcher.ts";
import { defaultHeight, html, ready } from "../harness/page.ts";
import { parts, root, themeParts } from "../harness/parts.ts";
import { iosPress } from "../../reference/press/ios-records.ts";
import type { Check, PlannedCase, PlannedLook } from "../harness/plan.ts";
import type { Width } from "../harness/want.ts";

// Safari on the Mac, or on the iOS simulator's iPhone
export type Target = "mac" | "ios";

// the simulator's iPhone (an iPhone 17e) lays out this wide, as apple.com's phone width
export const phoneWidth: Width = 390;

// why a case is not read in Safari on the target, or undefined where it is
export function caseSkipped(testCase: PlannedCase, target: Target): string | undefined {
  if (testCase.forcedColors) {
    return "forced colors: Safari has no emulation of a high-contrast theme";
  }
  if (testCase.reducedMotion) {
    return "reduced motion is the system's setting, which a run does not change";
  }
  if (target === "mac" && testCase.touch) {
    return "a touch screen: the iOS simulator's (npm run safari -- --ios)";
  }
  if (target === "ios" && !testCase.touch) {
    return "the iPhone is a touch screen: a case of a mouse and keyboard is Safari's on the Mac";
  }
  if (target === "ios" && !testCase.steps.has(phoneWidth)) {
    return `the iPhone's window is ${String(phoneWidth)}px wide, a width the case does not read`;
  }
  if (target === "ios" && testCase.height !== defaultHeight) {
    return `the iPhone's window is its own height, where the case reads ${String(testCase.height)}px`;
  }
  return undefined;
}

// a finger's press on the iPhone reads as the target at rest: Safari on iOS draws no :active under a held finger on a
// page with no touch listener, and drew none on apple.com's pills (rule 5 keeps the hover apple.com draws there behind
// (hover: hover))
const fingerPress = `reference/press/ios-records.ts: Safari on an iPhone drew no :active under a held finger on apple.com's pills (${iosPress.browser}, ${iosPress.date.slice(0, 10)}), nor on the kit, which writes no script (decision 11)`;

// each reason a run did not read a case or a check and how many, a line each, by count
export function skipLines(skips: ReadonlyMap<string, number>): string[] {
  return [...skips]
    .sort(([, one], [, other]) => other - one)
    .map(([reason, count]) => `safari: ${String(count)} not read: ${reason}`);
}

// the reason a check's want is the target at rest on the target: a finger's press on the iPhone
export function wantAtRest(check: Check, target: Target): string | undefined {
  return target === "ios" && check.state === "press" ? fingerPress : undefined;
}

// why a check is not read in Safari on the target, or undefined where it is
export function safariCheckSkipped(check: Check, target: Target): string | undefined {
  const engine = checkSkipped(check, "safari") ?? check.safari;
  if (engine !== undefined) {
    return engine;
  }
  if (target === "ios" && check.state === "hover") {
    return "a hover: a finger hovers nothing";
  }
  if (target === "ios" && check.state === "focus") {
    return "a Tab: the simulator's iPhone has no keyboard";
  }
  return undefined;
}

// the widths a case is read at: every one on the Mac, the iPhone's alone on it
export function widthsIn(testCase: PlannedCase, target: Target): Width[] {
  const widths = [...testCase.steps.keys()];
  return target === "mac" ? widths : widths.filter((width) => width === phoneWidth);
}

// whether the console's screen is locked, read off ioreg -n Root -d1 -a: a locked screen's Safari draws no frame and
// takes no input
export function screenLocked(ioreg: string): boolean {
  return /<key>CGSSessionScreenIsLocked<\/key>\s*<true\/>/.test(ioreg);
}

// the parts a run reads: those named, each a directory of components/<set>/, or every one; a name of none refused
export function lookFiles(names: readonly string[]): string[] {
  const all = [
    ...parts().map((part) => ({ name: part.name, dir: part.dir })),
    ...themeParts().map((name) => ({ name, dir: `test/zola/${name}` })),
  ];
  const unknown = names.filter((name) => !all.some((part) => part.name === name));
  if (unknown.length > 0) {
    throw new Error(
      `safari: no part ${unknown.join(", ")}: a part is a directory of components/site, components/console or, the Zola theme's, test/zola`,
    );
  }
  return all
    .filter((part) => names.length === 0 || names.includes(part.name))
    .map((part) => join(root, part.dir, `${part.name}.look.ts`));
}

// a page and the faces it names, served from 127.0.0.1: each case's document at a path of its own, so none is cached
interface Pages {
  readonly origin: string;
  show(document: string): string;
  close(): Promise<void>;
}

async function serve(): Promise<Pages> {
  let current = "";
  let shown = 0;
  const server: Server = createServer((request, response) => {
    const url = request.url ?? "/";
    if (url.startsWith("/fonts/") && /^\/fonts\/[\w-]+\.woff2$/.test(url)) {
      response.writeHead(200, { "content-type": "font/woff2", "access-control-allow-origin": "*" });
      response.end(readFileSync(join(root, url)));
      return;
    }
    if (url.startsWith("/case/")) {
      response.writeHead(200, { "content-type": "text/html; charset=utf-8", "cache-control": "no-store" });
      response.end(current);
      return;
    }
    response.writeHead(404).end();
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  const address = server.address();
  if (address === null || typeof address === "string") {
    throw new Error("safari: the page server has no port");
  }
  const origin = `http://127.0.0.1:${String(address.port)}`;
  return {
    origin,
    show(document) {
      current = document;
      shown += 1;
      return `${origin}/case/${String(shown)}`;
    },
    close: () =>
      new Promise((resolve, reject) => {
        server.close((error) => {
          if (error === undefined) {
            resolve();
          } else {
            reject(error);
          }
        });
      }),
  };
}

export type Browser = Awaited<ReturnType<typeof remote>>;

// a window Safari cannot be given: the Mac's screen holds none so tall, or the iPhone's is its own
class WindowRefused extends Error {}

// Safari driven as Driver: one pointer, a mouse on the Mac and a finger on the iPhone, its state kept between actions;
// Tab is Option-Tab on the Mac, which moves to links as Safari's own Tab does not by default
function safariDriver(browser: Browser, target: Target): Driver {
  const pointer = (actions: readonly Record<string, unknown>[]): Promise<void> =>
    browser.performActions([
      {
        type: "pointer",
        id: "cui-pointer",
        parameters: { pointerType: target === "mac" ? "mouse" : "touch" },
        actions,
      },
    ]);
  // WebDriver moves the pointer to a whole pixel; safaridriver refuses some elements (a table row) as an origin, so the
  // pointer goes to the element's center as the page places it
  const onto = async (selector: string): Promise<Record<string, unknown>> => {
    const [x, y] = await driver.evaluate(centerOf, selector);
    return { type: "pointerMove", duration: 0, origin: "viewport", x: Math.round(x), y: Math.round(y) };
  };
  const driver: Driver = {
    stickyHover: target === "ios",
    // WebDriver returns the page's JSON untyped, as Playwright's evaluate of a source does
    evaluate: (fn, arg) => browser.executeScript(`return ${call(fn, arg)}`, []),
    hover: async (selector) => {
      await pointer([await onto(selector)]);
    },
    click: async (selector) => {
      await pointer([await onto(selector), { type: "pointerDown", button: 0 }, { type: "pointerUp", button: 0 }]);
    },
    down: () => pointer([{ type: "pointerDown", button: 0 }]),
    up: () => pointer([{ type: "pointerUp", button: 0 }]),
    move: (x, y) => pointer([{ type: "pointerMove", duration: 0, origin: "viewport", x, y }]),
    key: async (key) => {
      const pressed = key === "Tab" && target === "mac" ? [Key.Alt, Key.Tab] : [Key[key]];
      await browser.performActions([
        {
          type: "key",
          id: "cui-keys",
          actions: [
            ...pressed.map((value) => ({ type: "keyDown", value })),
            ...pressed.toReversed().map((value) => ({ type: "keyUp", value })),
          ],
        },
      ]);
    },
    resize: async (width, height) => {
      if (target === "mac") {
        const toolbar = await browser.execute(() => outerHeight - innerHeight);
        await browser.setWindowRect(null, null, width, height + toolbar);
      }
      const [innerWidth, innerHeight] = await browser.execute(() => [window.innerWidth, window.innerHeight]);
      if (innerWidth !== width || (target === "mac" && innerHeight !== height)) {
        throw new WindowRefused(
          `Safari's window is ${String(innerWidth)} by ${String(innerHeight)}px where the case reads ${String(width)} by ${String(height)}px`,
        );
      }
    },
  };
  return driver;
}

export interface Tally {
  passed: number;
  failed: number;
  readonly failures: string[];
  // each reason a case or a check was not read, and how many were not
  readonly skips: Map<string, number>;
}

function skip(tally: Tally, reason: string): void {
  tally.skips.set(reason, (tally.skips.get(reason) ?? 0) + 1);
}

async function readCase(
  browser: Browser,
  pages: Pages,
  target: Target,
  look: PlannedLook,
  testCase: PlannedCase,
  tally: Tally,
): Promise<void> {
  const driver = safariDriver(browser, target);
  const widths = widthsIn(testCase, target);
  const first = widths[0] ?? testCase.first;
  await browser.url(pages.show(html(look.set, body(testCase), `${pages.origin}/fonts/`)));
  try {
    await driver.resize(first, testCase.height);
  } catch (error) {
    if (error instanceof WindowRefused) {
      skip(tally, `a window the Mac's screen does not hold: ${error.message}`);
      return;
    }
    throw error;
  }
  await ready(driver, { touch: testCase.touch, forcedColors: false });
  if (target === "mac") {
    await rest(driver);
  }
  const failures: string[] = [];
  let judged = 0;
  try {
    await runCase(
      look.part,
      look.css,
      { ...testCase, first },
      {
        driver,
        widths,
        skip: (check) => safariCheckSkipped(check, target),
        wantAtRest: (check) => wantAtRest(check, target),
        judge: async (one) => {
          judged += 1;
          const { pass, message } = await judge(driver, one);
          if (!pass) {
            failures.push(message);
          }
        },
        note: (_, reason) => {
          skip(tally, reason);
        },
      },
    );
  } finally {
    // a button or a finger a failed case left down is let go before the next case
    await browser.releaseActions();
  }
  if (judged === 0) {
    skip(tally, "a case none of whose checks is read here");
  } else if (failures.length === 0) {
    tally.passed += 1;
  } else {
    tally.failed += 1;
    tally.failures.push(`✘ [safari ${target}] ${look.part} ${testCase.name}`, ...failures);
  }
}

export interface Session {
  readonly target: Target;
  // the simulator's device, by its UDID, for the iPhone
  readonly device?: string;
}

// a WebDriver session in Safari on the target, which the caller ends (deleteSession); the caller holds the screen's
// lock (scripts/safari.ts's onScreen), as safaridriver drives the one Safari
export async function openSafari(session: Session): Promise<Browser> {
  // safaridriver's own capabilities, which WebdriverIO's types do not name
  const iPhone = {
    browserName: "safari",
    platformName: "iOS",
    "safari:useSimulator": true,
    ...(session.device === undefined ? {} : { "safari:deviceUDID": session.device }),
  };
  return remote({
    logLevel: "error",
    capabilities: session.target === "mac" ? { browserName: "safari" } : iPhone,
  });
}

// every case of the parts' look tables read in one Safari session
export async function runSafari(session: Session, files: readonly string[]): Promise<Tally> {
  const looks = await collect(async () => {
    for (const file of files) {
      await import(pathToFileURL(file).href);
    }
  });
  const tally: Tally = { passed: 0, failed: 0, failures: [], skips: new Map() };
  const pages = await serve();
  const browser = await openSafari(session);
  try {
    for (const look of looks) {
      for (const testCase of look.cases) {
        const reason = caseSkipped(testCase, session.target);
        if (reason !== undefined) {
          skip(tally, reason);
          continue;
        }
        try {
          await readCase(browser, pages, session.target, look, testCase, tally);
        } catch (error) {
          tally.failed += 1;
          tally.failures.push(
            `✘ [safari ${session.target}] ${look.part} ${testCase.name}`,
            error instanceof Error ? error.message : String(error),
          );
        }
      }
    }
  } finally {
    await browser.deleteSession();
    await pages.close();
  }
  return tally;
}
