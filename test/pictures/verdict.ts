// The pictures' verdict: the pictures a commit changes are the ones its message names, in its Pictures-changed: lines
// (decision 102). A picture is "<part>/<example> at <width>"; a line names several, comma-separated, or none. No browser.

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

// what is wrong with a commit's message against the pictures changed: nothing, or why and the line to write
export function verdict(changed: ReadonlySet<string>, message: string): string {
  const said = named(message);
  const want = line(changed);
  if (said === undefined) {
    return `the commit names no ${trailer}: line: write ${want}`;
  }
  const unnamed = [...changed].filter((one) => !said.has(one)).toSorted();
  const unchanged = [...said].filter((one) => !changed.has(one)).toSorted();
  if (unnamed.length === 0 && unchanged.length === 0) {
    return "";
  }
  return [
    ...(unnamed.length > 0 ? [`changed and not named: ${unnamed.join(", ")}`] : []),
    ...(unchanged.length > 0 ? [`named and not changed: ${unchanged.join(", ")}`] : []),
    `write ${want}`,
  ].join("; ");
}
