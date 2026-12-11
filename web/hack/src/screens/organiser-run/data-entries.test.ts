import { describe, expect, it } from "vitest";
import { joinAnd, labelList, progress, rowAction, siteWords, status, submitStatus, type EntryItem } from "./data-entries";

const e = (o: Partial<EntryItem> = {}): EntryItem => ({ team: { slug: "t", name: "T" }, ...o });

describe("entries words", () => {
  it("names the status, excluded first", () => {
    expect(status(e({ excluded: true, status: "ready" })).label).toBe("Excluded");
    expect(status(e({ status: "ready" })).label).toBe("Ready");
    expect(status(e({ incomplete: true, status: "incomplete", title: "x" })).label).toBe("Incomplete");
    expect(status(e({ status: "missing" })).label).toBe("Missing");
  });
  it("distinguishes saved and untouched entries on either side of the deadline", () => {
    const ev = { slug: "night", title: "Night", stage: "building" } as const;
    const updated_at = "2026-11-19T09:25:00Z";
    for (const past_deadline of [false, true]) {
      expect(submitStatus(e({ past_deadline, updated_at, missing: ["video_url"] }), ev)).toBe("Saved, not submitted");
      expect(submitStatus(e({ past_deadline, updated_at, status: "ready" }), ev)).toBe("Saved, not submitted");
      expect(submitStatus(e({ past_deadline }), ev)).toBe("Not submitted yet");
      expect(submitStatus(e({ past_deadline, updated_at, submitted_at: updated_at }), ev)).toMatch(/^Submitted /);
    }
  });
  it("says what is missing", () => {
    expect(progress(e({ missing: ["video_url", "one_of", "zz"] }))).toBe("Missing: a video link, a video or website, zz");
    expect(progress(e({ title: "x" }))).toBe("Nothing missing");
    expect(progress(e())).toBe("No entry yet");
  });
  it("offers include for excluded, exclude for incomplete, nothing otherwise", () => {
    expect(rowAction(e({ excluded: true, incomplete: true }))).toBe("include");
    expect(rowAction(e({ incomplete: true }))).toBe("exclude");
    expect(rowAction(e({ status: "ready" }))).toBeNull();
  });
  it("words the site", () => {
    expect(siteWords(e())).toBe("No site yet");
    expect(siteWords(e({ site_exists: true }))).toBe("Site live");
    expect(siteWords(e({ site_exists: true, site_taken_down: true }))).toBe("Site taken down");
  });
  it("joins", () => {
    expect(joinAnd([])).toBe("");
    expect(joinAnd(labelList(["title"]))).toBe("project name");
    expect(joinAnd(["a", "b", "c"])).toBe("a, b and c");
  });
});
