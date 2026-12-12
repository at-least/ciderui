// The pictures' verdict: the pictures a commit changes are the ones its message names, in its Pictures-changed: lines
// (decision 102). A picture is "<part>/<example> at <width>"; a line names several, comma-separated, or none. And the
// run's tally of what each example's test wrote, held to its control. No browser.

export const trailer = "Pictures-changed";

// what is compared: the base commit's pictures and HEAD's
export const sides = ["base", "head"] as const;

export type Side = (typeof sides)[number];

// a picture's name
export const pictureName = (part: string, example: string, width: number): string =>
  `${part}/${example} at ${String(width)}`;

// the pictures a commit message names, every Pictures-changed: line read wherever it stands (git reads trailers in the
// last paragraph alone, where the Gate: and Untested: lines are not); undefined where no line names any, not even none
export function named(message: string): Set<string> | undefined {
  const lines = message.split("\n").filter((line) => line.startsWith(`${trailer}:`));
  if (lines.length === 0) {
    return undefined;
  }
  return new Set(
    lines
      .flatMap((line) => line.slice(trailer.length + 1).split(","))
      .map((one) => one.trim())
      .filter((one) => one !== "" && one !== "none"),
  );
}

// the line a message writes for these pictures, sorted
export function line(changed: ReadonlySet<string>): string {
  return `${trailer}: ${changed.size === 0 ? "none" : [...changed].toSorted().join(", ")}`;
}

// what is wrong with a commit's message against the pictures changed: nothing, or how many it misses and names wrongly,
// then the line to write, the one place the names are printed
export function verdict(changed: ReadonlySet<string>, message: string): string {
  const said = named(message);
  const want = line(changed);
  if (said === undefined) {
    return `the commit names no ${trailer}: line: write ${want}`;
  }
  const unnamed = [...changed].filter((one) => !said.has(one));
  const unchanged = [...said].filter((one) => !changed.has(one));
  if (unnamed.length === 0 && unchanged.length === 0) {
    return "";
  }
  return [
    ...(unnamed.length > 0 ? [`${String(unnamed.length)} changed and not named`] : []),
    ...(unchanged.length > 0 ? [`${String(unchanged.length)} named and not changed`] : []),
    `write ${want}`,
  ].join("; ");
}

// what the pictures' spec writes of one example: its pictures compared and changed, and how many each side took
export interface Manifest {
  readonly compared: readonly string[];
  readonly changed: readonly string[];
  readonly base: number;
  readonly head: number;
}

// every example's manifest summed: how many pictures were compared and which changed, sorted; or, the control, where a
// side took none or other than each of its examples at each width, what it took against what it should have
export function tally(
  manifests: readonly Manifest[],
  examples: Readonly<Record<Side, number>>,
  widths: number,
): { readonly compared: number; readonly changed: readonly string[] } | { readonly wrong: string } {
  for (const side of sides) {
    const want = examples[side] * widths;
    const taken = manifests.reduce((sum, one) => sum + one[side], 0);
    if (want === 0 || taken !== want) {
      return { wrong: `${side} took ${String(taken)} pictures, want ${String(want)}` };
    }
  }
  return {
    compared: manifests.reduce((sum, one) => sum + one.compared.length, 0),
    changed: [...new Set(manifests.flatMap((one) => one.changed))].toSorted(),
  };
}
