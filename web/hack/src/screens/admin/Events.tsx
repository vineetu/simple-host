import { useState } from "react";
import type { AdminData } from "@kit/admin/data";
import { Badge } from "@kit/components/ui/badge";
import { Button } from "@kit/components/ui/button";
import { DataTable, type ColumnDef, type SortingState } from "@kit/components/ui/data-table";
import { EmptyState } from "@kit/components/ui/empty-state";
import { Input, NativeSelect } from "@kit/components/ui/input";
import { Section } from "@kit/components/ui/page-shell";
import { plural } from "@kit/lib/format";
import type { AdminEvent } from "@/lib/client/operator";
import { stageLabel } from "@/lib/labels";
import { dateTime } from "@/lib/time";
import { DeleteEvent, RowActions } from "./actions";
import { eventMatches, type SiteRow } from "./data";

export const eventsStart = { q: "", stage: "", status: "", sorting: [] as SortingState };
const stages = ["draft", "open", "building", "judging", "results", "archived"];

function Dates({ event: e }: { event: AdminEvent }) {
  const dates = e.starts_at && e.ends_at
    ? new Intl.DateTimeFormat("en-GB", { timeZone: e.time_zone, dateStyle: "medium" }).formatRange(new Date(e.starts_at), new Date(e.ends_at))
    : dateTime(e.starts_at || e.ends_at, e, { dateOnly: true });
  return <>{dates || "Not set"} <span className="text-ink-soft md:block">{e.time_zone}</span></>;
}

function details(e: AdminEvent) {
  return (
    <dl className="grid gap-3 md:grid-cols-4">
      {Object.entries({ Starts: e.starts_at, Ends: e.ends_at, "Entry deadline": e.submission_deadline, Ended: e.ended_at }).map(([label, at]) =>
        <div key={label}>
          <dt className="type-label text-ink-soft">{label}</dt>
          <dd>{at ? dateTime(at, e) + " " + e.time_zone : "Not set"}</dd>
        </div>)}
    </dl>
  );
}

export function Events({ events, people, sites, st, set }: {
  events: AdminEvent[];
  people: AdminData["byId"];
  sites: SiteRow[];
  st: typeof eventsStart;
  set: (state: typeof eventsStart) => void;
}) {
  const [deleting, setDeleting] = useState<AdminEvent>();
  const rows = events.filter(e => (!st.stage || e.stage === st.stage) &&
    (!st.status || Boolean(e.taken_down) === (st.status === "Taken down")) && eventMatches(e, people, st.q));
  const visible = new Set(sites.filter(s => !s.team && s.status === "Live").map(s => s.event.id));
  const columns: ColumnDef<AdminEvent>[] = [
    {
      id: "event", header: "Event", accessorKey: "title", meta: { phone: "title", wrap: true },
      cell: ({ row: { original: e } }) => <>
        <Badge className="float-right ml-2 md:hidden">{stageLabel(e.stage)}</Badge>
        {e.title}
        <div className="text-sm text-ink-soft">{e.slug}</div>
        {e.taken_down && <div className="text-sm text-bad"><Badge tone="down">Taken down</Badge> {e.taken_down_reason}</div>}
      </>,
    },
    { id: "stage", header: "Stage", accessorFn: e => stages.indexOf(e.stage), cell: ({ row }) => <Badge>{stageLabel(row.original.stage)}</Badge>,
      meta: { phone: "hide", sortNames: ["First to last", "Last to first"] } },
    { id: "people", header: "People", accessorKey: "participants", sortDescFirst: true, meta: { sortNames: ["Most first", "Fewest first"] },
      cell: ({ row: { original: e } }) => <>{plural(e.participants, "participant")} <span className="whitespace-nowrap md:block"><span className="md:hidden">· </span>{plural(e.judges, "judge")}</span></> },
    { id: "teams", header: "Teams", accessorFn: e => e.teams.length, sortDescFirst: true, meta: { align: "right", sortNames: ["Most first", "Fewest first"] } },
    { id: "dates", header: "Dates", accessorFn: e => Date.parse(e.starts_at || "") || 0, cell: ({ row }) => <Dates event={row.original} />,
      meta: { sortNames: ["Earliest first", "Latest first"] } },
    { id: "org", header: "Organisers", cell: ({ row }) => row.original.organiser_ids.map(id => people[id]?.display_name || people[id]?.email || id).join(", ") },
    { id: "actions", header: "Actions", meta: { phone: "foot" }, cell: ({ row }) =>
      <RowActions event={row.original} visible={visible.has(row.original.id)} remove={() => setDeleting(row.original)} /> },
  ];
  return (
    <Section title="Events" hideTitle>
      <div className="flex flex-wrap gap-2">
        <Input type="search" aria-label="Search events" placeholder="Search events" className="md:flex-1"
          value={st.q} onChange={e => set({ ...st, q: e.target.value })} />
        <NativeSelect className="grow md:grow-0" aria-label="Stage" value={st.stage} onChange={e => set({ ...st, stage: e.target.value })}>
          <option value="">All stages</option>
          {stages.map(stage => <option key={stage} value={stage}>{stageLabel(stage)}</option>)}
        </NativeSelect>
        <NativeSelect className="grow md:grow-0" aria-label="Status" value={st.status} onChange={e => set({ ...st, status: e.target.value })}>
          <option value="">All statuses</option><option>Available</option><option>Taken down</option>
        </NativeSelect>
      </div>
      <p className="mt-3 text-sm text-ink-soft">{plural(rows.length, "event")}</p>
      <DataTable label="Events" data={rows} columns={columns} getRowId={e => e.id}
        sorting={st.sorting} onSortingChange={sorting => set({ ...st, sorting })} pageFor={JSON.stringify(st)}
        paged={rows.length > 50} detail={details}
        empty={events.length ? <EmptyState title="No matches" action={<Button onClick={() => set(eventsStart)}>Clear filters</Button>} /> : <EmptyState title="No events yet" />} />
      {deleting && <DeleteEvent event={deleting} close={() => setDeleting(undefined)} />}
    </Section>
  );
}
