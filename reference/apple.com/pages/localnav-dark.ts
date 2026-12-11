import type { Page } from "../spec.ts";
import { localnavProbes } from "./localnav.ts";

export function localnavDark(): Page {
  return {
    url: "https://www.apple.com/macbook-pro/",
    widths: [1600, 1200, 900, 834, 833, 390],
    probes: localnavProbes(),
  };
}
