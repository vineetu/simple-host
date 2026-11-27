import { describe, expect, it } from "vitest";
import { fieldsEqual, impactLine, receiverName, testLine, withIds } from "./settings";

describe("settings logic", () => {
  it("compares rules, a missing line being optional", () => {
    expect(fieldsEqual({ a: "optional" }, {})).toBe(true);
    expect(fieldsEqual({ a: "required" }, {})).toBe(false);
  });
  it("says what a rule change does", () => {
    expect(impactLine([])).toBe("");
    expect(impactLine(["Akar", "Sungai"])).toBe("Akar and Sungai are now missing something you ask for. Their entries will be marked Incomplete at the deadline unless they add it.");
  });
  it("gives new questions unused ids", () => {
    expect(withIds([{ id: "q2", prompt: "a", required: false }, { id: "", prompt: "b", required: true }, { id: "", prompt: "c", required: false }]).map((q) => q.id)).toEqual(["q2", "q1", "q3"]);
  });
  it("names webhooks and test results", () => {
    expect(receiverName({ id: "1", url: "https://hooks.example.com/x" })).toBe("hooks.example.com");
    expect(receiverName({ id: "1", source: "mcp" })).toBe("Connected app");
    expect(testLine({ delivered: false, result: "timeout", status: 0 })).toBe("Receiver took too long.");
    expect(testLine({ delivered: true, status: 200 })).toBe("Test delivered (HTTP 200).");
  });
});
