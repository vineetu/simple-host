// Sign-in's plain logic: where to go afterwards (?next, kept in both
// storages for 30 minutes so a Google return still has it), which ways in
// this install offers, and the one sentence for each refusal.
import type { ApiError } from "@kit/api/call";
import { safeNext } from "@/lib/session";

const NEXT_KEY = "sh-hack-next";

function saveNext(path: string) {
  try {
    sessionStorage.setItem(NEXT_KEY, path);
  } catch {
    /* storage blocked */
  }
  try {
    localStorage.setItem(NEXT_KEY, JSON.stringify({ path, exp: Date.now() + 30 * 60 * 1000 }));
  } catch {
    /* storage blocked */
  }
}

function storedNext(): string {
  let n = "";
  try {
    n = sessionStorage.getItem(NEXT_KEY) || "";
  } catch {
    /* storage blocked */
  }
  const p = safeNext(n);
  if (p) return p;
  try {
    const raw = localStorage.getItem(NEXT_KEY);
    if (!raw) return "";
    const o = JSON.parse(raw) as { path?: string; exp?: number } | null;
    if (!o || !((o.exp || 0) > Date.now())) {
      localStorage.removeItem(NEXT_KEY);
      return "";
    }
    return safeNext(o.path || "");
  } catch {
    return "";
  }
}

/** readNext is ?next (or the stored one), stored again so a Google return still has it. */
export function readNext(search: string = location.search): string {
  const n = safeNext(new URLSearchParams(search).get("next") || "") || storedNext();
  if (n) saveNext(n);
  return n;
}

/** consumeNext is readNext, then forgets it (it is used once). */
export function consumeNext(search: string = location.search): string {
  const n = readNext(search);
  try {
    sessionStorage.removeItem(NEXT_KEY);
  } catch {
    /* storage blocked */
  }
  try {
    localStorage.removeItem(NEXT_KEY);
  } catch {
    /* storage blocked */
  }
  return n;
}

/** Ways is how else this install signs people in, beside the emailed code (the server fills the page's meta tags). */
export type Ways = { google: boolean; company: string; reviewer: boolean };

export function ways(doc: Pick<Document, "querySelector"> = document): Ways {
  const meta = (name: string) => (doc.querySelector(`meta[name="${name}"]`)?.getAttribute("content") || "").trim();
  return { google: meta("sh-google") === "1", company: meta("sh-company"), reviewer: meta("sh-review") === "1" };
}

const EMAIL_RE = /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/;
export const validEmail = (s: string) => EMAIL_RE.test(s.trim());
export const digits = (s: string) => s.replace(/\D/g, "").slice(0, 6);
export function isGmail(email: string): boolean {
  const e = email.trim().toLowerCase();
  const d = e.slice(e.lastIndexOf("@") + 1);
  return e.includes("@") && (d === "gmail.com" || d === "googlemail.com");
}
export const gmailURL = (ua = navigator.userAgent) =>
  /Android/i.test(ua) ? "intent://#Intent;scheme=googlegmail;package=com.google.android.gm;S.browser_fallback_url=https%3A%2F%2Fmail.google.com%2Fmail%2F;end" : "https://mail.google.com/mail/";

export const BAD_EMAIL = "That email address does not look right.";
const NETWORK = "Could not reach Simple Hack. Check your connection.";

/** message is the one sentence for a sign-in refusal: the platform's own fix, or ours when the server was not reached. */
export function message(err: unknown): string {
  const e = (err || {}) as Partial<ApiError> & { message?: string };
  if (e.status === 0 || /network|failed to fetch|load failed/i.test(String(e.message || ""))) return NETWORK;
  if ((e.status ?? 0) >= 500) return "Something went wrong. Try again.";
  return e.message || "Something went wrong. Try again.";
}

/** landing is where a signed-in person goes with no ?next: their one current event, else Your events. */
export function landing(events: { slug: string; role: string; stage: string; taken_down?: boolean }[], home: (role: string, slug: string) => string): string {
  const current = events.filter((e) => e.stage !== "archived" && !e.taken_down);
  return current.length === 1 ? home(current[0].role, current[0].slug) : "/events";
}
