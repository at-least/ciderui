import { defineConfig } from "@playwright/test";
import { chromiumArgs } from "./test/harness/page.ts";
import { environment, switchOn } from "./test/harness/environment.ts";

// Chromium and WebKit in every gate; Firefox at integration
const engines = switchOn(environment.firefox, process.env[environment.firefox], "at integration")
  ? (["chromium", "webkit", "firefox"] as const)
  : (["chromium", "webkit"] as const);

export default defineConfig({
  testDir: ".",
  // every look table is read by test/look/look.spec.ts
  testMatch: ["test/*/*.spec.ts", "reference/*/*.spec.ts"],
  // a stylesheet npm run dist did not build from the tree as it is refused before any test
  globalSetup: "./test/harness/setup.ts",
  outputDir: process.env[environment.runDir] ?? "test-results",
  fullyParallel: true,
  forbidOnly: true,
  reporter: [["./test/harness/reporter.ts"]],
  // a hover waits for its target to take the pointer: one covered fails in seconds, not at the test's timeout
  use: { trace: "retain-on-failure", actionTimeout: 5000 },
  projects: engines.map((browserName) => ({
    name: browserName,
    use: browserName === "chromium" ? { browserName, launchOptions: { args: [...chromiumArgs] } } : { browserName },
  })),
});
