import type { ReactNode } from "react";
import { Network } from "./Network";
import type { ColumnDef } from "@tanstack/react-table";
import { DataTable } from "@kit/components/ui/data-table";
import { EmptyState } from "@kit/components/ui/empty-state";
import { Section } from "@kit/components/ui/page-shell";
import { Stat, Stats } from "@kit/components/ui/stat";
import { bytes, num } from "@kit/lib/format";
import { ownerName, siteLive, type AdminData, type Person, type Site } from "./data";
import { Breakable, SiteName, When } from "./bits";

const rank = (_: unknown, i: number) => i + 1;

type Destination = "users" | "sites-by-views" | "sites-by-size" | "sites" | "restrictions";

export function OverviewTab({ d, go, people = "Users", liveSite = siteLive, siteOwner = ownerName, extra, network = true }: {
  d: AdminData;
  go: (tab: Destination) => void;
  people?: string;
  liveSite?: (s: Site) => boolean;
  siteOwner?: (s: Site) => string;
  extra?: ReactNode;
  network?: boolean;
}) {
  const p = d.overview.people;
  const live = d.sites.filter(liveSite).length;
  const down = d.sites.filter((s) => s.taken_down).length;
  const susp = d.people.filter((u) => u.suspended).length;
  const disk = d.sites.reduce((a, s) => a + (s.bytes || 0), 0);
  const latest = [...d.people].sort((a, b) => a.n - b.n).slice(0, 10);
  const top = d.sites.filter((s) => s.views_30d > 0).sort((a, b) => b.views_30d - a.views_30d).slice(0, 10);
  const big = [...d.sites].sort((a, b) => b.bytes - a.bytes).slice(0, 10);

  const latestCols: ColumnDef<Person>[] = [
    { id: "joined", header: "Joined", cell: ({ row }) => <When at={row.original.created_at} />, meta: { phone: "meta" } },
    { id: "handle", header: "Handle", cell: ({ row }) => (row.original.handle ? <Breakable text={row.original.handle} /> : "-"), meta: { phone: "title" } },
    { id: "email", header: "Email", cell: ({ row }) => <Breakable text={row.original.email} />, meta: { phone: "meta" } },
  ];
  const viewCols: ColumnDef<Site>[] = [
    { id: "rank", header: "#", accessorFn: rank, meta: { align: "right", phone: "hide" } },
    { id: "site", header: "Website", cell: ({ row }) => <SiteName s={row.original} />, meta: { phone: "title" } },
    { id: "owner", header: "Owner", cell: ({ row }) => <Breakable text={siteOwner(row.original)} /> },
    { id: "views", header: "Views", cell: ({ row }) => num(row.original.views_30d), meta: { align: "right" } },
  ];
  const bigCols: ColumnDef<Site>[] = [
    { id: "rank", header: "#", accessorFn: rank, meta: { align: "right", phone: "hide" } },
    { id: "site", header: "Website", cell: ({ row }) => <SiteName s={row.original} />, meta: { phone: "title" } },
    { id: "owner", header: "Owner", cell: ({ row }) => <Breakable text={siteOwner(row.original)} /> },
    { id: "live", header: "Live", cell: ({ row }) => bytes(row.original.live_bytes), meta: { align: "right" } },
    { id: "disk", header: "On disk", cell: ({ row }) => bytes(row.original.bytes), meta: { align: "right" } },
  ];

  function figure(value: string, label: string, to: Destination) {
    const stat = <Stat value={value} label={label} />;
    return extra ? <button className="min-w-0 cursor-pointer text-left hover:underline" onClick={() => go(to)}>{stat}</button> : stat;
  }

  return (
    <>
      <Section title="Key numbers" hideTitle>
        <Stats>
          {figure(num(p.total), people, "users")}
          {figure(num(p.new_7d), "New in 7 days", "users")}
          {figure(num(p.new_30d), "New in 30 days", "users")}
          {figure(num(live), "Live sites of " + num(d.sites.length), "sites")}
          {figure(bytes(disk), "Site storage", "sites-by-size")}
          {figure(susp + " · " + down, "Suspended · taken down", "restrictions")}
          {extra}
          {d.overview.disk && <Stat value={pct(d.overview.disk) + "%"} label={"Disk used · " + bytes(d.overview.disk.free_bytes) + " free"} />}
        </Stats>
        {d.overview.disk && <Disk disk={d.overview.disk} sites={disk} />}
      </Section>
      {network && <Network d={d} hideEmpty />}
      <div className="grid grid-cols-1 gap-x-8 lg:grid-cols-2">
        <Section title="Latest sign-ups" className="mt-7 first:mt-7">
          <DataTable label="Latest sign-ups" data={latest} columns={latestCols} getRowId={(u) => u.id} empty={<EmptyState title="Nobody yet" />} paged={false} sortable={false} />
          <a href={"#" + people.toLowerCase()} onClick={(e) => (e.preventDefault(), go("users"))} className="inline-flex min-h-11 items-center text-sm">
            All {people.toLowerCase()}
          </a>
        </Section>
        <Section title="Most views" count="last 30 days" className="mt-7 first:mt-7">
          <DataTable label="Most views" data={top} columns={viewCols} getRowId={(s) => s.id} empty={<EmptyState title="No visits in 30 days" />} paged={false} sortable={false} />
          <a href="#sites" onClick={(e) => (e.preventDefault(), go("sites-by-views"))} className="inline-flex min-h-11 items-center text-sm">
            All sites by views
          </a>
        </Section>
      </div>
      <Section title="Biggest websites" note="Ranked by size on disk: the live copy plus every kept version.">
        <DataTable label="Biggest websites" data={big} columns={bigCols} getRowId={(s) => s.id} empty={<EmptyState title="No websites yet" />} paged={false} sortable={false} />
        {extra && <a href="#sites" onClick={(e) => (e.preventDefault(), go("sites-by-size"))} className="inline-flex min-h-11 items-center text-sm">All sites by size</a>}
      </Section>
    </>
  );
}

type DiskUse = { bytes: number; free_bytes: number; used_bytes: number };
const pct = (d: DiskUse) => (d.bytes ? Math.round((d.used_bytes / d.bytes) * 100) : 0);

/** Disk is how full the data disk is, with the old page's warnings at 75 and 90 percent. */
function Disk({ disk, sites }: { disk: DiskUse; sites: number }) {
  const p = pct(disk);
  const level = p >= 90 ? "full" : p >= 75 ? "filling" : "ok";
  const says =
    level === "full"
      ? `The disk is nearly full: ${p}% used, ${bytes(disk.free_bytes)} left. Publishing will start failing. Free space or move to a bigger disk now.`
      : level === "filling"
        ? `The disk is filling up: ${p}% used, ${bytes(disk.free_bytes)} left. Worth acting on before an event rather than during one.`
        : `${bytes(disk.used_bytes)} of ${bytes(disk.bytes)} used, ${bytes(disk.free_bytes)} free. Sites take ${bytes(sites)} of it.`;
  return (
    <div className="mt-3">
      <div
        role="meter"
        aria-label="Disk used"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={p}
        aria-valuetext={p + "% used"}
        className="h-2.5 overflow-hidden rounded-tag bg-paper-lo"
      >
        <div className={level === "ok" ? "h-full bg-accent" : "h-full bg-bad"} style={{ width: Math.min(100, p) + "%" }} />
      </div>
      <p className={level === "ok" ? "mt-1.5 text-sm text-ink-soft" : "mt-1.5 flex items-start gap-2 text-sm text-bad"}>
        {level !== "ok" && <span aria-hidden="true">⚠</span>}
        {says}
      </p>
    </div>
  );
}
