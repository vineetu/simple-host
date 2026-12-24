import { useState } from "react";
import { bytes } from "@kit/lib/format";
import { Button } from "@kit/components/ui/button";
import { NativeSelect } from "@kit/components/ui/input";
import { Meter } from "@kit/components/ui/meter";
import { Part } from "../bits";
import type { Namespace, Site } from "../data";
import { Caret } from "./data/List";
import { Rows } from "./data/Rows";
import { Values } from "./data/Values";
import { Photos, StoredFiles } from "./data/StoredFiles";
import { Rules } from "./data/Rules";
import { Sql } from "./data/Sql";

export function SavedData({ site }: { site: Site }) {
  const [pick, setPick] = useState("");
  const ns = site.namespaces.find((n) => n.name === pick) || site.namespaces[0];
  const u = site.use;
  return (
    <>
      <Part title="Saved data">
        <Meter label="Saved data used" value={u.data_bytes} max={u.data_bytes_limit}
          text={bytes(u.data_bytes) + " of " + bytes(u.data_bytes_limit) + " used"} />
      </Part>
      {ns ? (
        <>
          <div className="mt-4 flex flex-wrap items-center gap-2">
            {site.namespaces.length > 1 ? (
              <>
                <label htmlFor="store">Store</label>
                <NativeSelect id="store" value={ns.name} onChange={(e) => setPick(e.target.value)}>
                  {site.namespaces.map((n) => <option key={n.name}>{n.name}</option>)}
                </NativeSelect>
              </>
            ) : <h2 className="type-section">{ns.name}</h2>}
            <span className="text-sm text-ink-soft">{bytes(ns.bytes)}</span>
          </div>
          <Store key={ns.name} site={site} ns={ns} />
        </>
      ) : (
        <>
          <p className="my-4 text-ink-soft">Nothing saved yet.</p>
          {!site.taken_down && <Photos site={site} ns="photos" />}
        </>
      )}
      {!site.taken_down && <Sql key={ns?.name} site={site} start={ns?.name || ""} />}
    </>
  );
}

function Store({ site, ns }: { site: Site; ns: Namespace }) {
  const [open, setOpen] = useState("");
  const tables = ns.tables.filter((t) => !t.startsWith("_"));
  const store = { site, ns: ns.name };
  const toggle = (key: string) => ({ "aria-expanded": open === key, onClick: () => setOpen(open === key ? "" : key) });
  return (
    <>
      {tables.length > 0 && (
        <Part title="Tables" className="mt-4 max-w-none">
          {tables.map((table) => {
            const label = open === table ? "Hide rows" : "Show rows";
            return (
              <div key={table} className="border-b border-rule py-2">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <h3>{table}</h3>
                  <Button variant="ghost" aria-label={label + ", " + table} {...toggle(table)}>{label}</Button>
                </div>
                {open === table && <Rows {...store} table={table} />}
              </div>
            );
          })}
        </Part>
      )}
      {["_values", "_files"].map((key) => (
        <section key={key} className="mt-3">
          <h2>
            <Button variant="link" aria-label={key === "_values" ? "Values" : "Stored files"} className="group inline-flex min-h-11 gap-2 type-section text-ink no-underline" {...toggle(key)}>
              <Caret />{key === "_values" ? "Values" : "Stored files"}
            </Button>
          </h2>
          {open === key && (key === "_values" ? <Values {...store} /> : <StoredFiles {...store} />)}
        </section>
      ))}
      {!site.taken_down && <Rules site={site} ns={ns} />}
    </>
  );
}
