import { useState, type ReactNode } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useApi } from "@/lib/api";
import { Button } from "@kit/components/ui/button";
import { Dialog, DialogActions } from "@kit/components/ui/dialog";
import { FieldMessage } from "@kit/components/ui/input";
import { Skeleton } from "@kit/components/ui/skeleton";
import { useToast } from "@kit/components/ui/toast";
import { sitePath, useMe, type Site } from "../../data";

export type Store = { site: Site; ns: string };
export type Items<T> = { items: T[]; next_after: string };

export const Caret = () => (
  <span aria-hidden="true" className="inline-block text-ink-soft transition-transform group-open:rotate-90 group-aria-expanded:rotate-90">▸</span>
);

export function useList<T extends { next_after: string }>(site: Site, path: string, label: string, newestFirst = false) {
  const call = useApi();
  const me = useMe().data;
  const qc = useQueryClient();
  const toast = useToast();
  const [markers, setMarkers] = useState<string[]>([]);
  const size = newestFirst ? 50 : 100;
  const key = ["saved", site.owner, site.name, path];
  const url = (tail = "", params?: Record<string, string>) => sitePath(site, me, path + tail, params);
  function page(after = "") {
    const params: Record<string, string> = { limit: String(size) };
    if (newestFirst) params.desc = "1";
    if (after) params.after = after;
    return { queryKey: [...key, after], queryFn: () => call<T>("GET", url("", params)), retry: false };
  }
  const q = useQuery({ ...page(markers.at(-1)), staleTime: 1000 });
  // Commit the new marker only after a successful read, keeping the last page on failure.
  const turn = useMutation({
    mutationFn: (next: string[]) => qc.fetchQuery(page(next.at(-1))),
    onSuccess: (_, next) => setMarkers(next),
  });

  const refresh = () => {
    void qc.invalidateQueries({ queryKey: key });
    void qc.invalidateQueries({ queryKey: ["site", site.owner, site.name] });
  };
  function done(message: string, undo?: { item: string; run: () => Promise<unknown> }) {
    refresh();
    toast(message, undo && { undo: { label: "Undo", run: async () => {
      if (qc.getQueryData<Site>(["site", site.owner, site.name])?.taken_down) return;
      try {
        await undo.run();
        refresh();
        toast("Restored " + undo.item + ".");
      } catch (e) {
        toast((e as Error).message, { bad: true });
      }
    } } });
  }

  const previous = markers.slice(0, -1);
  function pager(count: number) {
    const next = q.data?.next_after;
    if (!next && !markers.length) return null;
    const start = markers.length * size;
    return (
      <>
        <nav className="my-3 flex flex-wrap items-center justify-between gap-2" aria-label={label}>
          <Button variant="ghost" className="px-3" disabled={!start || turn.isPending} onClick={() => turn.mutate(previous)}>Previous</Button>
          <span className="text-sm text-ink-soft">{start + 1}–{start + count}</span>
          <Button variant="ghost" className="px-3" disabled={!next || turn.isPending} onClick={() => turn.mutate([...markers, next!])}>Next</Button>
        </nav>
        {turn.isError && <Retry error={turn.error} retry={() => turn.mutate(turn.variables)} />}
      </>
    );
  }

  // The exact match sorts before every longer name with the same prefix.
  async function exists(name: string, field: "key" | "path") {
    const result = await call<Items<Record<string, string>>>("GET", url("", { prefix: name, limit: "1" }));
    return result.items[0]?.[field] === name;
  }
  return {
    call, url, exists, done, pager, data: q.data,
    first: () => setMarkers([]),
    afterDelete: (count: number) => { if (count === 1) setMarkers(previous); },
    state: q.isError ? <Retry error={q.error} retry={() => q.refetch()} /> : q.isPending ? (
      <div role="status" aria-label={"Loading " + label + "…"}><Skeleton className="my-2 h-20" /></div>
    ) : null,
  };
}

function Retry({ error, retry }: { error: Error; retry: () => void }) {
  return (
    <div className="my-2">
      <FieldMessage tone="bad">{error.message}</FieldMessage>
      <Button className="mt-2" onClick={retry}>Try again</Button>
    </div>
  );
}

/** Keep the fields or the question in place when the service refuses a write. */
export function Action({ title, description, label, pending, danger, disabled, cancel, submit, children }: {
  title: string; description?: string; label: string; pending: string; danger?: boolean; disabled?: boolean;
  cancel: () => void; submit: () => Promise<void>; children?: ReactNode;
}) {
  const save = useMutation({ mutationFn: submit });
  return (
    <Dialog open onOpenChange={() => !save.isPending && cancel()} title={title} description={description}>
      <form onSubmit={(e) => { e.preventDefault(); if (!save.isPending && !disabled) save.mutate(); }}>
        <fieldset disabled={save.isPending}>
          {children}
          {save.error && <FieldMessage tone="bad">{save.error.message}</FieldMessage>}
          <DialogActions>
            <Button onClick={cancel}>Cancel</Button>
            <Button type="submit" variant={danger ? "danger" : "primary"} disabled={disabled} className="max-w-full">
              {save.isPending ? pending : label}
            </Button>
          </DialogActions>
        </fieldset>
      </form>
    </Dialog>
  );
}
