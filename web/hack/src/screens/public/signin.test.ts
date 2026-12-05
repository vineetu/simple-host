import { beforeEach, describe, expect, it } from "vitest";
import { ApiError } from "@kit/api/call";
import { consumeNext, digits, isGmail, landing, message, readNext, ways } from "./signin";

// The browser parts the logic reads (the tests run in node).
class MemoryStorage {
  private m = new Map<string, string>();
  getItem = (k: string) => this.m.get(k) ?? null;
  setItem = (k: string, v: string) => void this.m.set(k, String(v));
  removeItem = (k: string) => void this.m.delete(k);
  clear = () => this.m.clear();
}
const g = globalThis as Record<string, unknown>;
g.localStorage = new MemoryStorage();
g.sessionStorage = new MemoryStorage();
g.location = new URL("https://simple-hack.app/signin");

beforeEach(() => {
  localStorage.clear();
  sessionStorage.clear();
});

describe("sign-in refusals", () => {
  it("says the platform's own fix", () => {
    expect(message(new ApiError(401, "bad_code", "This code is wrong or has run out. Ask for a new one."))).toBe("This code is wrong or has run out. Ask for a new one.");
  });
  it("words a server that was not reached, or failed", () => {
    expect(message(new ApiError(0, "network", "Failed to fetch"))).toBe("Could not reach Simple Hack. Check your connection.");
    expect(message(new ApiError(502, "error", "Something went wrong. Try again."))).toBe("Something went wrong. Try again.");
  });
});

describe("where sign-in goes afterwards", () => {
  it("keeps ?next across the Google round trip and uses it once", () => {
    expect(readNext("?next=%2Fe%2Fx%2Fteam")).toBe("/e/x/team");
    expect(readNext("")).toBe("/e/x/team");
    expect(consumeNext("")).toBe("/e/x/team");
    expect(readNext("")).toBe("");
  });
  it("refuses another origin", () => {
    expect(readNext("?next=https%3A%2F%2Fevil.example%2F")).toBe("");
    expect(readNext("?next=%2F%2Fevil.example")).toBe("");
  });
  it("opens the one current event, else Your events", () => {
    const home = (r: string, s: string) => `/e/${s}/${r}`;
    expect(landing([{ slug: "a", role: "participant", stage: "building" }, { slug: "b", role: "judge", stage: "archived" }], home)).toBe("/e/a/participant");
    expect(landing([{ slug: "a", role: "participant", stage: "building" }, { slug: "b", role: "judge", stage: "judging" }], home)).toBe("/events");
    expect(landing([], home)).toBe("/events");
  });
});

describe("what the card offers", () => {
  const doc = (tags: Record<string, string>) => ({ querySelector: (sel: string) => {
    const name = /name="([^"]+)"/.exec(sel)?.[1] || "";
    return name in tags ? ({ getAttribute: () => tags[name] } as unknown as Element) : null;
  } });
  it("reads the sign-in methods offered by the page", () => {
    expect(ways(doc({}))).toEqual({ google: false, company: "", reviewer: false });
    expect(ways(doc({ "sh-google": "1", "sh-company": "Acme SSO", "sh-review": "1" }))).toEqual({ google: true, company: "Acme SSO", reviewer: true });
  });
  it("helps with the code", () => {
    expect(digits("12 34-56 7")).toBe("123456");
    expect(isGmail("A@GoogleMail.com")).toBe(true);
    expect(isGmail("a@example.com")).toBe(false);
  });
});
