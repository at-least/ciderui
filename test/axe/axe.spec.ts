// Every example audited by axe-core (@axe-core/playwright, pinned) for the rules a DOM answers: every button and link
// has a name, every ARIA value is valid (decision 64). A new part is held with no line of its own.
import { AxeBuilder } from "@axe-core/playwright";
import type { Page } from "@playwright/test";
import { expect, test } from "@playwright/test";
import { everyExample } from "../harness/parts.ts";
import { open } from "../harness/page.ts";
import type { Set } from "../harness/parts.ts";

const rules = ["button-name", "link-name", "aria-valid-attr-value"];

const chromiumAlone = "the rules a DOM answers: one engine reads every example once";

async function audit(page: Page): Promise<string[]> {
  const { violations } = await new AxeBuilder({ page }).withRules(rules).analyze();
  return violations.flatMap((violation) =>
    violation.nodes.map(
      (node) => `${violation.id} ${node.target.join(" ")}: ${(node.failureSummary ?? "").replaceAll(/\s+/g, " ")}`,
    ),
  );
}

async function found(browser: Parameters<typeof open>[0], set: Set, example: string): Promise<string[]> {
  const page = await open(
    browser,
    set,
    { example, dark: false, lang: "en" },
    { width: 1200, height: 800, touch: false, forcedColors: false, reducedMotion: false },
  );
  const violations = await audit(page);
  await page.context().close();
  return violations;
}

// the control: an audit that reads no page answers every page with nothing found
test("axe finds a button with no name", async ({ browser, browserName }) => {
  test.skip(browserName !== "chromium", chromiumAlone);
  expect((await found(browser, "site", `<button type="button"></button>`)).join(" | ")).toMatch(
    /^button-name button: /,
  );
});

for (const example of everyExample()) {
  test(`${example.part}/${example.id}: its buttons and links have names and its ARIA values are valid`, async ({
    browser,
    browserName,
  }) => {
    test.skip(browserName !== "chromium", chromiumAlone);
    expect(await found(browser, example.set, example.markup)).toEqual([]);
  });
}
