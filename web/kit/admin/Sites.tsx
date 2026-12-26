import type { ReactNode } from "react";
import { DataTable, type ColumnDef, type SortingState } from "@kit/components/ui/data-table";
import { Input } from "@kit/components/ui/input";
import { Section } from "@kit/components/ui/page-shell";
import { bytes, num, searchMatches } from "@kit/lib/format";
import type { Site, SiteFilter } from "./data";
import { When } from "./bits";

export type SitesState<F = SiteFilter> = { q: string; filter: F; sorting: SortingState };
export const sitesStart: SitesState = { q: "", filter: "all", sorting: [{ id: "updated", desc: true }] };

export function siteMetrics<T>(site: (row: T) => Site | undefined, labels?: { size: string; views: string }): ColumnDef<T>[] {
  return [
    {
      id: "size", header: labels?.size ?? "Size", accessorFn: (r) => site(r)?.bytes,
      cell: ({ getValue }) => getValue() == null ? "—" : bytes(getValue<number>()),
      sortDescFirst: true, meta: { align: "right", sortNames: ["Largest first", "Smallest first"] },
    },
    {
      id: "updated", header: "Updated", accessorFn: (r) => Date.parse(site(r)?.changed_at || "") || 0,
      cell: ({ row }) => <When at={site(row.original)?.changed_at ?? null} never="—" />,
      sortDescFirst: true, meta: { phone: labels ? "meta" : "hide", sortNames: ["Newest first", "Oldest first"] },
    },
    {
      id: "views", header: labels?.views ?? "Views", accessorFn: (r) => site(r)?.views_30d,
      cell: ({ getValue }) => getValue() == null ? "—" : num(getValue<number>()),
      sortDescFirst: true, meta: { align: "right", sortNames: ["Most first", "Fewest first"] },
    },
  ];
}

export function SitesTable<T extends { id: string }, S extends SitesState<string>>({
  data, st, set, match, search, columns, filters, empty, note, placeholder = "Search sites", searchLabel = placeholder,
}: {
  data: T[];
  st: S;
  set: (s: S) => void;
  match: (row: T) => boolean;
  search: (row: T) => string;
  columns: ColumnDef<T>[];
  filters: ReactNode;
  empty: ReactNode;
  note?: string;
  placeholder?: string;
  searchLabel?: string;
}) {
  const rows = data.filter((s) => match(s) && searchMatches(st.q, search(s)));
  return (
    <Section title="Sites" count={"(" + (rows.length !== data.length ? rows.length + " of " : "") + data.length + ")"} note={note}>
      <Input
        type="search"
        className="mt-2"
        value={st.q}
        onChange={(e) => set({ ...st, q: e.target.value })}
        placeholder={placeholder}
        aria-label={searchLabel}
        autoComplete="off"
        spellCheck={false}
      />
      {filters}
      <DataTable
        label="Sites"
        data={rows}
        columns={columns}
        pageFor={JSON.stringify(st)}
        getRowId={(s) => s.id}
        sorting={st.sorting}
        onSortingChange={(sorting) => set({ ...st, sorting })}
        empty={empty}
      />
    </Section>
  );
}
