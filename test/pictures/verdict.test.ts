import assert from "node:assert/strict";
import { test } from "node:test";
import { line, named, pictureName, verdict } from "./verdict.ts";

// a message of this repository's shape: the subject, a body, the trailers' paragraph, the attribution after it
const message = (pictures: string): string =>
  `components/site/btn: a lighter border.\n\nThe body.\n\n${pictures}\nGate: npm run gate (passed)\nUntested: none\n\nCo-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>\n`;

const btn390 = pictureName("btn", "default", 390);
const btn900 = pictureName("btn", "default", 900);

test("a picture is named by its part, its example and its width", () => {
  assert.equal(btn390, "btn/default at 390");
});

test("the pictures named are every Pictures-changed: line's, none naming none, and no line naming nothing", () => {
  assert.deepEqual(named(message(`Pictures-changed: ${btn390}, ${btn900}`)), new Set([btn390, btn900]));
  assert.deepEqual(
    named(message(`Pictures-changed: ${btn390}\nPictures-changed: ${btn900}`)),
    new Set([btn390, btn900]),
  );
  assert.deepEqual(named(message("Pictures-changed: none")), new Set());
  assert.equal(named(message("")), undefined);
});

test("a commit passes naming exactly the pictures changed, and fails naming one too many, one too few or no line", () => {
  const changed = new Set([btn390, btn900]);
  assert.equal(verdict(changed, message(line(changed))), "");
  assert.equal(verdict(new Set(), message("Pictures-changed: none")), "");
  assert.equal(
    verdict(new Set([btn390]), message(line(changed))),
    `named and not changed: ${btn900}; write Pictures-changed: ${btn390}`,
  );
  assert.equal(
    verdict(changed, message(`Pictures-changed: ${btn390}`)),
    `changed and not named: ${btn900}; write Pictures-changed: ${btn390}, ${btn900}`,
  );
  assert.equal(
    verdict(new Set(), message("")),
    "the commit names no Pictures-changed: line: write Pictures-changed: none",
  );
});
