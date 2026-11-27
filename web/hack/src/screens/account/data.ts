// Account and Create event: the plain logic (account.js, connect-steps.js,
// organiser-create-event.js, _orgA-util.js), kept free of React for the tests.
import type { ApiError } from "@kit/api/call";
import type { App, Key } from "@/lib/client/me";
import type { ConnectApp, ConnectStep } from "@/lib/client/hack";

/** site is where this app runs. The catalogue pins it so its pictures do not depend on the port it is served from. */
export const site = {
  origin: () => location.origin,
  /** The host event addresses live under (location.host: a self-hosted install's own domain). */
  host: () => location.host,
};

/** The words the old screens show for the codes these two screens can meet (ui.js ERROR_MESSAGES). */
export const CODES: Record<string, string> = {
  invalid_name: "Use 3 to 39 lowercase letters, numbers or hyphens. It can't start or end with a hyphen.",
  name_reserved: "That name is reserved.",
  name_taken: "That name is already in use.",
  name_check_unavailable: "Could not check whether this name is free. Try again.",
  rate_limited: "Too many changes at once. Wait a moment and try again.",
  invalid_display_name: "Enter your name on one line, without special formatting.",
  invalid_request: "Something in that request wasn't right. Reload and try again.",
};

/** errText is the line to show for a refusal: a known code's words, else the server's own sentence. */
export function errText(e: unknown, fallback = "Something went wrong."): string {
  const err = e as Partial<ApiError>;
  if (err?.code && CODES[err.code]) return CODES[err.code];
  return err?.message || fallback;
}

/** accountErr is a refusal's sentence with internal ids taken out (account.js accountErr). */
export function accountErr(e: unknown, fallback = "Something went wrong"): string {
  const err = e as Partial<ApiError>;
  const msg = (err?.status ?? 0) > 0 && err?.message ? err.message : err?.status === 0 ? "Cannot reach the server." : fallback;
  return msg.replace(/\bu-[0-9a-f]{4,}\b/gi, "your account");
}

/** ago is "just now", "5 minutes ago", "2 hours ago", "3 days ago" (account.js connectAgoText). */
export function ago(iso: string | undefined, now = Date.now()): string {
  if (!iso) return "";
  const diff = now - new Date(iso).getTime();
  if (!Number.isFinite(diff)) return "";
  if (diff < 60000) return "just now";
  const m = Math.floor(diff / 60000);
  if (m < 60) return m + " minute" + (m === 1 ? "" : "s") + " ago";
  const h = Math.floor(m / 60);
  if (h < 24) return h + " hour" + (h === 1 ? "" : "s") + " ago";
  const d = Math.floor(h / 24);
  return d + " day" + (d === 1 ? "" : "s") + " ago";
}

/** appRows is the connected AI apps, most recently connected first, each with its line. */
export function appRows(list: App[], now = Date.now()): { app: App; name: string; line: string }[] {
  const at = (a: App) => new Date(a.connected_at || 0).getTime() || 0;
  return list
    .slice()
    .sort((a, b) => at(b) - at(a))
    .map((app) => {
      const when = ago(app.connected_at, now);
      return { app, name: app.name || "An AI app", line: when ? "Connected " + when : "" };
    });
}

/** keyLine is a named key's line: its last four characters, when it was made and last used. */
export function keyLine(k: Key, now = Date.now()): string {
  const parts = ["Ends in " + k.last4];
  const made = ago(k.created_at, now);
  if (made) parts.push("made " + made);
  const used = ago(k.last_used_at || undefined, now);
  parts.push(used ? "last used " + used : "never used");
  return parts.join(" · ");
}

/** stepsFor is one app's connect steps: the hosted directory path on the hosted instance, with the by-address fallback after it (connect-steps.js). */
export function stepsFor(app: ConnectApp, origin: string): (ConnectStep & { fallback?: string })[] {
  const hosted = origin === "https://simple-hack.app";
  const steps: (ConnectStep & { fallback?: string })[] = ((hosted && app.connect_hosted) || app.connect || []).map((s) => ({ ...s }));
  if (hosted && app.fallback && steps.length) steps[steps.length - 1].fallback = app.fallback;
  return steps;
}

// ---- Create event ----

/** slugify turns a title into an address: lowercase letters, numbers and single hyphens, at most 39. */
export function slugify(s: string, limit = 39): string {
  return String(s || "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, limit)
    .replace(/-+$/g, "");
}

export type CreateForm = {
  title: string;
  slug: string;
  start: string;
  end: string;
  tz: string;
  organiser: string;
  org: string;
  email: string;
  purpose: string;
  n: string;
};

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

/** createErrors is what is wrong with the form, field by field, in plain words (checked as it is submitted). */
export function createErrors(f: CreateForm): Partial<Record<keyof CreateForm, string>> {
  const e: Partial<Record<keyof CreateForm, string>> = {};
  if (!f.title.trim()) e.title = "Give the event a title.";
  if (!f.slug.trim()) e.slug = "Choose an address.";
  if (!f.start) e.start = "Choose the day it starts.";
  else if (f.end && f.end < f.start) e.end = "It can't end before it starts.";
  if (!f.organiser.trim()) e.organiser = "Enter your name.";
  if (!f.email.trim()) e.email = "Enter an email people can contact you on.";
  else if (!EMAIL.test(f.email.trim())) e.email = "That email address does not look right.";
  if (!f.purpose.trim()) e.purpose = "Say in a line or two what the event is for.";
  const n = f.n.trim();
  if (!/^[1-9]\d*$/.test(n) || Number(n) > 100000) e.n = "Expected participants must be between 1 and 100000.";
  return e;
}

export const NAME_CODES = ["invalid_name", "name_reserved", "name_taken"];

