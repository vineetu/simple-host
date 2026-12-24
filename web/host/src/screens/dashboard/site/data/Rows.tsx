import { Fragment, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@kit/components/ui/button";
import { DataTable, type ColumnDef } from "@kit/components/ui/data-table";
import { Dialog, DialogActions } from "@kit/components/ui/dialog";
import { Field, Input, Textarea } from "@kit/components/ui/input";
import { Menu } from "@kit/components/ui/menu";
import { dateOf, dayLabel } from "@kit/lib/format";
import { sitePath, useMe } from "../../data";
import { Action, useList, type Store } from "./List";
import { automatic, changes, fieldText, rowFields, summary, type RecordRow } from "./saved";

type Page = { columns: string[]; rows: unknown[][]; next_after: string };
type Selection = { mode: "view" | "edit" | "add" | "delete"; row: RecordRow };
const label = (k: string) => automatic.get(k) || k.replaceAll("_", " ").replace(/^./, (c) => c.toUpperCase());
const title = (row: RecordRow) => row.id == null ? "Row" : "Row " + fieldText(row.id);

function display(row: RecordRow, k?: string) {
  if (!k) return title(row);
  const text = fieldText(row[k]);
  if (!text) return "Empty";
  if (/^\d{4}-\d\d-\d\d$/.test(text) && /^(day|date|.*_date)$/.test(k)) return dayLabel(text, true);
  if ((k === "created_at" || k === "updated_at") && dateOf(text)) {
    return dateOf(text) + ", " + new Date(text).toLocaleTimeString("en-US", { hour: "numeric", minute: "2-digit" }).toLowerCase();
  }
  return text;
}

function Fields({ row, keys, blank }: { row: RecordRow; keys: string[]; blank?: boolean }) {
  return (
    <dl className="grid grid-cols-[minmax(0,1fr)_minmax(0,2fr)] gap-x-3 gap-y-2">
      {keys.map((k) => (
        <Fragment key={k}>
          <dt className="text-ink-soft">{label(k)}</dt>
          <dd className="whitespace-pre-wrap select-text">{blank ? "Automatic" : display(row, k)}</dd>
        </Fragment>
      ))}
    </dl>
  );
}

function Summary({ text }: { text: string }) {
  return <span className="block [overflow-wrap:anywhere]">{text.length > 80 ? text.slice(0, 80) + "…" : text}</span>;
}

function RowList({ table, rows, view }: { table: string; rows: RecordRow[]; view: (row: RecordRow) => void }) {
  if (!rows.length) return <p className="my-3 text-ink-soft">No rows yet.</p>;
  const columns: ColumnDef<RecordRow>[] = summary(rows[0]).map((k, i) => ({
    id: "field" + i,
    header: () => <span className="block max-w-40 whitespace-normal break-all">{k ? label(k) : "Row"}</span>,
    meta: { phone: "hide" },
    cell: ({ row }) => <Summary text={display(row.original, k)} />,
  }));
  columns.push({
    id: "card", meta: { phone: "title", wide: "hide" },
    cell: ({ row: { original: r } }) => {
      const [name, ...details] = summary(r);
      return (
        <>
          <Summary text={display(r, name)} />
          {details.map((k) => k && (
            <div key={k} className="mt-1 flex gap-2 text-sm">
              <span className="w-1/3 shrink-0 text-ink-soft">{label(k)}</span>
              <Summary text={display(r, k)} />
            </div>
          ))}
        </>
      );
    },
  }, {
    id: "view", header: "Details", meta: { phone: "end", align: "right" },
    cell: ({ row: { original: r } }) => (
      <Button variant="ghost" className="px-3" aria-label={"View " + display(r, summary(r)[0]) + ", " + title(r)} onClick={() => view(r)}>View</Button>
    ),
  });
  return (
    <DataTable label={table} data={rows} getRowId={(r) => String(rows.indexOf(r))}
      columns={columns} sortable={false} paged={false} empty={null} />
  );
}

export function Rows({ site, ns, table }: Store & { table: string }) {
  const me = useMe().data;
  const root = "/storage/sqlite/" + encodeURIComponent(ns);
  const list = useList<Page>(site, root + "/tables/" + encodeURIComponent(table) + "/rows", table, true);
  const [selected, select] = useState<Selection>();
  // /rows/{id} addresses SQLite rowid. Only an INTEGER PRIMARY KEY without
  // a separate primary index aliases it. Also get types for empty forms.
  const schema = useQuery({
    queryKey: ["columns", site.owner, site.name, ns, table],
    queryFn: () => list.call<{ rows: [string, string, number][] }>("POST", sitePath(site, me, root + "/query"), {
      sql: "SELECT name, type, pk AND NOT EXISTS (SELECT 1 FROM pragma_index_list(?1) WHERE origin='pk') FROM pragma_table_info(?1)",
      params: [table],
    }),
    enabled: !site.taken_down,
  });
  if (!list.data) return list.state;
  const { columns, rows } = list.data;
  const record = (values: unknown[]) => Object.fromEntries(columns.map((k, i) => [k, values[i]]));
  const writable = !site.taken_down && columns.includes("id") && !columns.some((k) => k.toLowerCase() === "rowid") &&
    schema.data?.rows.some(([k, type, pk]) => k === "id" && type.toUpperCase() === "INTEGER" && pk);
  const row = selected?.row;
  const editable = writable && Number.isSafeInteger(row?.id) && Number(row?.id) > 0;
  const close = () => select(undefined);
  const view = (r: RecordRow) => select({ mode: "view", row: r });
  const auto = columns.filter((k) => automatic.has(k));
  const fields = row && auto.length > 0 && (
    <>
      <h3 className="mt-5 mb-2 type-label">Filled in automatically</h3>
      <Fields row={row} keys={auto} blank={selected?.mode === "add"} />
    </>
  );
  const path = list.url("/" + row?.id);
  const booking = table === "bookings" && !!row?.name;
  return (
    <>
      {writable && <Button className="my-2" onClick={() => select({ mode: "add", row: record([]) })}>Add row</Button>}
      {schema.error && <p role="alert">{schema.error.message}</p>}
      {list.state || <RowList table={table} rows={rows.map(record)} view={view} />}
      {list.pager(rows.length)}
      {row && selected?.mode === "view" && (
        <Dialog open onOpenChange={close} title={table + " · " + title(row)} description={
          <span className="flex items-center justify-between gap-2">
            {ns}
            {editable && (
              <Menu label={"Actions for " + title(row) + " in " + ns}
                items={[{ label: "Delete row", danger: true, onSelect: () => select({ mode: "delete", row }) }]} />
            )}
          </span>
        }>
          <Fields row={row} keys={rowFields(row)} />
          {fields}
          <DialogActions>
            <Button onClick={close}>Close</Button>
            {editable && rowFields(row).length > 0 && <Button variant="primary" onClick={() => select({ mode: "edit", row })}>Edit row</Button>}
          </DialogActions>
        </Dialog>
      )}
      {row && editable && selected?.mode === "delete" && (
        <Action title={booking ? "Delete " + row.name + "’s row " + row.id + "?" : "Delete row " + row.id + " from " + table + "?"}
          description={ns + " · " + table + " · " + display(row, booking && row.date ? "date" : booking && row.day ? "day" : summary(row)[0]) + ". You can’t bring this row back."}
          label="Delete row" pending="Deleting row…" danger cancel={() => view(row)}
          submit={async () => {
            await list.call("DELETE", path);
            list.afterDelete(rows.length);
            list.done("Deleted row " + row.id + " from " + table + ".");
            close();
          }} />
      )}
      {row && (selected?.mode === "add" && writable || selected?.mode === "edit" && editable) && (
        <Editor row={row} table={table} ns={ns} adding={selected.mode === "add"} types={new Map(schema.data?.rows.map(([k, t]) => [k, t]))}
          cancel={() => selected.mode === "add" ? close() : view(row)}
          save={async ({ patch, before }) => {
            if (selected.mode === "add") {
              const res = await list.call<{ last_insert_id: number }>("POST", list.url(), patch);
              list.first();
              list.done("Added row " + res.last_insert_id + " to " + table + ".");
            } else {
              await list.call("PATCH", path, patch);
              list.done("Saved row " + row.id + ".", { item: "row " + row.id, run: () => list.call("PATCH", path, before) });
            }
            close();
          }}>{fields}</Editor>
      )}
    </>
  );
}

function Editor({ row, table, ns, adding, types, save, cancel, children }: {
  row: RecordRow; table: string; ns: string; adding: boolean; types: Map<string, string>;
  save: (diff: ReturnType<typeof changes>) => Promise<void>; cancel: () => void; children: React.ReactNode;
}) {
  const [draft, setDraft] = useState(row);
  const diff = changes(row, draft);
  return (
    <Action title={(adding ? "Add row" : "Edit row " + row.id) + " · " + table} description={ns}
      label={adding ? "Add row" : "Save"} pending={adding ? "Adding row…" : "Saving row…"}
      disabled={!adding && !Object.keys(diff.patch).length} cancel={cancel} submit={() => save(diff)}>
      {rowFields(row).map((k, i) => {
        const Control = /^(notes?|message|body|description)$/i.test(k) || /\n/.test(fieldText(row[k])) || fieldText(row[k]).length > 80 ? Textarea : Input;
        return (
          <Field key={k} id={"column-" + i} label={label(k)}>
            <Control id={"column-" + i} value={fieldText(draft[k])}
              inputMode={/phone|mobile/i.test(k) ? "tel" : /int|real|numeric|decimal|float|double/i.test(types.get(k) || "") ? "decimal" : "text"}
              onChange={(e) => setDraft({ ...draft, [k]: e.target.value })} />
          </Field>
        );
      })}
      {children}
    </Action>
  );
}
