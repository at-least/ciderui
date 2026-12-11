import type { Page } from "../spec.ts";
import { search } from "./search.ts";

export function searchDark(): Page {
  return { ...search(), url: "https://www.apple.com/newsroom/", widths: [1600, 390] };
}
