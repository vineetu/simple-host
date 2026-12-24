import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "@/lib/api";
import { Button } from "@kit/components/ui/button";
import { Caret } from "./List";
import { num } from "@kit/lib/format";
import { FieldMessage, Input, Label, NativeSelect, Textarea } from "@kit/components/ui/input";
import { sitePath, useMe, type Site } from "../../data";

type Result = { columns: string[]; rows: unknown[][] };

/** ResultTable is rows from a query; it scrolls sideways inside itself when wide. */
function ResultTable({ r, label }: { r: Result; label: string }) {
  if (!r.rows.length) return <p className="my-2 text-sm text-ink-soft">No rows.</p>;
  return (
    <>
      <div data-scroll-x tabIndex={0} role="region" aria-label={label + " rows"} className="my-2 overflow-x-auto rounded-field border border-rule bg-card">
        <table className="w-max min-w-full border-collapse text-sm">
          <thead>
            <tr>
              {r.columns.map((c) => (
                <th key={c} className="border-b border-rule bg-paper-lo px-2.5 py-1.5 text-left type-label whitespace-nowrap">
                  {c}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {r.rows.map((row, i) => (
              <tr key={i}>
                {row.map((v, j) => (
                  <td key={j} className="max-w-72 min-w-[6ch] border-b border-rule px-2.5 py-1.5 align-top [overflow-wrap:break-word]">
                    {v == null ? <span className="text-ink-faint">empty</span> : typeof v === "object" ? JSON.stringify(v) : String(v)}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="text-xs text-ink-soft">
        {num(r.rows.length)} {r.rows.length === 1 ? "row" : "rows"}.
      </p>
    </>
  );
}

/** Sql runs one statement in a store; a new store name makes the store. */
export function Sql({ site, start }: { site: Site; start: string }) {
  const me = useMe().data;
  const call = useApi();
  const qc = useQueryClient();
  const [ns, setNs] = useState(start || "");
  const [fresh, setFresh] = useState("");
  const [sql, setSql] = useState("");
  const [out, setOut] = useState<Result | string | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const target = ns === "" ? fresh.trim().toLowerCase() : ns;
  return (
    <details className="group mt-8 border-t border-rule pt-2">
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-2 type-section [&::-webkit-details-marker]:hidden">
        <Caret />
        Run SQL
      </summary>
      <p className="mt-1 mb-3 max-w-[70ch] text-sm text-ink-soft">
        For anything the lists above do not do. A SELECT shows rows; anything else changes data and says how many rows it changed.
      </p>
      <form
        noValidate
        onSubmit={async (e) => {
          e.preventDefault();
          if (!target) return setError("Choose a store, or name a new one.");
          if (!sql.trim()) return setError("Write a statement to run.");
          const reads = /^\s*(select|with|pragma|explain)\b/i.test(sql);
          setBusy(true);
          setError("");
          try {
            const r = await call<Result & { changes?: number }>(
              "POST",
              sitePath(site, me, "/storage/sqlite/" + encodeURIComponent(target) + (reads ? "/query" : "/execute")),
              { sql },
            );
            setOut(reads ? r : (r.changes === 1 ? "1 row changed." : num(r.changes || 0) + " rows changed."));
            // The statement may have changed any list, table or store on the page.
            if (!reads) await Promise.all(["site", "saved", "columns"].map((k) => qc.invalidateQueries({ queryKey: [k, site.owner, site.name] })));
          } catch (err) {
            setError((err as Error).message);
          } finally {
            setBusy(false);
          }
        }}
      >
        <div className="mb-3 flex flex-wrap gap-2">
          <div className="flex-[1_1_12rem]">
            <Label htmlFor="sql-store">Store</Label>
            <NativeSelect id="sql-store" className="w-full" value={ns} onChange={(e) => setNs(e.target.value)}>
              {site.namespaces.map((n) => (
                <option key={n.name} value={n.name}>
                  {n.name}
                </option>
              ))}
              <option value="">A new store…</option>
            </NativeSelect>
          </div>
          {ns === "" && (
            <div className="flex-[1_1_12rem]">
              <Label htmlFor="sql-new">New store's name</Label>
              <Input id="sql-new" value={fresh} onChange={(e) => setFresh(e.target.value)} placeholder="bookings" autoComplete="off" spellCheck={false} />
            </div>
          )}
        </div>
        <Label htmlFor="sql">Statement</Label>
        <Textarea id="sql" code rows={4} value={sql} onChange={(e) => setSql(e.target.value)} placeholder="SELECT * FROM bookings ORDER BY id DESC LIMIT 20" spellCheck={false} />
        <div className="mt-3">
          <Button type="submit" disabled={busy}>
            {busy ? "Running…" : "Run"}
          </Button>
        </div>
        {error && <FieldMessage tone="bad">{error}</FieldMessage>}
      </form>
      {typeof out === "string" ? <p className="mt-3" role="status">{out}</p> : out && <ResultTable r={out} label="Result" />}
    </details>
  );
}
