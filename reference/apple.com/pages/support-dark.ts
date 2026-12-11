import type { Page } from "../spec.ts";
import { support } from "./support.ts";

export function supportDark(): Page {
  return { ...support(), colorScheme: "dark" };
}
