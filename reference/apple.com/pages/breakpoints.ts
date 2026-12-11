import type { Page } from "../spec.ts";

// Stepped across each boundary apple.com's stylesheets name: 734/735, 1068/1069, 1440/1441; the nav's
// 833/834.
export function breakpoints(): Page {
  const headlineProps = ["font-size", "line-height", "letter-spacing", "font-weight", "font-family"];
  return {
    url: "https://www.apple.com/",
    widths: [733, 734, 735, 736, 832, 833, 834, 835, 1067, 1068, 1069, 1070, 1439, 1440, 1441, 1442],
    probes: [
      { name: "type.headline", inject: '<p class="typography-headline">Headline</p>', props: headlineProps },
      { name: "globalnav", select: "#globalnav", props: ["height"], vars: ["--r-globalnav-height"], box: true },
    ],
  };
}
