// npm run gate: the TypeScript half's gate, in order, each step's output shown only when it fails: tsc, eslint,
// prettier, dist/ (the unit tests and the Swift kit's tests read it), the harness's unit tests, npm audit, the records
// ported from the Go records (until the Go records go), the Swift kit's gate, then the looks and sweeps in Playwright's
// image, Chromium and WebKit.
import { spawnSync } from "node:child_process";
import { playwright, root } from "./pw.ts";

interface Step {
  readonly name: string;
  readonly command: readonly [string, ...string[]];
  // what to do when the step fails, where its own output does not say
  readonly mend: string;
  // where the status alone does not say: the step passes when its output is what this wants
  readonly passes?: (stdout: string) => boolean;
}

export const steps: readonly Step[] = [
  { name: "tsc", command: ["npx", "tsc", "-p", "."], mend: "fix the types it names" },
  { name: "eslint", command: ["npx", "eslint", "--max-warnings=0", "."], mend: "fix what it names" },
  { name: "prettier", command: ["npx", "prettier", "--check", "."], mend: "npx prettier --write ." },
  { name: "dist", command: ["node", "scripts/dist.ts"], mend: "Tailwind refused a stylesheet: its error is above" },
  { name: "unit", command: ["node", "--test", "test/**/*.test.ts"], mend: "fix what the failing test names" },
  {
    name: "audit",
    command: ["npm", "audit"],
    mend: "an advisory in a package the lockfile pins: a fixed version (package.json's overrides, tried with what needs it) or the reason it stays",
  },
  {
    name: "records",
    command: ["go", "run", "./scripts/port-records"],
    mend: "a look table or a sweep reads a probe or a token the Go records do not hold",
  },
  {
    name: "records ported",
    command: [
      "git",
      "status",
      "--porcelain",
      "--",
      "reference/apple.com/records",
      "reference/asc/records",
      "reference/tracking/table.ts",
    ],
    // a record staged is a record kept: the gate runs before its commit
    passes: (stdout) => stdout.split("\n").every((line) => line === "" || line[1] === " "),
    mend: "go run ./scripts/port-records wrote the records above anew: look at the change and git add it with the table or test that reads it",
  },
  { name: "swift", command: ["swift/scripts/gate.sh"], mend: "the Swift kit's gate: its output is above" },
];

function run(step: Step): boolean {
  const started = Date.now();
  const [command, ...args] = step.command;
  // a Swift build's log runs past spawnSync's 1 MiB
  const result = spawnSync(command, args, { cwd: root, encoding: "utf8", maxBuffer: 256 * 1024 * 1024 });
  const seconds = ((Date.now() - started) / 1000).toFixed(1);
  const passed = result.status === 0 && (step.passes?.(result.stdout) ?? true);
  if (passed) {
    console.log(`gate: ${step.name} ${seconds}s`);
    return true;
  }
  if (result.error !== undefined) {
    console.error(`gate: ${step.name}: ${command} did not run: ${result.error.message}`);
    return false;
  }
  process.stdout.write(result.stdout);
  process.stderr.write(result.stderr);
  console.error(`gate: ${step.name} failed in ${seconds}s: ${step.mend}`);
  return false;
}

if (import.meta.main) {
  const started = Date.now();
  for (const step of steps) {
    if (!run(step)) {
      process.exit(1);
    }
  }
  const status = playwright([]);
  const seconds = ((Date.now() - started) / 1000).toFixed(0);
  console.log(status === 0 ? `gate: passed in ${seconds}s` : `gate: failed in ${seconds}s`);
  process.exit(status);
}
