import { expect, test } from "vitest";
import { changes, rowFields, summary, valueText, parseValue, filePath } from "./saved";

const booking = { id: 42, name: "Meera", note: null, phone: "0012", status: "New", visitor_id: "v73", created_at: "today", updated_at: null };

test("edits and Undo touch only changed ordinary fields, including previously null notes", () => {
  expect(changes(booking, { ...booking, note: "Lunch", id: "99", phone: "0012", visitor_id: "changed", created_at: "", updated_at: "" })).toEqual({
    patch: { note: "Lunch" }, before: { note: null },
  });
});

test("adding a row leaves defaults and automatic fields to the service", () => {
  expect(changes({}, { id: "4", visitor_id: "v", created_at: "today", updated_at: "now", phone: "0012", note: "" }).patch).toEqual({ phone: "0012" });
});

test("a summary reserves a place for status and skips a missing title", () => {
  expect(summary({ ...booking, name: "", note: "Lunch" })).toEqual(["note", "name", "status"]);
  expect(rowFields(booking)).toEqual(["name", "note", "phone", "status"]);
});

test("plain text stays exact and JSON keeps its type through editing", () => {
  for (const s of ['{"open":1}', "0012", "true", "  hello  "]) expect(parseValue(s, false)).toBe(s);
  for (const v of [null, false, 4, ["x"], { open: 1 }]) expect(parseValue(valueText(v, true), true)).toEqual(v);
  expect(() => parseValue("{", true)).toThrow();
});

test("store links preserve folders and escape the full name as data", () => {
  expect(filePath("photos/a #1?.png")).toBe("photos/a%20%231%3F.png");
  expect(filePath(" ")).toBe("%20");
  for (const bad of ["", "../x", "/x", "a//b", "a/.", "a\\b"]) expect(filePath(bad)).toBeNull();
});
