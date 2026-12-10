import type { FullResult, Reporter, Suite, TestCase, TestResult } from "@playwright/test/reporter";

const slowestShown = 3;

// the spec or look file a test is declared from: a look's test() is called in test/harness/look.ts, its location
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
  // each file's tests' time, in ms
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

// a failure as it comes, then one line: the counts, the time and the slowest files
export default class Quiet implements Reporter {
  private passed = 0;
  private failed = 0;
  private skipped = 0;
  private readonly files = new Map<string, number>();

  onTestEnd(test: TestCase, result: TestResult): void {
    const file = fileOf(test);
    this.files.set(file, (this.files.get(file) ?? 0) + result.duration);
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
