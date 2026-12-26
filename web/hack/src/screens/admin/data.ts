import { siteLive, type Person, type Report, type Site } from "@kit/admin/data";
import { searchMatches } from "@kit/lib/format";
import type { AdminEvent, AdminTeam } from "@/lib/client/operator";

type Directory = Record<string, Pick<Person, "email" | "display_name">>;
export function eventMatches(e: AdminEvent, people: Directory, q: string) {
  const names = e.organiser_ids.flatMap(id => [people[id]?.display_name, people[id]?.email]);
  return searchMatches(q, [e.slug, e.title, ...names].join(" "));
}

export type SiteRow = {
  id: string;
  event: AdminEvent;
  team?: AdminTeam;
  site?: Site;
  address: string;
  status: "Live" | "Draft" | "Not published" | "Offline" | "Taken down";
  restrictions: string[];
  inactive: boolean;
};

// A stored custom copy can coexist with the built-in page on the same address.
// Only the selected copy can be live. Each hold keeps its own target and reason.
function row(event: AdminEvent, site?: Site, team?: AdminTeam, inactive = false): SiteRow {
  const restrictions: string[] = [];
  const reason = (text?: string | null) => text ? " · " + text : "";
  if (event.taken_down) restrictions.push("Event taken down" + reason(event.taken_down_reason));
  if (team?.taken_down) restrictions.push("Team site taken down" + reason(team.taken_down_reason));
  if (site?.taken_down) restrictions.push("Site taken down" + reason(site.taken_down_reason));
  if (site?.owner_suspended) restrictions.push("Owner suspended");
  const status = restrictions.length ? "Taken down" : event.stage === "draft" ? "Draft" :
    site?.offline ? "Offline" : inactive || (team && !site) || (site && !siteLive(site)) ? "Not published" : "Live";
  return {
    id: site?.id ?? (team ? "team:" + team.id : "page:" + event.id),
    event, site, team, inactive, status, restrictions,
    address: team?.url ?? event.url,
  };
}

export function siteRows(events: AdminEvent[], sites: Site[]) {
  const byOwner = new Map(sites.map(s => [s.owner_id + "/" + s.name, s]));
  const rows: SiteRow[] = [];
  for (const e of events) {
    const custom = byOwner.get(e.id + "/" + e.slug);
    const builtin = e.website_mode !== "custom" || !custom?.live_version;
    if (builtin) rows.push(row(e));
    if (custom) rows.push(row(e, custom, undefined, builtin));
    for (const team of e.teams) rows.push(row(e, byOwner.get(team.id + "/" + team.slug), team));
  }
  return rows;
}

export function reportSite(report: Report, rows: SiteRow[]) {
  if (report.site_id != null) return rows.find(r => r.site?.id === report.site_id);
  if (!URL.canParse(report.url)) return;
  const url = new URL(report.url);
  if (url.protocol !== "https:" && url.protocol !== "http:") return;
  return rows.find(r => !r.team && !r.site && new URL(r.address).origin === url.origin);
}
