import { defineConfig } from "@playwright/test";
import { switchOn } from "./test/harness/switch.ts";

// Chromium and WebKit in every gate; Firefox at integration
const engines = switchOn("CIDERUI_FIREFOX", process.env["CIDERUI_FIREFOX"], "at integration")
  ? (["chromium", "webkit", "firefox"] as const)
  : (["chromium", "webkit"] as const);

export default defineConfig({
  testDir: ".",
  testMatch: ["components/*/*/*.look.ts", "test/*/*.spec.ts"],
  outputDir: process.env["CIDERUI_RUN_DIR"] ?? "test-results",
  fullyParallel: true,
  forbidOnly: true,
  reporter: [["./test/harness/reporter.ts"]],
  use: { trace: "retain-on-failure" },
  projects: engines.map((browserName) => ({ name: browserName, use: { browserName } })),
});
