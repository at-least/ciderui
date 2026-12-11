import type { Page } from "../spec.ts";
import { touched } from "../spec.ts";
import { overlay } from "./overlay.ts";

export function touchOverlay(): Page {
  return touched(overlay(), ["overlay", "close.circle-hover"], ["hover"]);
}
