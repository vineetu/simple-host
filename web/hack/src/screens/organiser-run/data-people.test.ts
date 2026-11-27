import { describe, expect, it } from "vitest";
import { applicationsOf, matchesRole, peopleOf, personBits, visibleApplications, type Application, type Person } from "./data-people";
import { linkFor, postedText, summary } from "./data-announcements";

const apps: Application[] = [
  { user_id: "a", display_name: "A", status: "pending", joined_via: "applied" },
  { user_id: "b", display_name: "B", status: "pending", joined_via: "link" },
  { user_id: "c", display_name: "C", status: "pending", joined_via: "applied" },
];

describe("people", () => {
  it("filters and sorts applications", () => {
    expect(visibleApplications(apps, { from: "link", sort: "oldest" }).map((a) => a.user_id)).toEqual(["b"]);
    expect(visibleApplications(apps, { from: "applied", sort: "newest" }).map((a) => a.user_id)).toEqual(["c", "a"]);
  });
  it("filters people by role", () => {
    const o: Person = { user_id: "x", role: "organiser" };
    expect(matchesRole(o, "Organisers")).toBe(true);
    expect(matchesRole(o, "Judges")).toBe(false);
  });
  it("reads the server's lists", () => {
    expect(applicationsOf({ applications: [{ user_id: "a", name: "Ayu", status: "waiting" }] })).toEqual([{ user_id: "a", display_name: "Ayu", email: undefined, status: "pending", joined_at: undefined, answers: undefined }]);
    expect(peopleOf({ organisers: [{ user_id: "o", name: "Siti" }], people: [{ user_id: "j", name: "Hen", role: "judge", status: "in" }] }).map((p) => [p.role, p.approval_status])).toEqual([
      ["organiser", undefined],
      ["judge", "approved"],
    ]);
  });
  it("says Applied for someone not let in", () => {
    expect(personBits({ user_id: "p", role: "participant", approval_status: "pending" }, "Wed 18 Nov")).toBe("Participant · Applied Wed 18 Nov");
    expect(personBits({ user_id: "p", role: "participant", approval_status: "rejected" }, "")).toBe("Participant · Not approved");
    expect(personBits({ user_id: "p", role: "participant", team: { name: "Lumbung" } }, "Wed 18 Nov")).toBe("Participant · Lumbung · Joined Wed 18 Nov");
  });
});

describe("announcements", () => {
  it("plain summary", () => expect(summary("See **the** [page](https://x.org/a)")).toBe("See the page"));
  it("posted line", () => {
    expect(postedText(false, {})).toEqual({ text: "Posted" });
    expect(postedText(true, { emails_queued: 0 }).bad).toBe(true);
    expect(postedText(true, { emails_queued: 1, organiser_copied: true }).text).toBe("Posted and emailed to 1 person (including a copy to you).");
  });
  it("link checks", () => {
    expect(linkFor("example.org/x", "Docs")).toEqual({ text: "[Docs](https://example.org/x)" });
    expect(linkFor("javascript:alert(1)", "")).toEqual({ error: "Use an http or https address." });
    expect(linkFor("https://a.org/(x)", "")).toEqual({ text: "https://a.org/%28x%29" });
    expect(linkFor("https://a.org", "a]b")).toEqual({ error: "Use a label without brackets or line breaks." });
  });
});
