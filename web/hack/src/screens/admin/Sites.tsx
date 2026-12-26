import { ModerationTab, type Restriction } from "@kit/admin/Moderation";
import { SitesTable, siteMetrics, type SitesState } from "@kit/admin/Sites";
import type { AdminData } from "@kit/admin/data";
import { Badge } from "@kit/components/ui/badge";
import { Button } from "@kit/components/ui/button";
import type { ColumnDef } from "@kit/components/ui/data-table";
import { EmptyState } from "@kit/components/ui/empty-state";
import { NativeSelect } from "@kit/components/ui/input";
import type { AdminEvent } from "@/lib/client/operator";
import { RowActions, useHolds } from "./actions";
import { reportSite, type SiteRow } from "./data";

export const start: SitesState<string> & { type: string } = {
  q: "", filter: "", type: "", sorting: [{ id: "updated", desc: true }],
};

const columns: ColumnDef<SiteRow>[] = [
  {
    id: "event", header: "Event", accessorFn: r => r.event.title, meta: { phone: "title" },
    cell: ({ row: { original: r } }) => <>
      {r.team?.name || r.event.title}
      <div className="text-sm text-ink-soft">{r.team ? "Team · " + r.event.title : r.site ? "Event · Custom" : "Event · Built-in"}</div>
    </>,
  },
  { id: "address", header: "Address", accessorKey: "address", enableSorting: false, meta: { wrap: true } },
  {
    id: "status", header: "Status", cell: ({ row: { original: r } }) => <>
      <Badge tone={r.status === "Live" ? "ok" : r.restrictions.length ? "down" : "neutral"}>{r.status}</Badge>
      {r.inactive && <span className="block">Using built-in page</span>}
      {r.restrictions.map(text => <span className="block text-bad" key={text}>{text}</span>)}
    </>,
  },
  ...siteMetrics<SiteRow>(r => r.site, { size: "Storage", views: "Views in 30 days" }),
  { id: "actions", header: "Actions", cell: ({ row }) => <RowActions site={row.original} event={row.original.event} />, meta: { phone: "foot" } },
];

export function Sites({ rows, st, set }: { rows: SiteRow[]; st: typeof start; set: (state: typeof start) => void }) {
  return (
    <SitesTable
      data={rows}
      st={st}
      set={set}
      columns={columns}
      match={r => (!st.filter || r.status === st.filter) && (!st.type || Boolean(r.team) === (st.type === "team"))}
      search={r => [r.team?.name, r.team?.slug, r.event.title, r.event.slug, r.address].join(" ")}
      filters={
        <div className="my-2 flex flex-wrap gap-2">
          <NativeSelect aria-label="Site type" className="grow md:grow-0" value={st.type} onChange={e => set({ ...st, type: e.target.value })}>
            <option value="">All types</option><option value="team">Team sites</option><option value="event">Event sites</option>
          </NativeSelect>
          <NativeSelect aria-label="Site status" className="grow md:grow-0" value={st.filter} onChange={e => set({ ...st, filter: e.target.value })}>
            <option value="">All statuses</option>
            {["Live", "Draft", "Not published", "Offline", "Taken down"].map(s => <option key={s}>{s}</option>)}
          </NativeSelect>
        </div>
      }
      empty={<EmptyState title="No matches" action={<Button onClick={() => set(start)}>Clear filters</Button>} />}
    />
  );
}

export function Reports({ d, rows, events }: { d: AdminData; rows: SiteRow[]; events: AdminEvent[] }) {
  const { eventHold, siteAction } = useHolds();
  const restrictions: Restriction[] = events.filter(e => e.taken_down).map(e => ({
    id: "event:" + e.id, what: e.title + " · Event taken down", reason: e.taken_down_reason,
    action: <Button onClick={() => eventHold(e)}>Restore event</Button>,
  }));
  for (const row of rows) {
    const restore = siteAction(row);
    if (row.team?.taken_down) restrictions.push({
      id: "team:" + row.id, what: row.address + " · Team site taken down", reason: row.team.taken_down_reason,
      action: restore && <Button onClick={restore.onSelect}>{restore.label}</Button>,
    });
    if (row.site?.taken_down) restrictions.push({
      id: "site:" + row.id, what: row.address + " · Site taken down", reason: row.site.taken_down_reason,
      action: !row.team && restore && <Button onClick={restore.onSelect}>{restore.label}</Button>,
    });
  }
  return (
    <ModerationTab
      d={d}
      title="Current restrictions"
      note="Latest 100 open reports"
      restrictions={restrictions}
      report={report => {
        const match = reportSite(report, rows);
        return {
          description: match ? <div className="text-sm text-ink-soft">{match.team?.name || match.event.title}</div> : <div>No matching site</div>,
          actions: <div className="flex flex-wrap items-center gap-2">
            {/^https?:\/\//i.test(report.url) && <Button asChild><a href={report.url} target="_blank" rel="noopener">Open page</a></Button>}
            {match && <RowActions event={match.event} site={match} />}
          </div>,
        };
      }}
    />
  );
}
