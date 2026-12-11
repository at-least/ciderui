import type { Page } from "../spec.ts";
import { store } from "./store.ts";

export function storeTw(): Page {
  return {
    url: "https://www.apple.com/tw/store",
    probes: store().probes.filter((p) => p.name === "page.body" || p.name.startsWith("type.t-")),
  };
}
