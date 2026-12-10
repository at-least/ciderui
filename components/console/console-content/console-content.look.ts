import { kit, look, tb } from "../../../test/harness/look.ts";
import { tokens } from "../../../reference/asc/records/tokens.ts";

const content = ".cui-console-content";
const room = "the sidebar's room dropped in the column (the toolkit's sidebar stands at the window's edge)";

look(import.meta.dirname, [
  {
    name: "content wide",
    example: "content",
    widths: [1920, 1440, 1024],
    checks: [
      {
        target: content,
        want: tb(tokens, {
          "max-width": "component-Content-legacy-maxWidth",
          "padding-left": "component-Content-legacy-xl-paddingInline",
          "padding-right": "component-Content-legacy-xl-paddingInline",
          "column-gap": "space-spacer-30",
        }),
      },
      {
        target: content,
        want: kit(
          "centered at its widest; the sidebar's 225px (App Store Connect's menu: analytics menu.item) beside the page",
          {
            "box-left": { 1920: "240px", 1440: "0px", 1024: "0px" },
            "grid-template-columns": { 1920: "225px 1105px", 1440: "225px 1105px", 1024: "225px 689px" },
          },
        ),
      },
      {
        target: `${content} .cui-console-menu-item[aria-current]`,
        want: kit("the sidebar's items flush with the column, as the analytics menu's are", {
          "box-left": { 1920: "280px", 1440: "40px", 1024: "40px" },
          "box-width": "225px",
        }),
      },
      {
        target: `${content} main`,
        want: kit("the page 30px past the sidebar's column", {
          "box-left": { 1920: "535px", 1440: "295px", 1024: "295px" },
        }),
      },
      {
        target: `${content} .cui-console-sidebar-header`,
        want: kit(room, { "padding-left": "0px", "padding-right": "0px" }),
      },
      {
        target: `${content}-main`,
        want: kit(
          "the page 32px under the window's top and 64px over its foot: crashcart's and totality's own (pt-8, pb-16), App Store Connect's unread",
          { "padding-top": "32px", "padding-bottom": "64px" },
        ),
      },
      {
        target: `${content} .cui-console-sidebar-body`,
        want: kit(room, { "padding-left": "0px", "padding-right": "0px" }),
      },
    ],
  },
  {
    name: "content tablet",
    example: "content",
    widths: [1023, 640],
    checks: [
      {
        target: content,
        want: tb(tokens, {
          "padding-left": "component-Content-legacy-md-paddingInline",
          "padding-right": "component-Content-legacy-md-paddingInline",
        }),
      },
      {
        target: content,
        want: kit("one column below 1024px: the sidebar is a sheet there", { display: "block" }),
      },
      { target: `${content} .cui-console-sidebar`, want: kit("the closed sheet", { display: "none" }) },
    ],
  },
  {
    name: "content phone",
    example: "content",
    widths: [639, 390],
    checks: [
      {
        target: content,
        want: tb(tokens, {
          "padding-left": "component-Content-legacy-sm-paddingInline",
          "padding-right": "component-Content-legacy-sm-paddingInline",
        }),
      },
    ],
  },
  {
    name: "content rhythm",
    example: "rhythm",
    widths: [1200, 390],
    checks: [
      {
        target: `${content}-main`,
        want: kit(
          "the page's head and its sections 40px apart, the room crashcart and totality each wrote (gap-10); a grid, so a part the page hides leaves no room",
          { display: "grid", "row-gap": "40px" },
        ),
      },
      {
        target: `${content}-main > .cui-console-section:last-child`,
        want: kit("the second section 40px under the first", { "box-y": { 1200: "240px", 390: "246px" } }),
      },
    ],
  },
  {
    name: "content open",
    example: "content",
    widths: [390],
    checks: [
      {
        target: `${content}-main > .cui-console-sidebar-open`,
        want: kit("the sheet's button its own size, not the column's", {
          "justify-self": "start",
          "box-width": "16px",
        }),
      },
      { target: `${content}-main > header`, want: kit("40px under the button", { "box-y": "102px" }) },
    ],
  },
]);
