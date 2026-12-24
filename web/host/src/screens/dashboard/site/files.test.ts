import { expect, test } from "vitest";
import { filePage, filePath, uploadError } from "./published";

test("search all paths before paging and keep the last available page after removal", () => {
  const paths = Array.from({ length: 51 }, (_, i) => ({ path: "items/" + i + ".png", bytes: 1 }));
  expect(filePage(paths, "ITEMS/50", 0).rows).toEqual(paths.slice(50));
  expect(filePage(paths, "", 1).rows).toEqual(paths.slice(50));
  expect(filePage(paths.slice(1), "", 1).rows).toHaveLength(50);
  expect(filePath("images/A #1?.png")).toBe("/files/images/A%20%231%3F.png");
});

test("the published result needs a root home page even when replacing a folder", () => {
  const folder = [{ name: "index.html", webkitRelativePath: "site/sub/index.html" }] as File[];
  expect(uploadError(folder, false)).toBeTruthy();
  expect(uploadError(folder, true)).toBe("");
  expect(uploadError([{ name: "index.html", webkitRelativePath: "site/index.html" }] as File[], false)).toBe("");
  expect(uploadError([], true)).toBeTruthy();
});
