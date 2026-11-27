// Settings' plain logic: its tabs, the old #hash links, the entry rules'
// lines, sign-up question ids, rule-change impact and the webhook words
// (the old _settings-*.js tables).

export const SETTINGS_TABS = ["signup", "teams", "entries", "judging", "results", "details", "organisers", "links", "notifications", "danger"] as const;
export type SettingsTab = (typeof SETTINGS_TABS)[number];
export const TAB_LABEL: Record<SettingsTab, string> = {
  signup: "Sign-up",
  teams: "Teams",
  entries: "Entries",
  judging: "Judging",
  results: "Results",
  details: "Organiser details",
  organisers: "Organisers",
  links: "Links",
  notifications: "Notifications",
  danger: "Leave or delete",
};

/** An old link's #anchor (no tab= in it) opens the tab that holds that section. */
export const HASH_TAB: Record<string, SettingsTab> = {
  applications: "signup",
  signup: "signup",
  directory: "signup",
  deadline: "entries",
  "entry-rules": "entries",
  handin: "entries",
  reminders: "entries",
  rubric: "judging",
  mode: "judging",
  "tie-break": "judging",
  closes: "judging",
  "organiser-judges": "judging",
  ranking: "results",
  voting: "results",
  coorg: "organisers",
  leave: "danger",
  delete: "danger",
};

// ---- entries: what teams hand in

export type FieldMode = "required" | "optional" | "off" | "one_of";
export type Fields = Record<string, FieldMode>;

export const SUMMARY_ROWS = [
  { id: "problem", label: "Problem, in one line" },
  { id: "tagline", label: "Solution, in one line", help: "Also the line on the team sites list" },
  { id: "audience", label: "Who it’s for" },
  { id: "track", label: "Track" },
  { id: "tools", label: "Tools and AI", help: "Tags, with suggestions" },
  { id: "maturity", label: "What works today", help: "Demo-ready, partly working or concept" },
];
export const SHOW_ROWS = [
  { id: "video_url", label: "Video link", help: "Plays on the judge’s screen when it’s YouTube, Vimeo, Loom or Drive" },
  { id: "site", label: "Website", help: "The team site, published from an AI app or a zip" },
  { id: "code_url", label: "Code link", help: "GitHub or similar" },
  { id: "screenshot", label: "Screenshot" },
];
export const SUMMARY_OPTS: [FieldMode, string][] = [
  ["required", "Required"],
  ["optional", "Optional"],
  ["off", "Off"],
];
export const SHOW_OPTS: [FieldMode, string][] = [
  ["required", "Required"],
  ["one_of", "One of"],
  ["optional", "Optional"],
  ["off", "Off"],
];

export function fieldsEqual(a: Fields = {}, b: Fields = {}): boolean {
  for (const k of new Set([...Object.keys(a), ...Object.keys(b)])) if ((a[k] || "optional") !== (b[k] || "optional")) return false;
  return true;
}

/** impactLine is what a tighter rule does to entries already made (the dry run's affected teams); "" means just save. */
export function impactLine(affected: string[] = []): string {
  if (!affected.length) return "";
  const names = affected.length === 1 ? affected[0] : affected.slice(0, -1).join(", ") + " and " + affected[affected.length - 1];
  return names + (affected.length === 1 ? " is" : " are") + " now missing something you ask for. " + (affected.length === 1 ? "Its entry" : "Their entries") + " will be marked Incomplete at the deadline unless they add it.";
}

// ---- sign-up questions

export type Question = { id: string; prompt: string; required: boolean };

/** withIds gives each new question an id no other question uses (never by position: removals shift them). */
export function withIds(qs: Question[]): Question[] {
  const used = new Set(qs.map((q) => q.id).filter(Boolean));
  let n = 1;
  return qs.map((q) => {
    if (q.id) return q;
    while (used.has("q" + n)) n++;
    used.add("q" + n);
    return { ...q, id: "q" + n };
  });
}

// ---- rubric

export type Criterion = { id: string; name: string; description: string; weight: number; max_points: number };
export const weightTotal = (rubric: Criterion[]) => rubric.reduce((s, c) => s + (Number(c.weight) || 0), 0);

// ---- webhooks

export const NOTIFY_EVENTS: [string, string][] = [
  ["record.added", "A visitor saves something"],
  ["record.changed", "A visitor changes something they saved"],
  ["file.uploaded", "A visitor uploads a file"],
];
export const NOTIFY_STATES: Record<string, string> = { active: "Active", paused: "Paused", suspended: "Suspended after failures", pending: "Waiting for check", expired: "Expired" };
export const NOTIFY_RESULTS: Record<string, string> = {
  secret_unreadable: "Stored secret cannot be read with this server’s key; rotate it or add the notification again.",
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
export const NOTIFY_DELIVERY_STATES: Record<string, string> = { pending: "Waiting for delivery", delivered: "Delivered", failed: "Failed", skipped: "Skipped" };
export const eventName = (e: string) => NOTIFY_EVENTS.find((x) => x[0] === e)?.[1] || e;

export type Hook = { id: string; url?: string; label?: string; source?: string; app_name?: string; events?: string[]; storage?: string; state?: string; last_attempt_at?: string; last_result?: string };

/** receiverName is how a webhook is named in its row: the app, its label, or its address's host. */
export function receiverName(n: Hook): string {
  if (n.source === "mcp") return n.app_name || "Connected app";
  if (n.label) return n.label;
  try {
    return new URL(n.url || "").host;
  } catch {
    return n.url || "";
  }
}

/** testLine is what a test delivery's answer says. */
export function testLine(r: { delivered?: boolean; result?: string; status?: number }): string {
  const base = r.delivered ? "Test delivered" : NOTIFY_RESULTS[r.result || ""] || "Could not deliver the test";
  return base.replace(/\.$/, "") + (r.status ? ` (HTTP ${r.status})` : "") + ".";
}
