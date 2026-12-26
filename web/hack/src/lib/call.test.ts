// The browser keeps no key: calls ride on the platform's session cookie with
// X-SH-CSRF, never X-API-Key, and the old app's key is dropped.
import { beforeEach, describe, expect, it } from "vitest";
import { hackCall } from "./call";
import { dropOldKey } from "./session";

class MemoryStorage {
  private m = new Map<string, string>();
  get length() {
    return this.m.size;
  }
  key = (i: number) => [...this.m.keys()][i] ?? null;
  getItem = (k: string) => this.m.get(k) ?? null;
  setItem = (k: string, v: string) => void this.m.set(k, String(v));
  removeItem = (k: string) => void this.m.delete(k);
  clear = () => this.m.clear();
}
const g = globalThis as Record<string, unknown>;
g.localStorage = new MemoryStorage();
g.sessionStorage = new MemoryStorage();
const went: string[] = [];
g.window = g;
g.location = { origin: "https://simple-hack.app", pathname: "/events", search: "", hash: "", assign: (u: string) => went.push(u) };

type Sent = { path: string; init: RequestInit };
let sent: Sent[] = [];
const answer = (status: number, body: unknown) => {
  g.fetch = async (path: string, init: RequestInit) => {
    sent.push({ path, init });
    return new Response(JSON.stringify(body), { status });
  };
};

beforeEach(() => {
  sent = [];
  went.length = 0;
  localStorage.clear();
});

describe("calls", () => {
  it("send the session cookie and X-SH-CSRF, never a key", async () => {
    localStorage.setItem("apiKey", "sh_old_key");
    answer(200, { ok: true });
    await hackCall()("POST", "/v1/hack/events", { title: "x" });
    const h = sent[0].init.headers as Record<string, string>;
    expect(sent[0].init.credentials).toBe("same-origin");
    expect(h["X-SH-CSRF"]).toBe("1");
    expect(Object.keys(h).map((k) => k.toLowerCase())).not.toContain("x-api-key");
  });
  it("read the platform's {code, fix}", async () => {
    answer(409, { code: "name_taken", fix: "Pick another name." });
    await expect(hackCall()("POST", "/v1/hack/events", {})).rejects.toMatchObject({ status: 409, code: "name_taken", message: "Pick another name." });
  });
  it("send a signed-out person to sign in", async () => {
    answer(401, { code: "sign_in", fix: "Sign in first." });
    await expect(hackCall()("GET", "/v1/hack/events")).rejects.toMatchObject({ status: 401 });
    expect(went).toEqual(["/signin?next=%2Fevents"]);
  });
});

describe("the browser", () => {
  it("keeps no key after the old app's is dropped", () => {
    localStorage.setItem("apiKey", "sh_old_key");
    dropOldKey();
    for (let i = 0; i < localStorage.length; i++) expect(localStorage.getItem(localStorage.key(i)!)).not.toMatch(/^sh_/);
    expect(localStorage.getItem("apiKey")).toBeNull();
  });
});

it("returns to the server gate when the admin session or operator role is lost", async () => {
  const previous = g.location;
  let reloads = 0;
  g.location = { pathname: "/admin", reload: () => reloads++ };
  try {
    for (const status of [401, 403]) {
      answer(status, { code: status === 403 ? "operator_only" : "sign_in" });
      await expect(hackCall()("GET", "/v1/admin/overview")).rejects.toMatchObject({ status });
    }
    expect(reloads).toBe(2);
    expect(went).toEqual([]);
  } finally {
    g.location = previous;
  }
});
