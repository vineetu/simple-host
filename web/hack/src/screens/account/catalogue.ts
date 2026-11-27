// Account and Create event in every state. Ids are the UX atlas's screen.state ids.
import { refuse, type Entry } from "@kit/catalogue/harness";
import { api, me } from "@/catalogue/fixtures";
import { site } from "./data";

// The pictures must not depend on the port the catalogue is served from.
site.origin = () => "https://simple-hack.app";
site.host = () => "simple-hack.app";

const ME = {
  ...me,
  keys: [
    { id: "k1", name: "deploy script", last4: "7e6f", created_at: "2026-10-03T08:00:00Z", last_used_at: "2026-11-19T10:00:00Z" },
    { id: "k2", name: "laptop CLI", last4: "a0b9", created_at: "2026-11-01T08:00:00Z", last_used_at: null },
  ],
  apps: [
    { id: "g1", name: "Claude", connected_at: "2026-11-18T08:00:00Z" },
    { id: "g2", name: "ChatGPT", connected_at: "2026-11-02T10:00:00Z" },
  ],
};
const PREFS = "/v1/hack/preferences";

const steps = {
  apps: [
    {
      id: "claude",
      label: "Claude",
      tab: true,
      connect: [{ html: "Open Claude, then <b>Settings</b>, then <b>Connectors</b>, then <b>Add custom connector</b>." }, { html: "Name it <b>Simple Hack</b>, paste this address, and choose <b>Add</b>:", address: true }],
      connect_hosted: [
        { html: "Open Claude, then <b>Settings</b>, then <b>Connectors</b>, then <b>Browse connectors</b>." },
        { html: "Search for <b>Simple Hack</b>, choose <b>Connect</b>, sign in, then choose <b>Allow</b>." },
      ],
      fallback: "On a network that blocks the directory, add it as a custom connector instead: name it Simple Hack, paste this address:",
    },
    { id: "chatgpt", label: "ChatGPT", tab: true, connect: [{ html: "Name it <b>Simple Hack</b>, and paste this address as the <b>MCP server URL</b>:", address: true }] },
    { id: "claude-code", label: "Claude Code", tab: true, connect: [{ html: "Run this in your terminal:", command: "claude mcp add --transport http simple-hack {address}" }] },
    { id: "grok", label: "Grok", connect: [] },
    { id: "cursor", label: "Cursor", connect: [] },
    { id: "other", label: "Any other AI app", connect: [] },
  ],
};

const base = {
  "/v1/me": ME,
  [PREFS]: { email_updates: true, email_possible: true },
  "/hack-connect-steps.json": steps,
};
const acct = (o: Record<string, unknown> = {}) => api({ ...base, ...o });

