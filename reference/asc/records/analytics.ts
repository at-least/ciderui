// Ported by go run ./scripts/port-records from reference/asc/results/analytics.go: the probes a look table reads.
import type { AscPage } from "../../../test/harness/record.ts";

export const analytics = {
  file: "reference/asc/records/analytics.ts",
  name: "analytics",
  path: "/apps/<app>/analytics/overview",
  browser: "Chrome/154.0.0.0",
  date: "2026-10-22T17:02:02.911Z",
  width: 1920,
  probes: {
    "card.title": {
      styles: {
        color: "oklch(0 0 0 / 0.85)",
        "font-family":
          '-system-ui, -apple-system, BlinkMacSystemFont, "Apple Color Emoji", "SF Pro", "SF Pro Icons", "Helvetica Neue", HelveticaNeue, Helvetica, Arial, sans-serif',
        "font-size": "13px",
        "font-weight": "600",
        "letter-spacing": "normal",
        "line-height": "18px",
      },
      box: { width: 162.492, height: 18 },
    },
    "table.cell": {
      styles: {
        "border-bottom-color": "oklch(0.359 0.012 285.8 / 0.13)",
        "border-bottom-style": "solid",
        "border-bottom-width": "1px",
        "padding-bottom": "19px",
        "padding-left": "0px",
        "padding-right": "8px",
        "padding-top": "19px",
        "text-align": "left",
        "vertical-align": "middle",
      },
      box: { width: 350.344, height: 57 },
    },
  },
} as const satisfies AscPage;
