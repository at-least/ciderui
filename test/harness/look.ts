// What a look table imports, and nothing else: look(), the four wants, and the types a table names a shared value by.
// A table is a value, `export const table = look(import.meta.dirname, [...])`, which tables.ts finds by its file.
export { look } from "./plan.ts";
export type { Check, Input } from "./plan.ts";
export { asc, kit, record, tb } from "./want.ts";
export type { Wanted } from "./want.ts";
