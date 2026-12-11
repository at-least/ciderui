// npm run slots: builds dist/, then writes CiderLint's table of each theme slot's utility (test/harness/slots.ts's
// slotTablePath) from theme.css and both sets' built sheets; test/stylesheets/ holds the file equal to what this writes.
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { root, sets } from "../test/harness/parts.ts";
import { slotBindings, slotTablePath, slotTableSwift, slotUtilities, themeColors } from "../test/harness/slots.ts";
import { buildDist } from "./dist.ts";

buildDist();
const read = (path: string): string => readFileSync(join(root, path), "utf8");
const { utilities, refusals } = slotUtilities(
  themeColors(read("theme.css")),
  ...sets.map((set) => slotBindings(read(`dist/${set}.css`), `${set}.css`)),
);
if (refusals.length > 0) {
  throw new Error(`the sets' slots: ${refusals.join("; ")}`);
}
writeFileSync(join(root, slotTablePath), slotTableSwift(utilities));
console.log(`slots: wrote ${slotTablePath}, ${String(utilities.size)} utilities`);
