// The document a page shows: an example, or a sweep's markup, on its stylesheet as it ships, its fonts served from an
// origin the run answers (Playwright's route, page.ts; Safari's own server, test/safari/). No browser package is
// imported here.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { root } from "./parts.ts";
import type { Set } from "./parts.ts";
import type { Lang, Sheet } from "./plan.ts";

// Playwright's fonts come from an origin the context answers while the page stays about:blank, so (0, 0) hovers
// nothing and a #fragment link stays on the page
export const fontsOrigin = "http://ciderui.test/fonts/";

// a stylesheet's fonts' urls moved to fonts; a form left unmoved would load from the page's own address and fail with
// no error, the text drawn in a fallback face
function served(css: string, named: string, fonts: string): string {
  const moved = css.replaceAll("url(fonts/", `url(${fonts}`);
  if (/url\(["']?(\.\.\/)*fonts\//.test(moved)) {
    throw new Error(`${named} names its fonts in a form document.ts does not move to ${fonts}`);
  }
  return moved;
}

// each file a page of the sheet links, in order, as it ships
const sheetFiles = (name: Sheet): string[] =>
  name === "zola" ? ["dist/site.css", "zola/static/ciderui-zola.css"] : [`dist/${name}.css`];

// the sheet as it ships, read from the tree, its fonts served from fonts (fontsOrigin, Playwright's; Safari's own
// server's)
export function readSheet(name: Sheet, fonts: string): string {
  return sheetFiles(name)
    .map((file) => served(readFileSync(join(root, file), "utf8"), file, fonts))
    .join("\n");
}

// a document of a sweep: markup on a stylesheet of its own (a set's as it ships, or one test/harness/sheets.ts built),
// in English, its fonts served as a case's are
export function sweepDocument(css: string, body: string): string {
  return `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><style>${served(css, "a sweep's sheet", fontsOrigin)}</style></head><body>${body}</body></html>`;
}

// dist/<set>.css as it ships, for a sweep's document
export function shipped(set: Set): string {
  return readFileSync(join(root, "dist", `${set}.css`), "utf8");
}

export interface Body {
  readonly example: string;
  readonly dark: boolean;
  readonly lang: Lang;
}

// the document of an example on css (readSheet's): a dark one inside a cui-dark section (a dark part of a light page,
// where a part is read in one), in the page's language, the window's width its layout's as a page's viewport sets it
// (a phone's Safari lays out 980px without it)
export function html(css: string, body: Body): string {
  const shown = body.dark ? `<section class="cui-dark">${body.example}</section>` : body.example;
  return `<!doctype html><html lang="${body.lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><style>${css}</style></head><body>${shown}</body></html>`;
}
