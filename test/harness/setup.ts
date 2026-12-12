// Playwright's global setup: a run refuses stylesheets npm run dist did not build from the tree's sources as they are
// now (built.ts), before any test reads one. npm run pw builds them first; a run started otherwise may find them stale.
import { refuseStale } from "./built.ts";
import { environment } from "./environment.ts";

export default function setup(): void {
  // npm run pictures reads each side's dist/ from git (test/pictures/), none of the tree's
  if (process.env[environment.pictures] === undefined) {
    refuseStale();
  }
}
