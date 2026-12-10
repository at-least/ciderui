// What a check reads: a computed property (a vendor-prefixed one under its unprefixed name, where the engine knows only
// the prefix), a box length (box-*, getBoundingClientRect's), whether the element has focus, or what the pointer finds
// at five points of its box (hit).
export interface ReadArgs {
  readonly selector: string;
  readonly pseudo: string | null;
  readonly props: readonly string[];
}

export function readValues({ selector, pseudo, props }: ReadArgs): Record<string, string> {
  const el = document.querySelector(selector);
  if (el === null) {
    throw new Error(`no element for ${selector}`);
  }
  const cs = getComputedStyle(el, pseudo);
  const box = el.getBoundingClientRect();
  const parent = (): DOMRect => {
    if (el.parentElement === null) {
      throw new Error(`${selector} has no parent to place it in`);
    }
    return el.parentElement.getBoundingClientRect();
  };
  const boxes: Record<string, () => number> = {
    "box-height": () => box.height,
    "box-width": () => box.width,
    "box-top": () => box.top,
    "box-left": () => box.left,
    "box-right": () => box.right,
    "box-x": () => box.left - parent().left,
    "box-y": () => box.top - parent().top,
  };
  const hit = (): string =>
    [
      [0.1, 0.1],
      [0.9, 0.1],
      [0.1, 0.9],
      [0.9, 0.9],
      [0.5, 0.5],
    ]
      .map(([x = 0, y = 0]) => {
        const found = document.elementFromPoint(box.left + box.width * x, box.top + box.height * y);
        return found === null ? "none" : [found.tagName.toLowerCase(), ...found.classList].join(".");
      })
      .join(" ");
  const read = (prop: string): string => {
    const length = boxes[prop];
    if (length !== undefined) {
      return `${String(length())}px`;
    }
    if (prop === "focused") {
      return String(document.activeElement === el);
    }
    if (prop === "hit") {
      return hit();
    }
    if (CSS.supports(prop, "initial")) {
      return cs.getPropertyValue(prop);
    }
    if (CSS.supports(`-webkit-${prop}`, "initial")) {
      return cs.getPropertyValue(`-webkit-${prop}`);
    }
    throw new Error(`unknown property ${prop}`);
  };
  return Object.fromEntries(props.map((prop) => [prop, read(prop)]));
}

export interface ComputeArgs {
  readonly selector: string;
  readonly pairs: readonly (readonly [prop: string, value: string])[];
}

// each token's value as the engine computes it on a block beside the target (a custom element, which no part's
// `> div` rule selects), so an em is the target's parent's
export function computeTokens({ selector, pairs }: ComputeArgs): string[] {
  const el = document.querySelector(selector);
  if (el?.parentElement == null) {
    throw new Error(`no element with a parent for ${selector}`);
  }
  const probe = document.createElement("cui-tb-probe");
  el.parentElement.append(probe);
  try {
    return pairs.map(([prop, value]) => {
      probe.style.cssText = "display: block";
      probe.style.setProperty(prop, value);
      return getComputedStyle(probe).getPropertyValue(prop);
    });
  } finally {
    probe.remove();
  }
}
