import type { ReactNode } from "react";
import { Button } from "@kit/components/ui/button";
import { Badge } from "@kit/components/ui/badge";
import { DataTable, type ColumnDef } from "@kit/components/ui/data-table";
import { EmptyState } from "@kit/components/ui/empty-state";
import { Section } from "@kit/components/ui/page-shell";
import { plural } from "@kit/lib/format";
import type { AdminData, Report } from "./data";
import { When } from "./bits";
import { useActions } from "./actions";

export type Restriction = { id: string; what: ReactNode; owner?: string; reason?: string | null; action: ReactNode };

export function ModerationTab({ d, report, restrictions, title, note, owner, restrictionNote }: {
  d: AdminData;
  report: (r: Report) => { description?: ReactNode; actions?: ReactNode };
  restrictions: Restriction[];
  title: string;
  note: string;
  owner?: boolean;
  restrictionNote?: string;
}) {
  const act = useActions();
  const reports = (d.overview.reports || []).map((r) => ({ ...r, ...report(r) }));
  const down: Restriction[] = [
    ...d.people.filter(u => u.suspended).map(u => ({
      id: "u" + u.id,
      what: <>
        <strong>{owner ? u.handle || u.email : u.email}</strong> <Badge tone="down">account suspended</Badge>
        {owner && <div className="text-xs text-ink-soft">{plural(u.sites, "site")} down with it</div>}
      </>,
      owner: u.email,
      reason: u.suspended_reason,
      action: !u.operator && <Button onClick={() => act.enable(u)}>{act.restoreLabel}</Button>,
    })),
    ...restrictions,
  ];
  const reportCols: ColumnDef<typeof reports[number]>[] = [
    {
      id: "page", header: "Page",
      cell: ({ row: { original: r } }) => (
        <>
          <a href={/^https?:\/\//i.test(r.url) ? r.url : "#"} target="_blank" rel="noopener">{r.url}</a>
          {r.description}
        </>
      ),
      meta: { phone: "title", wrap: true },
    },
    { id: "reason", header: "Reason", accessorKey: "reason", meta: { wrap: true } },
    { id: "when", header: "Reported", cell: ({ row }) => <When at={row.original.created_at} /> },
    { id: "act", header: () => <span className="sr-only">Actions</span>, cell: ({ row: { original: r } }) => (
      <div className="flex flex-wrap items-center gap-2 lg:flex-nowrap">
        {r.actions}
        <Button onClick={() => act.handleReports([r.id])}>Clear</Button>
      </div>
    ), meta: { phone: "foot" } },
  ];
  const downCols: ColumnDef<Restriction>[] = [
    { id: "what", header: owner ? "Site or account" : "Restriction", cell: ({ row }) => row.original.what, meta: { phone: "title", wrap: !owner } },
    { id: "owner", header: "Owner", accessorKey: "owner", meta: { hidden: !owner } },
    { id: "reason", header: "Reason", cell: ({ row }) => row.original.reason || "-", meta: { wrap: true } },
    { id: "act", header: () => <span className="sr-only">Actions</span>, cell: ({ row }) => row.original.action, meta: { phone: "foot" } },
  ];
  return (
    <>
      <Section title="Reports" count={"(" + reports.length + ")"} note={note}>
        {!!reports.length && <Button className="mb-2" onClick={() => act.handleReports(reports.map(r => r.id))}>Clear all</Button>}
        <DataTable label="Reports" data={reports} columns={reportCols} pageFor="" getRowId={(r) => String(r.id)} empty={<EmptyState title="No open reports" />} sortable={false} />
      </Section>
      <Section title={title} count={"(" + down.length + ")"} note={restrictionNote}>
        <DataTable label={title} data={down} columns={downCols} pageFor="" getRowId={(x) => x.id} empty={<EmptyState title="Nothing is taken down" />} sortable={false} />
      </Section>
    </>
  );
}
