import type { Page } from "../spec.ts";
import { searchSuggestions } from "./search-suggestions.ts";

export function searchSuggestionsDark(): Page {
  return { ...searchSuggestions(), url: "https://www.apple.com/newsroom/", widths: [1600, 390] };
}
