import type { Page } from "../spec.ts";
import { touched } from "../spec.ts";
import { search } from "./search.ts";

export function touchSearch(): Page {
  return touched(search(), ["nav", "nav.phone", "results.link"], ["hover"]);
}