export const entries: Entry[] = [
  { id: "account.loading", title: "Account: loading", url: "/account", api: acct({ "/v1/me": "pending" }) },
  { id: "account.error", title: "Account: did not load", url: "/account", api: acct({ "/v1/me": refuse(500, "error", "Something went wrong. Try again.") }) },
  { id: "account.leave-unsaved", title: "Account: leaving with an unsaved name asks first", url: "/account", api: acct(), steps: [{ fill: ["#acct-name", "Siti R."] }, { click: "text=Your events" }] },
  { id: "account.loaded", title: "Account: profile (name, email, download, delete)", url: "/account", api: acct() },
  {
    id: "account.name-refused",
    title: "Account: the name is refused, said under it",
    url: "/account",
    api: acct({ "PATCH /v1/owners/me": refuse(400, "bad_name", "Give a name on one line, up to 100 characters.") }),
    steps: [{ fill: ["#acct-name", "Siti <b>"] }, { click: "text=Save" }],
  },
  {
    id: "account.download",
    title: "Account: download my data, on its way by email",
    url: "/account",
    api: acct({ "POST /v1/me/export": { status: "queued", says: "We are making it. You will get an email with a link when it is ready." } }),
    steps: [{ click: "text=Download my data" }],
  },
  { id: "account.delete", title: "Account: delete, type to confirm", url: "/account", api: acct(), steps: [{ click: "text=Delete account" }] },
  {
    id: "account.delete-blocked",
    title: "Account: delete refused while the only organiser",
    url: "/account",
    api: acct({ "DELETE /v1/me": refuse(409, "only_organiser", "You're the only organiser of Green Campus Hack. End it, or invite another organiser first.") }),
    steps: [{ click: "text=Delete account" }, { fill: ["#acct-delete-input", "siti@example.com"] }, { click: "[role=dialog] button[type=submit]" }],
  },
  {
    id: "account.deleted",
    title: "Account: deleted",
    url: "/account",
    api: acct({ "DELETE /v1/me": {} }),
    steps: [{ click: "text=Delete account" }, { fill: ["#acct-delete-input", "siti@example.com"] }, { click: "[role=dialog] button[type=submit]" }],
  },
  { id: "account.sign-in", title: "Account: sign-in, named keys", url: "/account#sign-in", api: acct() },
  { id: "account.keys-none", title: "Account: sign-in, no keys yet", url: "/account#sign-in", api: acct({ "/v1/me": { ...ME, keys: [] } }) },
  {
    id: "account.new-key-shown",
    title: "Account: a new key, shown once",
    url: "/account#sign-in",
    api: acct({ "POST /v1/keys": { id: "k3", name: "agent", key: "sh_live_8f2c1d9e4b7a6c5d3e2f1a0b9c8d7e6f", last4: "7e6f" } }),
    steps: [{ fill: ["#acct-key-name", "agent"] }, { click: "text=Make key" }],
  },
  { id: "account.key-revoke", title: "Account: revoke a key, asked first", url: "/account#sign-in", api: acct(), steps: [{ click: "text=Revoke" }] },
  { id: "account.sign-out-everywhere", title: "Account: sign out everywhere, asked first", url: "/account#sign-in", api: acct(), steps: [{ click: "text=Sign out everywhere" }] },
  { id: "account.apps-none", title: "Account: no AI apps, the steps open", url: "/account#apps", api: acct({ "/v1/me": { ...ME, apps: [] } }) },
  { id: "account.apps-connected", title: "Account: connected AI apps", url: "/account#apps", api: acct() },
  {
    id: "account.apps-other",
    title: "Account: connect steps, other AI apps",
    url: "/account#apps",
    api: acct({ "/v1/me": { ...ME, apps: [] } }),
    steps: [{ click: "text=Other AI apps" }],
  },
  { id: "account.apps-disconnect", title: "Account: disconnect an app, asked first", url: "/account#apps", api: acct(), steps: [{ click: "text=Disconnect" }] },
  { id: "account.emails-on", title: "Account: email updates on", url: "/account#emails", api: acct() },
  { id: "account.emails-off", title: "Account: email updates off", url: "/account#emails", api: acct({ [PREFS]: { email_updates: false, email_possible: true } }) },
  { id: "account.emails-key-only", title: "Account: email updates, no address", url: "/account#emails", api: acct({ [PREFS]: { email_updates: true, email_possible: false } }) },
  {
    id: "account.emails-saved",
    title: "Account: email updates saved, with Undo",
    url: "/account#emails",
    api: acct({ "PATCH /v1/hack/preferences": { email_updates: false, email_possible: true } }),
    steps: [{ click: "input[type=checkbox]" }],
  },

  // Create event
  { id: "organiser-create-event.default", title: "Create event: empty form", url: "/events/new", api: api() },
  {
    id: "organiser-create-event.filled",
    title: "Create event: filled in, the address is free",
    url: "/events/new",
    api: api({ "/v1/hack/names/generation-girl-2026": { available: true } }),
    steps: [
      { fill: ["#new-title", "Generation Girl 2026"] },
      { fill: ["#new-start", "2026-10-28"] },
      { fill: ["#new-end", "2026-10-29"] },
      { fill: ["#new-organiser", "Amara Wijaya"] },
      { fill: ["#new-org", "Generation Girl"] },
      { fill: ["#new-email", "team@generationgirl.org"] },
      { fill: ["#new-n", "80"] },
    ],
  },
  {
    id: "organiser-create-event.slug-taken",
    title: "Create event: the address is taken",
    url: "/events/new",
    api: api({ "/v1/hack/names/green-campus": { available: false, code: "name_taken" } }),
    steps: [
      { fill: ["#new-title", "Green Campus"] },
      { fill: ["#new-organiser", "Amara Wijaya"] },
      { fill: ["#new-email", "team@generationgirl.org"] },
      { fill: ["#new-start", "2026-10-28"] },
      { fill: ["#new-org", "Generation Girl"] },
      { fill: ["#new-end", "2026-10-29"] },
      { fill: ["#new-n", "80"] },
    ],
  },
  { id: "organiser-create-event.invalid", title: "Create event: submitted empty, each field says what it needs", url: "/events/new", api: api(), steps: [{ fill: ["#new-n", "0"] }, { click: "text=Create event@1" }] },
  {
    id: "organiser-create-event.limit",
    title: "Create event: refused, the person already runs the most events allowed",
    url: "/events/new",
    api: api({
      "/v1/hack/names/kopi-fest": { available: true },
      "POST /v1/hack/events": refuse(409, "too_many_active_events", "You already have 3 events, the most this site allows. Events count until they're ended: end one from its Home, or delete it in Settings."),
    }),
    steps: [
      { fill: ["#new-title", "Kopi Fest"] },
      { fill: ["#new-start", "2026-12-05"] },
      { fill: ["#new-organiser", "Amara Wijaya"] },
      { fill: ["#new-org", "Generation Girl"] },
      { fill: ["#new-email", "team@generationgirl.org"] },
      { fill: ["#new-purpose", "A weekend for coffee farmers' tools."] },
      { fill: ["#new-n", "80"] },
      { click: "text=Create event@1" },
    ],
  },
  {
    id: "organiser-create-event.leave-unsaved",
    title: "Create event: leaving with edits asks first",
    url: "/events/new",
    api: api(),
    steps: [{ fill: ["#new-title", "Kopi Fest"] }, { click: "text=Your events" }],
  },
];
