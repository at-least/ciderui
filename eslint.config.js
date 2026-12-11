import js from "@eslint/js";
import { defineConfig } from "eslint/config";
import tseslint from "typescript-eslint";

// the .js under reference/ are scripts a probe puts into a page
export default defineConfig(
  {
    ignores: ["node_modules/", "swift/", ".build/", "test-results/", "dist/", "zola/", "reference/**/*.js"],
  },
  js.configs.recommended,
  tseslint.configs.strictTypeChecked,
  {
    languageOptions: { parserOptions: { projectService: { allowDefaultProject: ["eslint.config.js"] } } },
    rules: {
      "@typescript-eslint/consistent-type-assertions": ["error", { assertionStyle: "never" }],
      "no-restricted-syntax": [
        "error",
        {
          selector: "ExportDefaultDeclaration",
          message: "a named export, so each importer uses the one name and a search finds every use",
        },
      ],
      "no-restricted-properties": [
        "error",
        {
          property: "newCDPSession",
          message: "a state is put on by real input (decision 102), not forced through the DevTools protocol",
        },
      ],
    },
  },
  { files: ["eslint.config.js"], extends: [tseslint.configs.disableTypeChecked] },
  // Playwright reads its configuration and a reporter as a module's default export, and ESLint its configuration
  {
    files: ["playwright.config.ts", "test/harness/reporter.ts", "eslint.config.js"],
    rules: { "no-restricted-syntax": "off" },
  },
  // apple.com's probe forces a state on apple.com's own page, where no real input reaches it (a link's :focus-visible
  // with no keyboard path to it, a frame's element), and taps through Chromium's touch events: a record, not a check
  { files: ["reference/apple.com/probe.ts"], rules: { "no-restricted-properties": "off" } },
  // node:test's test() returns a promise its runner awaits
  { files: ["**/*.test.ts"], rules: { "@typescript-eslint/no-floating-promises": "off" } },
);
