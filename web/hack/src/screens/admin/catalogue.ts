import { refuse, type Entry, type Step } from "@kit/catalogue/harness";
import { api, me } from "@/catalogue/fixtures";
import type { AdminEvent } from "@/lib/client/operator";

const created = "2026-11-18T06:30:00Z";
const person = {
  id: "devi", email: "devi@example.org", display_name: "Devi Rao", handle: "devi", source: "friend", campaign: "campus",
  sites: 0, views_30d: 0, bytes: 0, created_at: created, last_seen: created,
};
const people = [
  person,
  { ...person, ...me, handle: "siti", operator: true, created_at: "2026-11-12T13:10:00Z" },
  { ...person, id: "mo", email: "mo@example.org", handle: "mo", display_name: "Mo Ali", last_seen: null, suspended: true, suspended_reason: "Repeated spam.", created_at: "2026-10-01T10:00:00Z" },
];
const team = { id: "t", name: "Fireflies", slug: "fireflies", url: "https://fireflies--night.example/", taken_down: false, taken_down_reason: "" };
const night: AdminEvent = {
  id: "n", slug: "night", title: "Night market", role: "organiser", stage: "building", time_zone: "Asia/Kolkata",
  starts_at: "2027-01-09T10:00:00Z", ends_at: "2027-01-11T12:00:00Z", submission_deadline: "2027-01-11T10:00:00Z",
  organiser_ids: ["devi", "mo"], participants: 12, judges: 4, url: "https://night.example/", website_mode: "builtin",
  taken_down_reason: "", teams: [team, { ...team, id: "b", name: "Books", slug: "books", url: "https://books--night.example/", taken_down: true, taken_down_reason: "Spam links." }],
};
const library = {
  ...night, id: "l", slug: "library", title: "Library weekend", stage: "results", organiser_ids: [me.id], teams: [],
  url: "https://library.example/", website_mode: "custom", taken_down: true, taken_down_reason: "The event was impersonating a local library.",
};
const art = { ...night, id: "a", slug: "art", title: "Art show", url: "https://art.example/", teams: [], website_mode: "custom" };
const site = { id: "s", name: "fireflies", owner_id: "t", live_version: 1, live_bytes: 13000, bytes: 2700000, views_30d: 423, changed_at: created };
const sites = [site, { ...site, name: "books", owner_id: "b", id: "books" }, { ...site, name: "library", owner_id: "l", id: "lib" }, { ...site, name: "art", owner_id: "a", id: "art" }];
const reports = [
  { id: 1, site_id: "s", url: team.url + "win", reason: "This page asks visitors to send money to the organisers. The organisers say the event is free.", created_at: created },
  { id: 2, site_id: null, url: night.url, reason: "Misleading event details.", created_at: created },
  { id: 3, site_id: null, url: "https://night.example.other.test/offer", reason: "I can’t identify this address.", created_at: created },
];
const overview = {
  people: { total: 3, new_7d: 1, new_30d: 2 }, reports,
  network: [{ day: "2026-11-18", bytes_in: 2100000, bytes_out: 29500000 }],
  network_month: { month: "2026-11", since: "2026-11-18", bytes_in: 2100000, bytes_out: 29500000 },
  disk: { bytes: 80000000000, used_bytes: 16000000000, free_bytes: 64000000000 },
};
const dates = Array.from({ length: 30 }, (_, i) => new Date(Date.UTC(2026, 9, 22 + i)).toISOString().slice(0, 10));
const daily = dates.map((_, i) => (i * 7) % 13);
const series = { daily, total: daily.reduce((a, b) => a + b), previous: 125, change_pct: 40 };
const growth = {
  range: "30d", days: dates.length, dates, from: dates[0], to: dates[29], group_order: ["calls"],
  api: { ...series, groups: { calls: daily } }, users: series, sites: series, unknown_country_calls: 6,
  countries: [{ code: "IN", name: "India", calls: 124 }, { code: "ID", name: "Indonesia", calls: series.total - 130 }],
};
const all = "/v1/hack/events?all=1";
const summary = "/v1/admin/overview";
function entry(id: string, tab = "", steps: Step[] = [], overrides: Record<string, unknown> = {}): Entry {
  return {
    id: "admin." + id, title: "Admin · " + id, url: "/admin" + (tab && "#" + tab), steps,
    api: api({
      "/v1/me": { ...me, operator: true }, [all]: { events: [night, library, art] }, [summary]: overview,
      "/v1/admin/people": { people }, "/v1/admin/sites": { sites }, [summary + "?range=30d"]: { growth }, ...overrides,
    }),
  };
}
const menu = (name: string) => ({ click: '[aria-label="Actions for ' + name + '"]' });
const action = (name: string) => ({ click: "text=" + name });
const hold = [menu(night.title), action("Take down event")];
const detail = { click: '[aria-label="Show details"]' };
export const entries: Entry[] = [
  entry("loading", "", [], { [all]: "pending" }),
  entry("error", "", [], { [all]: refuse(500, "error", "Could not load events.") }),
  entry("overview"),
  entry("events", "events"),
  entry("empty", "events", [], { [all]: { events: [] } }),
  entry("no-matches", "events", [{ fill: ['input[type="search"]', "missing"] }]),
  entry("dates", "events", [detail]),
  entry("event-menu", "events", [menu(night.title)]),
  entry("hold", "events", hold),
  entry("hold-failed", "events", [...hold, { fill: ["#ask-answer", "Spam links"] }, { click: "[role=dialog] button[type=submit]" }],
    { "PUT /v1/hack/events/night/takedown": refuse(409, "conflict", "The event changed. Try again.") }),
  entry("delete", "events", [menu(night.title), action("Delete event")]),
  entry("delete-ready", "events", [menu(night.title), action("Delete event"), { fill: ["#delete-event", "night"] }]),
  entry("people", "people"),
  entry("account", "people", [detail]),
  entry("suspend", "people", [detail, action("Suspend account")]),
  entry("sites", "sites"),
  entry("team-hold", "sites", [menu(team.name), action("Take down team site")]),
  entry("site-hold", "sites", [menu(art.title), action("Take down site")]),
  entry("reports", "reports"),
  entry("reports-empty", "reports", [], { [summary]: { ...overview, reports: [] } }),
  entry("growth", "growth"),
  entry("network", "network"),
  entry("no-network", "network", [], { [summary]: { ...overview, network: [], network_month: null } }),
];
