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
    const slowest = [...this.files]
      .sort(([, a], [, b]) => b - a)
      .slice(0, slowestShown)
      .map(([file, ms]) => `${file} ${(ms / 1000).toFixed(1)}s`)
      .join(", ");
    const skipped = this.skipped > 0 ? `, ${String(this.skipped)} skipped` : "";
    console.log(
      `\npw: ${String(this.passed)} passed, ${String(this.failed)} failed${skipped} in ${(result.duration / 1000).toFixed(1)}s (${result.status}); slowest: ${slowest}`,
    );
  }
}
