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
