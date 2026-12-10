export type Styles = Readonly<Record<string, string>>;

export interface ProbeAt {
  readonly styles: Styles;
  readonly states: Readonly<Record<string, Styles>>;
  readonly box?: { readonly width: number; readonly height: number; readonly top?: number; readonly left?: number };
}

// a page of apple.com as reference/apple.com's probe read it, its probes at each width they were read at
export interface ApplePage {
  readonly file: string;
  readonly name: string;
  readonly url: string;
  readonly browser: string;
  readonly date: string;
  readonly probes: Readonly<Record<string, Readonly<Partial<Record<number, ProbeAt>>>>>;
}
