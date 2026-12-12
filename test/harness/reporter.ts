import type { FullResult, Reporter, Suite, TestCase, TestResult } from "@playwright/test/reporter";

const slowestShown = 3;

// the spec a test is declared from, from the root: every look table's is test/look/look.spec.ts
function fileOf(test: TestCase): string {
  let suite: Suite | undefined = test.parent;
  while (suite !== undefined && suite.type !== "file") {
    suite = suite.parent;
  }
  return suite?.title ?? test.location.file;
}

export interface Tally {
  readonly passed: number;
  readonly failed: number;
  readonly skipped: number;
  // each file's tests' time (a look table's, its part's), in ms
  readonly files: ReadonlyMap<string, number>;
  readonly ms: number;
  readonly status: FullResult["status"];
}

// the run's one line: its counts, a skip only where there was one, its time and its slowest files
export function summary(tally: Tally): string {
  const slowest = [...tally.files]
    .sort(([, a], [, b]) => b - a)
    .slice(0, slowestShown)
    .map(([file, ms]) => `${file} ${(ms / 1000).toFixed(1)}s`)
    .join(", ");
  const skipped = tally.skipped > 0 ? `, ${String(tally.skipped)} skipped` : "";
  return `\npw: ${String(tally.passed)} passed, ${String(tally.failed)} failed${skipped} in ${(tally.ms / 1000).toFixed(1)}s (${tally.status}); slowest: ${slowest}`;
}

// a string as one word of a POSIX shell's command line
const shellWord = (text: string): string => (/^[\w./:=@-]+$/.test(text) ? text : `'${text.replaceAll("'", `'\\''`)}'`);

// the command that runs a failed test again alone: its file, its project and its title as -g's regular expression,
// anchored at both ends of the title in the line Playwright matches (the file, then the title, a space between), so
// neither a case whose title another's starts nor one whose title ends another's is run too (btn's and console-btn's)
export function rerun(file: string, project: string, title: string): string {
  return `npm run pw -- ${shellWord(file)} --project=${shellWord(project)} -g ${shellWord(alone(title))}`;
}

// -g's regular expression of a test's title alone
export function alone(title: string): string {
  return ` ${title.replaceAll(/[.*+?^${}()|[\]\\]/g, "\\$&")}$`;
}

// a failure as it comes, its rerun and its trace, then one line: the counts, the time and the slowest files
export default class Quiet implements Reporter {
  private passed = 0;
  private failed = 0;
  private skipped = 0;
  private readonly files = new Map<string, number>();

  onTestEnd(test: TestCase, result: TestResult): void {
    const file = fileOf(test);
    // timed by its file and its describe's titles: a look case by test/look/look.spec.ts and its part
    const timed = [file, ...test.titlePath().slice(3, -1)].join(" ");
    this.files.set(timed, (this.files.get(timed) ?? 0) + result.duration);
    if (result.status === "skipped") {
      this.skipped++;
      return;
    }
    if (result.status === test.expectedStatus) {
      this.passed++;
      return;
    }
    this.failed++;
    const project = test.parent.project()?.name ?? "";
    console.log(`\n✘ [${project}] ${test.title} (${file})`);
    for (const error of result.errors) {
      console.log(error.message ?? error.value ?? "");
    }
    console.log(`rerun: ${rerun(file, project, test.title)}`);
    for (const trace of result.attachments.filter((one) => one.name === "trace" && one.path !== undefined)) {
      console.log(`trace: ${trace.path ?? ""} (the container's; npx playwright show-trace reads it)`);
    }
  }

  onError(error: { message?: string }): void {
    this.failed++;
    console.log(error.message ?? "an error outside any test");
  }

  onEnd(result: FullResult): void {
    console.log(
      summary({
        passed: this.passed,
        failed: this.failed,
        skipped: this.skipped,
        files: this.files,
        ms: result.duration,
        status: result.status,
      }),
    );
  }
}
