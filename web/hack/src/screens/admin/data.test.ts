import { expect, it } from "vitest";
import type { Report, Site } from "@kit/admin/data";
import type { AdminEvent } from "@/lib/client/operator";
import { eventMatches, reportSite, siteRows } from "./data";

const team = { id: "t", name: "Birds", slug: "birds", url: "https://birds--night.example/", taken_down: true, taken_down_reason: "Team hold" };
const event = {
  id: "e", title: "Night market", slug: "night", url: "https://night.example/", stage: "building", website_mode: "builtin",
  organiser_ids: ["org"], teams: [team], taken_down: false,
} as AdminEvent;
const site = { id: "s", owner_id: "t", name: "birds", live_version: 1, bytes: 30 } as Site;
const custom = { ...site, owner_id: "e", name: "night", id: "custom" };

it("matches organiser email and excludes terms in the event name", () => {
  const people = { org: { email: "lee@example.org", display_name: "Lee Tan" } };
  expect(eventMatches(event, people, "market @example -park")).toBe(true);
  expect(eventMatches(event, people, "lee -night")).toBe(false);
});

it("associates reports by stored site ID or, only without an ID, exact built-in origin", () => {
  const rows = siteRows([event], [site]);
  const find = (url: string, site_id: string | null = null) => reportSite({ url, site_id } as Report, rows);
  expect(find("https://other.example", "s")?.team).toBe(team);
  expect(find(event.url + "path?q=x")?.event).toBe(event);
  for (const url of [team.url, "https://night.example.evil/", "http://night.example", "https://night.example:8080", "bad"])
    expect(find(url)).toBeUndefined();
  expect(find(event.url, "unknown")).toBeUndefined();
  expect(reportSite({ url: event.url } as Report, siteRows([{ ...event, website_mode: "custom" }], [custom]))).toBeUndefined();
  expect(reportSite({ site_id: "s" } as Report, siteRows([event], [{ ...site, name: "other" }]))).toBeUndefined();
});

it("keeps separate restrictions and never counts a blocked, draft, inactive or offline site as live", () => {
  const [row] = siteRows([{ ...event, taken_down: true, taken_down_reason: "Event hold" }], [{ ...site, taken_down: true, taken_down_reason: "Site hold", owner_suspended: true }]).filter(r => r.team);
  expect(row.restrictions).toEqual(["Event taken down · Event hold", "Team site taken down · Team hold", "Site taken down · Site hold", "Owner suspended"]);
  expect(row.status).toBe("Taken down");
  expect(siteRows([event], [site]).find(r => r.team)?.status).toBe("Taken down");
  const active = { ...event, website_mode: "custom" as const, teams: [] };
  expect(siteRows([active], [custom])[0].status).toBe("Live");
  expect(siteRows([{ ...active, stage: "draft" }], [custom])[0].status).toBe("Draft");
  expect(siteRows([active], [{ ...custom, offline: true }])[0].status).toBe("Offline");
  const inactive = siteRows([event], [custom]).find(r => r.site);
  expect(inactive?.status).toBe("Not published");
  expect(inactive?.site?.bytes).toBe(30);
});
