import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { readsIn, readsOf } from "./records.ts";
import type { Reads } from "./records.ts";

function none(): Reads {
  return { apple: new Map(), asc: new Map(), tokens: new Set() };
}

test("a reader reads the probes of the pages it imports from the records, and not a live probe's", () => {
  const reads = none();
  readsOf(
    "btn.look.ts",
    `import { home, store } from "../../../reference/apple.com/records/home.ts";
import { storePress } from "../../../reference/press/records.ts";
look(import.meta.dirname, [
  { target: ".a", want: record(home, "tile.dark-button", colors) },
  { target: ".b", want: record(storePress, "button", colors, { state: "press" }) },
  { target: ".d", want: record(store, "button", colors) },
  { target: ".c", want: record(
    home,
    "button",
    colors,
  ) },
]);
`,
    reads,
  );
  assert.deepEqual(
    reads.apple,
    new Map([
      ["home", new Set(["tile.dark-button", "button"])],
      ["store", new Set(["button"])],
    ]),
  );
});

test("a page called by a name it is not imported under is refused, naming the import", () => {
  assert.throws(() => {
    readsOf(
      "btn.look.ts",
      `import { home as h } from "../../../reference/apple.com/records/home.ts";
look(import.meta.dirname, [{ target: ".a", want: record(h, "button", colors) }]);
`,
      none(),
    );
  }, /record\(h, …\): import h by its own name/);
  assert.throws(() => {
    readsOf("b.look.ts", `asc(button, "button", ["color"])`, none());
  }, /asc\(button, …\): import button/);
});

test("a reader of the toolkit's tokens names them in its string literals", () => {
  const reads = none();
  readsOf(
    "a.look.ts",
    `import { button } from "../../../reference/asc/records/button.ts";
import { tokens } from "../../../reference/asc/records/tokens.ts";
look(import.meta.dirname, [
  { target: ".a", want: asc(button, "button", ["color"]) },
  { target: ".a", want: tb(tokens, { "font-size": "component-Badge-variant-size-md-textStyle-fontSize" }) },
]);
`,
    reads,
  );
  assert.deepEqual(reads.asc, new Map([["button", new Set(["button"])]]));
  assert.ok(reads.tokens.has("component-Badge-variant-size-md-textStyle-fontSize"));
  const none_ = none();
  readsOf("b.look.ts", `const a = { "font-size": "x" };`, none_);
  assert.equal(none_.tokens.size, 0, "a file that imports no tokens names none");
});

test("the readers are components/ and test/ but the harness's own tests", () => {
  const root = mkdtempSync(join(tmpdir(), "ciderui-reads-"));
  const files = {
    "components/site/btn/btn.look.ts": `import { store } from "../../../reference/apple.com/records/store.ts";
record(store, "button", ["color"]);`,
    "test/tokens/tokens.test.ts": `import { home } from "../../reference/apple.com/records/home.ts";
const a = record(home, "button", ["color"]);`,
    "test/harness/harness.test.ts": `const page = {};
const a = record(page, "button", ["color"]);`,
  };
  for (const [path, text] of Object.entries(files)) {
    mkdirSync(dirname(join(root, path)), { recursive: true });
    writeFileSync(join(root, path), text);
  }
  assert.deepEqual(
    readsIn(root).apple,
    new Map([
      ["store", new Set(["button"])],
      ["home", new Set(["button"])],
    ]),
  );
});
