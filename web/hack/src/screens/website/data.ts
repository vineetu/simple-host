// The Website screen's plain logic (participant-website.js): GET E/site's
// shape, the state line, the lock line, the ready prompt, the zip's refusals
// in plain words, and the webhook labels.
import { ApiError } from "@kit/api/call";
import { dateTime } from "@/lib/time";
import { ago, say } from "../team/words";

export type Site = {
  name?: string;
  owner?: string;
  exists?: boolean;
  ready?: boolean;
  url?: string;
  live_version?: number | null;
  /** The team's deadline has passed: the site takes no more changes. */
  frozen?: boolean;
  deadline?: string | null;
  taken_down?: boolean;
  taken_down_reason?: string;
  published_at?: string | null;
  published_via?: string | null;
};
/** GET E/site. */
export type SiteStatus = { site?: Site };

export const POLL_MS = 5000;
export const POLL_LIMIT_MS = 10 * 60 * 1000;

export const hostOnly = (url?: string) => String(url || "").replace(/^https?:\/\//, "");

export type Cell = { on: "" | "on" | "wait"; label: string; sub: string; link?: string };

/** strip is the website's state line. */
export function strip(site: Site, closed: boolean, now = Date.now()): { web: Cell } {
  let web: Cell;
  if (!site.ready) web = { on: "", label: "Setting up", sub: "Your address is being set up. It is usually ready within a few minutes." };
  else if (site.taken_down) web = { on: "", label: "Taken down", sub: String(site.taken_down_reason || "").trim() || "Taken down by Simple Hack." };
  else if (site.exists)
    web = {
      on: "on",
      label: "Published" + (typeof site.live_version === "number" ? " · version " + site.live_version : ""),
      sub: ago(site.published_at, now),
      link: site.url,
    };
  else if (closed) web = { on: "", label: "Not published", sub: "Nothing was published by the deadline." };
  else web = { on: "wait", label: "Not published yet", sub: "Your address is ready: " + hostOnly(site.url) };
  return { web };
}

/** siteLine: "Version 3, published via claude, 2 hours ago. Judges see the version that is live at your deadline." */
export function siteLine(site: Site, now = Date.now()): string {
  const bits: string[] = [];
  if (typeof site.live_version === "number") bits.push("Version " + site.live_version);
  if (site.published_via) bits.push("published via " + site.published_via);
  let sub = bits.join(", ");
  const when = ago(site.published_at, now);
  if (when) sub += (sub ? ", " : "") + when;
  return sub + (sub ? ". " : "") + "Judges see the version that is live at your deadline.";
}

/** lockLine says when the site stops taking changes, or that it has. */
export function lockLine(site: Site, closed: boolean, ev?: { time_zone?: string }): string {
  if (site.taken_down) return "Publishing is closed.";
  if (closed) return "Publishing is closed. Your site took its last change at your team’s deadline" + (site.exists ? " and stays live as it is." : ".");
  return site.deadline ? "Your site takes changes until your team’s deadline, " + dateTime(site.deadline, ev) + "." : "";
}

const end = (t: string) => (/[.!?]$/.test(t) ? t : t + ".");
/** prompt is the ready-to-paste text, from the entry's problem and solution. */
export function prompt(eventTitle: string, teamName: string, entry?: { problem?: string; tagline?: string } | null): string {
  const lines = ["Build a one-page website for our hackathon project and publish it as our team site for " + (eventTitle || "our hackathon") + " (team " + (teamName || "") + ") on Simple Hack."];
  const problem = String(entry?.problem || "").trim();
  const solution = String(entry?.tagline || "").trim();
  if (problem) lines.push("Problem: " + end(problem));
  if (solution) lines.push("Solution: " + end(solution));
  return lines.join("\n");
}

/** archiveError is a refused zip in plain words (the extractor's own text is for us, not for a team). */
export function archiveError(err: unknown, fallback: string): string {
  const code = err instanceof ApiError ? err.code : "";
  if (code === "missing_index") return "Put index.html at the top of the zip, not inside a folder.";
  if (code === "invalid_archive") {
    const raw = String((err as ApiError).body?.error || (err as ApiError).message || "");
    if (/unsafe path|duplicate (entry|path)/i.test(raw))
      return "That zip has file paths Simple Hack can't accept (a path outside the archive, or two files at the same path). Fix the archive and try again.";
    return "That file isn't a valid .zip.";
  }
  return say(err, fallback);
}

// Webhooks (a team site's notifications).
export type Hook = {
  id: string;
  source?: "owner" | "mcp" | string;
  app_name?: string;
  label?: string;
  url?: string;
  events?: string[];
  storage?: string;
  state?: string;
  last_attempt_at?: string | null;
  last_result?: string;
};
export type HookList = { notifications?: Hook[]; limits?: { enabled?: boolean; can_manage?: boolean; can_create?: boolean } };
export type Delivery = { name: string; created_at: string; state: string; result?: string; last_http?: number; attempts?: number };

export const NOTIFY_EVENTS = ["record.added", "record.changed", "file.uploaded"];
export const EVENT_LABEL: Record<string, string> = { "record.added": "new entries", "record.changed": "changed or removed entries", "file.uploaded": "uploaded files", "notification.test": "test notification" };
export const STATE_LABEL: Record<string, string> = { active: "Active", paused: "Paused", suspended: "Suspended after failures", pending: "Waiting for check", expired: "Expired" };
export const DELIVERY_LABEL: Record<string, string> = { pending: "Waiting for delivery", delivered: "Delivered", failed: "Failed", skipped: "Skipped" };
export const RESULT_LABEL: Record<string, string> = {
  secret_unreadable: "Stored secret cannot be read with this server's key; rotate it or add the notification again.",
  ok: "Delivered",
  connection_refused: "Connection refused",
  timeout: "Receiver took too long",
  tls_error: "Secure connection failed",
  http_4xx: "Receiver rejected the message",
  http_5xx: "Receiver had a server error",
  redirect: "Receiver redirected the request",
  refused_address: "Receiver address is not allowed",
  dns_error: "Receiver address could not be found",
  challenge_failed: "Receiver check failed",
  site_unavailable: "Site unavailable",
};

export function receiver(n: Hook): string {
  if (n.source === "mcp") return n.app_name || "Connected app";
  if (n.label) return n.label;
  try {
    return new URL(n.url || "").host;
  } catch {
    return n.url || "";
  }
}

export function hookLine(n: Hook): string {
  const sub = (n.events || []).map((e) => EVENT_LABEL[e] || e).join(", ") + " · " + (n.storage || "all saved data") + " · " + (STATE_LABEL[n.state || ""] || n.state || "");
  const last = n.last_attempt_at ? (RESULT_LABEL[n.last_result || ""] || "No result yet") + " · " + dateTime(n.last_attempt_at) : "No deliveries yet";
  return sub + " · " + last;
}

export function deliveryLine(v: Delivery): string {
  const state = (DELIVERY_LABEL[v.state] || v.state) + (v.result ? " · " + (RESULT_LABEL[v.result] || v.result) : "") + (v.last_http ? " (HTTP " + v.last_http + ")" : "");
  return dateTime(v.created_at) + " · " + state + " · " + (v.attempts || 0) + " attempt" + (v.attempts === 1 ? "" : "s");
}

export function testLine(r: { delivered?: boolean; result?: string; status?: number }): string {
  return (r.delivered ? "Test delivered" : (RESULT_LABEL[r.result || ""] || "No result yet").replace(/\.$/, "")) + (r.status ? " (HTTP " + r.status + ")" : "") + ".";
}

// The connect steps (hack-connect-steps.json, shared with /get-started).
export type ConnectStep = { html: string; after?: string; address?: boolean; command?: string; copy?: { label: string; value: string } };
export type App = { id: string; label: string; tab?: boolean; connect?: ConnectStep[]; connect_hosted?: ConnectStep[]; fallback?: string };
export type Steps = { apps?: App[]; publish?: { html: string; prompt?: boolean }[]; signin_hint?: string; signin_hint_username?: string };

const esc = (s: string) => s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!);
/** fill puts the app's name and the person's sign-in into a step's trusted markup (the person's own words escaped). */
export const fill = (t: string, app: string, email: string) =>
  String(t || "")
    .split("{app}")
    .join(esc(app))
    .split("{email}")
    .join("<b>" + esc(email || "your email") + "</b>")
    .split("{username}")
    .join("<b>" + esc(email) + "</b>");
