// The tokens contract: Simple Hack's token file names exactly the shared theme tokens the
// owner app's does (the kit's primitives use these names), only the values differ.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, it } from "vitest";

function names(file: string) {
  // The two apps share a Tailwind theme contract. Static pages can have
  // additional product-specific properties outside those theme blocks.
  const css = readFileSync(join(import.meta.dirname, file), "utf8").replace(/\/\*[\s\S]*?\*\//g, "");
  const theme = css.match(/@theme[^{]*\{[^}]*\}/g)!.join("");
  return [...theme.matchAll(/(--[a-z0-9-]+)\s*:/g)].map((m) => m[1]).sort();
}

it("names the same tokens as the owner app", () => {
  expect(names("styles/tokens.css")).toEqual(names("../../host/src/styles/tokens.css"));
});
