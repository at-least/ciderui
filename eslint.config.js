import js from "@eslint/js";
import { defineConfig } from "eslint/config";
import tseslint from "typescript-eslint";

// the .js under reference/ and test/axe are scripts the Go probes and tests put into a page
export default defineConfig(
  {
    ignores: [
      "node_modules/",
      "swift/",
      ".build/",
      "test-results/",
      "dist/",
      "zola/",
      "reference/**/*.js",
      "test/axe/*.mjs",
    ],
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
  // node:test's test() returns a promise its runner awaits
  { files: ["**/*.test.ts"], rules: { "@typescript-eslint/no-floating-promises": "off" } },
);
