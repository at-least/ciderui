// Ported by go run ./scripts/port-records from reference/asc/results/hover-button.go: the probes a look table or a sweep reads.
import type { AscPage } from "../../../test/harness/record.ts";

export const hoverButton = {
  file: "reference/asc/records/hover-button.ts",
  name: "hover-button",
  path: "/apps/<app>/analytics/acquisition/sources",
  browser: "Chrome/154.0.0.0",
  date: "2026-10-24T03:56:07.161Z",
  width: 1920,
  probes: {
    button: {
      styles: {
        "background-color": "oklch(0.687 0.009 286.2 / 0.12)",
        color: "oklch(0.371 0 0 / 0.85)",
        cursor: "pointer",
        opacity: "1",
      },
      box: { width: 51.844, height: 30 },
    },
  },
} as const satisfies AscPage;
