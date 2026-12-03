import { readFileSync, writeFileSync } from "node:fs";

// @trap: axe must be a <script> of the page, not window.eval: the UMD reads
// module and exports of the eval context and hangs axe nowhere.
const [tree, axePath, jobPath, outPath] = process.argv.slice(2);
const { JSDOM } = await import(tree + "/node_modules/jsdom/lib/api.js");
const axe = readFileSync(axePath, "utf8");
const job = JSON.parse(readFileSync(jobPath, "utf8"));

const out = [];
for (const c of job) {
	const dom = new JSDOM(c.html + `<script>${axe}</script>`, { runScripts: "dangerously", url: "https://example.com/" });
	const r = await dom.window.axe.run(dom.window.document, { runOnly: { type: "rule", values: ["button-name", "link-name", "aria-valid-attr-value"] }, resultTypes: ["violations"] });
	out.push({ name: c.name, found: r.violations.flatMap((v) => v.nodes.map((n) => v.id + " " + n.target.join(" ") + ": " + n.failureSummary.replace(/\s+/g, " "))) });
}
writeFileSync(outPath, JSON.stringify(out));
