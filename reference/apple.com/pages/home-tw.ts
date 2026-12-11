import type { Page } from "../spec.ts";
import { home } from "./home.ts";

export function homeTw(): Page {
  return { ...home(), url: "https://www.apple.com/tw/" };
}
