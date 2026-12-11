import type { Page } from "../spec.ts";
import { touched } from "../spec.ts";
import { iphone } from "./iphone.ts";

export function touchIphone(): Page {
  return touched(iphone(), ["link.more-copy", "link.inline", "paddle", "gallery.dot"], ["hover"]);
}
