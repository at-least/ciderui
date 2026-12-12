// The environment's variables a run in Playwright's image is told by: npm run pw and npm run pictures set them on the
// container's run (scripts/pw.ts, scripts/pictures.ts), and playwright.config.ts, the global setup (setup.ts) and the
// pictures' spec (test/pictures/) read them, each by its name here.
export const environment = {
  // a switch (switchOn): Firefox beside Chromium and WebKit, at integration
  firefox: "CIDERUI_FIREFOX",
  // the container's directory a run's output goes to, Playwright's outputDir
  runDir: "CIDERUI_RUN_DIR",
  // the container's directory of the two sides' trees npm run pictures compares, base/ and head/
  pictures: "CIDERUI_PICTURES",
  // the container's directory the pictures' spec writes its manifests and changed pictures to
  picturesOut: "CIDERUI_PICTURES_OUT",
} as const;

// a switch of the environment is on at 1, off when unset or empty, and any other value is refused (decision 69)
export function switchOn(name: string, value: string | undefined, when: string): boolean {
  if (value === undefined || value === "") {
    return false;
  }
  if (value === "1") {
    return true;
  }
  throw new Error(`${name}=${value} is refused: set it to 1 ${when}, or leave it empty`);
}
