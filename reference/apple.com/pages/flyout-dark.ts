import type { Page } from "../spec.ts";
import { flyout } from "./flyout.ts";

// The Newsroom's dark nav opens no flyout (`globalnav-submenus-disabled` on its nav), so the dark page read
// is iPhone 18 Pro's.
export function flyoutDark(): Page {
  return { ...flyout(), url: "https://www.apple.com/iphone-18-pro/", widths: [1600] };
}
