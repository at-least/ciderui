// npm run generate: every generated file, in the order each reads the last: the examples from the Swift parts
// (`swift run examples`, decision 78), dist/ and the slot table from the CSS and the examples (npm run dist, decision
// 104), then the Swift kit's generated sources from dist/, fonts/ and the parts (`swift run generate`). Run after
// changing a part; then read the diff of what it wrote.
import { spawnSync } from "node:child_process";
import { buildDist, rewrote } from "./dist.ts";
import { root } from "../test/harness/parts.ts";

function swift(product: string): void {
  const result = spawnSync("swift", ["run", product], { cwd: root, stdio: ["ignore", "inherit", "inherit"] });
  if (result.error !== undefined || result.status !== 0) {
    throw new Error(
      `generate: swift run ${product} failed: ${result.error === undefined ? "its output is above" : result.error.message}`,
    );
  }
}

if (import.meta.main) {
  try {
    swift("examples");
    for (const path of buildDist()) {
      console.log(`${rewrote}${path}`);
    }
    swift("generate");
  } catch (error) {
    console.error(error instanceof Error ? error.message : String(error));
    process.exit(1);
  }
}
