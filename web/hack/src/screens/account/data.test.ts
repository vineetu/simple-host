import { describe, expect, it } from "vitest";
import { accountErr, ago, appRows, createErrors, keyLine, slugify, stepsFor } from "./data";
import { zoneAbbr, zoneOptions } from "@/lib/time";
import { ApiError } from "@kit/api/call";

const form = { title: "T", slug: "t-1", start: "2027-01-10", end: "", tz: "UTC", organiser: "A", org: "", email: "a@example.com", purpose: "p", n: "60" };

describe("Account", () => {
  it("keeps internal ids out of refusals", () => {
    expect(accountErr(new ApiError(409, "x", "u-abcdef12 organises an event"))).toBe("your account organises an event");
    expect(accountErr(new ApiError(0, "offline", "Cannot reach the server."))).toBe("Cannot reach the server.");
    expect(accountErr(new Error("no key"), "Could not save")).toBe("Could not save");
  });
  it("says how long ago", () => {
    const now = Date.parse("2026-11-20T10:00:00Z");
    expect(ago("2026-11-20T09:59:30Z", now)).toBe("just now");
    expect(ago("2026-11-20T09:59:00Z", now)).toBe("1 minute ago");
    expect(ago("2026-11-20T07:00:00Z", now)).toBe("3 hours ago");
    expect(ago("2026-11-18T10:00:00Z", now)).toBe("2 days ago");
    expect(ago(undefined, now)).toBe("");
  });
  it("lists apps newest first, with when they were connected", () => {
    const now = Date.parse("2026-11-20T10:00:00Z");
    const rows = appRows([{ id: "a", name: "Claude", connected_at: "2026-11-18T10:00:00Z" }, { id: "b", name: "", connected_at: "2026-11-20T09:00:00Z" }], now);
    expect(rows.map((r) => [r.name, r.line])).toEqual([
      ["An AI app", "Connected 1 hour ago"],
      ["Claude", "Connected 2 days ago"],
    ]);
  });
  it("words a key without showing it", () => {
    const now = Date.parse("2026-11-20T10:00:00Z");
    expect(keyLine({ id: "k", name: "cli", last4: "7e6f", created_at: "2026-11-18T10:00:00Z", last_used_at: null }, now)).toBe("Ends in 7e6f · made 2 days ago · never used");
  });
  it("uses the hosted directory path only on the hosted instance", () => {
    const app = { id: "claude", label: "Claude", connect: [{ html: "a", address: true }], connect_hosted: [{ html: "h" }], fallback: "f" };
    expect(stepsFor(app, "https://hack.example.org")).toEqual([{ html: "a", address: true }]);
    expect(stepsFor(app, "https://simple-hack.app")).toEqual([{ html: "h", fallback: "f" }]);
  });
});

describe("Create event", () => {
  it("makes an address from the title", () => {
    expect(slugify("Generation Girl Online Hack 2026!")).toBe("generation-girl-online-hack-2026");
    expect(slugify("  --A--  ")).toBe("a");
    expect(slugify("a".repeat(38) + " b c")).toBe("a".repeat(38));
  });
  it("checks the form field by field", () => {
    expect(createErrors(form)).toEqual({});
    expect(Object.keys(createErrors({ ...form, title: " ", slug: "", start: "", organiser: "", email: "x", purpose: "", n: "0" }))).toEqual(["title", "slug", "start", "organiser", "email", "purpose", "n"]);
    expect(createErrors({ ...form, end: "2027-01-01" }).end).toBe("It can't end before it starts.");
    expect(createErrors({ ...form, n: "100001" }).n).toBe("Expected participants must be between 1 and 100000.");
  });
  it("labels time zones with their short name and offset", () => {
    const d = new Date("2026-11-20T10:00:00Z");
    expect(zoneAbbr("Asia/Jakarta", d)).toBe("WIB");
    expect(zoneAbbr("Europe/Berlin", d)).toBe("CET");
    expect(zoneAbbr("Australia/Sydney", d)).toBe("AEDT");
    expect(zoneOptions("Asia/Jakarta", d).find((z) => z.zone === "Asia/Jakarta")?.label).toBe("Asia/Jakarta · WIB, UTC+7");
    expect(zoneOptions("Mars/Base", d).some((z) => z.zone === "Mars/Base")).toBe(true);
  }, 30000);
});
