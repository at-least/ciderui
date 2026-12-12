// The look tables in real Safari, at integration on the mini's host (decision 102): Safari on macOS through its
// safaridriver, and Safari on the iOS simulator's iPhone through the same driver, each a WebDriver session WebdriverIO
// opens. Each table is the value Playwright's look spec reads (test/harness/tables.ts), each case read as select.ts
// chooses for the target by run.ts's runCase, input.ts's real input and judge.ts's judge, as in Playwright; what Safari
// cannot be given (a touch screen on the Mac, a pointer on the iPhone, forced colors, reduced motion) is skipped with
// its reason, and every skip is counted in the run's report. One of the harness's two drivers, with
// test/harness/page.ts (eslint.config.js).
import { createServer } from "node:http";
import type { Server } from "node:http";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { Key, remote } from "webdriverio";
import { html, readSheet } from "../harness/document.ts";
import { call, centerScrolledIntoView } from "../harness/driver.ts";
import type { Driver } from "../harness/driver.ts";
import { rest } from "../harness/input.ts";
import { root } from "../harness/parts.ts";
import type { PlannedCase, PlannedLook } from "../harness/plan.ts";
import { ready, runCase } from "../harness/run.ts";
import { select } from "../harness/select.ts";
import type { Selection, Target as SelectTarget } from "../harness/select.ts";

// Safari on the Mac, or on the iOS simulator's iPhone
export type Target = Extract<SelectTarget, "mac" | "ios">;

// each reason a run did not read a case or a check and how many, a line each, by count
export function skipLines(skips: ReadonlyMap<string, number>): string[] {
  return [...skips]
    .sort(([, one], [, other]) => other - one)
    .map(([reason, count]) => `safari: ${String(count)} not read: ${reason}`);
}

// whether the console's screen is locked, read off ioreg -n Root -d1 -a: a locked screen's Safari draws no frame and
// takes no input
export function screenLocked(ioreg: string): boolean {
  return /<key>CGSSessionScreenIsLocked<\/key>\s*<true\/>/.test(ioreg);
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
    const [x, y] = await driver.evaluate(centerScrolledIntoView, selector);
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

// a case read in Safari on the target as select.ts chose: its first width's window, ready, the pointer at rest on the
// Mac, then runCase; a window the Mac's screen cannot give it is counted as not read
async function readCase(
  browser: Browser,
  pages: Pages,
  target: Target,
  look: PlannedLook,
  testCase: PlannedCase,
  selection: Selection,
  tally: Tally,
): Promise<void> {
  if ("skip" in selection) {
    skip(tally, selection.skip);
    return;
  }
  const driver = safariDriver(browser, target);
  const body = { example: testCase.markup, dark: testCase.dark, lang: testCase.lang };
  await browser.url(pages.show(html(readSheet(look.set, `${pages.origin}/fonts/`), body)));
  try {
    await driver.resize(selection.first, testCase.height);
  } catch (error) {
    if (error instanceof WindowRefused) {
      skip(tally, `a window the Mac's screen does not hold: ${error.message}`);
      return;
    }
    throw error;
  }
  for (const { reason } of selection.unread) {
    skip(tally, reason);
  }
  await ready(driver, { touch: testCase.touch, forcedColors: false });
  if (target === "mac") {
    await rest(driver);
  }
  const failures: string[] = [];
  try {
    await runCase(driver, look, testCase, selection.first, selection.steps, ({ pass, message }) => {
      if (!pass) {
        failures.push(message);
      }
    });
  } finally {
    // a button or a finger a failed case left down is let go before the next case
    await browser.releaseActions();
  }
  if (failures.length === 0) {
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

// every case of the tables read in one Safari session, what each reads chosen before Safari opens
export async function runSafari(session: Session, looks: readonly PlannedLook[]): Promise<Tally> {
  const tally: Tally = { passed: 0, failed: 0, failures: [], skips: new Map() };
  const chosen = looks.flatMap((look) =>
    look.cases.map((testCase) => ({ look, testCase, selection: select(testCase, session.target) })),
  );
  const pages = await serve();
  const browser = await openSafari(session);
  try {
    for (const { look, testCase, selection } of chosen) {
      try {
        await readCase(browser, pages, session.target, look, testCase, selection, tally);
      } catch (error) {
        tally.failed += 1;
        tally.failures.push(
          `✘ [safari ${session.target}] ${look.part} ${testCase.name}`,
          error instanceof Error ? error.message : String(error),
        );
      }
    }
  } finally {
    await browser.deleteSession();
    await pages.close();
  }
  return tally;
}
