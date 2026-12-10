// Ported by go run ./scripts/port-records from reference/asc/results/analytics-page.go: the probes a look table reads.
import type { AscPage } from "../../../test/harness/record.ts";

export const analyticsPage = {
  file: "reference/asc/records/analytics-page.ts",
  name: "analytics-page",
  path: "/apps/<app>/analytics/overview",
  browser: "Chrome/154.0.0.0",
  date: "2026-10-24T03:29:24.773Z",
  width: 1920,
  probes: {
    card: {
      styles: {
        "padding-top": "15px",
        "padding-right": "0px",
        "padding-bottom": "0px",
        "padding-left": "0px",
        "margin-top": "0px",
        "margin-bottom": "0px",
        "border-top-width": "0px",
        "border-top-style": "none",
        "border-top-color": "rgb(0, 0, 0)",
        "border-bottom-width": "0px",
        "border-bottom-style": "none",
        "border-bottom-color": "rgb(0, 0, 0)",
        "border-top-left-radius": "10px",
        "background-color": "oklch(0.968 0.001 286.4)",
        "box-shadow": "none",
        "min-width": "0px",
        "min-height": "179px",
        "max-width": "none",
        overflow: "hidden",
      },
      box: { width: 352.328, height: 183 },
    },
    "section.link": {
      styles: {
        "font-family":
          '-system-ui, -apple-system, BlinkMacSystemFont, "Apple Color Emoji", "SF Pro", "SF Pro Icons", "Helvetica Neue", HelveticaNeue, Helvetica, Arial, sans-serif',
        "font-size": "13px",
        "line-height": "18px",
        "font-weight": "400",
        "letter-spacing": "normal",
        color: "oklch(0.542 0.162 251.9)",
        "text-decoration-line": "none",
        "text-decoration-color": "oklch(0.542 0.162 251.9)",
        "text-underline-offset": "auto",
        cursor: "pointer",
      },
      box: { width: 40.477, height: 18 },
    },
  },
} as const satisfies AscPage;
