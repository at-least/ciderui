// README.md's own utilities, as a site does it: its css block as the entry at a package's root, the kit where SwiftPM
// checks it out, Tailwind installed at that root, and a class the site's sources write in the sheet built.
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { root } from "../harness/parts.ts";

test("README's own utilities build a site's classes on the kit's theme", () => {
  const readme = readFileSync(join(root, "README.md"), "utf8");
  const entry = readme.split("```css\n")[1]?.split("```")[0];
  assert.ok(entry !== undefined, "README.md holds no css block");
  const site = mkdtempSync(join(tmpdir(), "ciderui-readme-"));
  try {
    const kit = join(site, ".build", "checkouts", "ciderui");
    mkdirSync(kit, { recursive: true });
    for (const sheet of ["utilities.css", "theme.css"]) {
      copyFileSync(join(root, sheet), join(kit, sheet));
    }
    symlinkSync(join(root, "node_modules"), join(site, "node_modules"));
    mkdirSync(join(site, "Sources"));
    writeFileSync(join(site, "Sources", "Page.swift"), `let note = Div(class: ["mt-[13px]", "text-secondary"])\n`);
    writeFileSync(join(site, "entry.css"), entry);
    const built = spawnSync(
      join(root, "node_modules", ".bin", "tailwindcss"),
      ["-i", join(site, "entry.css"), "-o", join(site, "own.css")],
      { cwd: site, encoding: "utf8" },
    );
    assert.equal(built.status, 0, built.stderr);
    const css = readFileSync(join(site, "own.css"), "utf8");
    assert.match(css, /\.mt-\\\[13px\\\]/, "the site's own utility");
    assert.match(css, /\.text-secondary/, "a set's utility color, from the kit's theme");
  } finally {
    rmSync(site, { recursive: true, force: true });
  }
});
