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
  },
} as const satisfies AscPage;
