import type { Page } from "../spec.ts";
import { appstoreRatings } from "./appstore-ratings.ts";

// The App Store's web page follows the system's appearance.
export function appstoreRatingsDark(): Page {
  return { ...appstoreRatings(), colorScheme: "dark", widths: [1200, 390] };
}
