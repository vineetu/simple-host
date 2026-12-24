import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useApi } from "@/lib/api";
import { bytes } from "@kit/lib/format";
import { Button } from "@kit/components/ui/button";
import { Check } from "@kit/components/ui/choice";
import { Dialog, DialogActions } from "@kit/components/ui/dialog";
import { EmptyState } from "@kit/components/ui/empty-state";
import { Input } from "@kit/components/ui/input";
import { Menu } from "@kit/components/ui/menu";
import { Skeleton } from "@kit/components/ui/skeleton";
import { useToast } from "@kit/components/ui/toast";
import { publish, siteLabel, sitePath, useMe, type Site } from "../data";
import { External } from "../bits";
import { FilePick } from "../FilePick";
import { filePage, filePath, uploadError, type PublishedFile } from "./published";
import { useVersions } from "./Versions";

type Inventory = { version: number; files: PublishedFile[] };
type Props = { site: Site; upload: boolean; setUpload: (open: boolean) => void; versions: () => void };

export function Files({ site, upload, setUpload, versions }: Props) {
  const me = useMe().data!;
  const call = useApi();
  const toast = useToast();
  const { published, refresh } = useVersions(site);
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(0);
  const [removing, setRemoving] = useState("");
  const q = useQuery({
    queryKey: ["site", site.owner, site.name, "files", site.live_version],
    gcTime: 0, // a deleted version number can be reused
    queryFn: () => call<Inventory>("GET", sitePath(site, me, "/files")),
  });
  const files = q.data?.files || [];
  const { rows, index, pages, start, total } = filePage(files, search, page);
  const find = (value: string) => { setSearch(value); setPage(0); };
  const version = q.data?.version ?? site.live_version;

  async function remove(path: string) {
    setRemoving(path);
    try {
      const next = await call<{ version: number }>("DELETE", sitePath(site, me, filePath(path)));
      await published(next.version, version, path);
    } catch (e) {
      toast((e as Error).message, { bad: true });
      await refresh();
    } finally {
      setRemoving("");
    }
  }

  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="type-section">Published files</h2>
        {!site.taken_down && !q.isPending && <Button variant="primary" className="px-3" disabled={!!removing} onClick={() => setUpload(true)}>Upload files</Button>}
      </div>
      <div className="flex items-center justify-between gap-2 text-sm">
        {version > 0 && <p className="text-ink-soft">Version {version} · {site.offline || site.taken_down ? "current" : "live"}</p>}
        <Button variant="link" className="min-h-11" onClick={versions}>Versions</Button>
      </div>
      {q.isPending ? (
        <div role="status" aria-label="Loading published files"><Skeleton className="h-32" /></div>
      ) : q.isError ? (
        <EmptyState title="Could not load published files" action={<Button onClick={() => q.refetch()}>Try again</Button>}>{q.error.message}</EmptyState>
      ) : !files.length ? (
        <p className="text-ink-soft">No published files yet.</p>
      ) : (
        <>
          <Input type="search" placeholder="Find a file" aria-label="Find a file" value={search} onChange={(e) => find(e.target.value)} />
          {!rows.length && <EmptyState title="No files match." action={<Button onClick={() => find("")}>Clear search</Button>} />}
          <ul className="mt-3 list-none p-0">
            {rows.map(({ path, bytes: size }) => (
              <li key={path} className="flex items-center gap-2 border-b border-rule py-2 first:border-t">
                <div className="min-w-0 flex-1 lg:flex lg:items-center lg:justify-between lg:gap-3">
                  <p>{path}</p>
                  <p className="flex-none text-sm text-ink-soft">
                    {path === "index.html" ? "Home page · " : path.endsWith("/index.html") ? "Folder home page · " : ""}{removing === path ? "Removing…" : bytes(size)}
                  </p>
                </div>
                <Button asChild variant="ghost" className="px-2 text-sm">
                  <a href={sitePath(site, me, filePath(path))} target="_blank" rel="noopener"
                    aria-label={"Open " + path} aria-description="Opens in a new tab or downloads">Open <External /></a>
                </Button>
                {!site.taken_down && path !== "index.html" && files.length > 1 && (
                  <Menu label={"Actions for " + path} disabled={!!removing}
                    items={[{ label: "Remove file", onSelect: () => remove(path) }]} />
                )}
              </li>
            ))}
          </ul>
          {pages > 1 && (
            <div className="my-3 flex flex-wrap items-center justify-between gap-2 text-sm text-ink-soft">
              <Button disabled={!index} onClick={() => setPage(index - 1)}>Previous</Button>
              <span>{start + 1}–{start + rows.length} of {total}</span>
              <Button disabled={index + 1 === pages} onClick={() => setPage(index + 1)}>Next</Button>
            </div>
          )}
        </>
      )}
      {upload && !site.taken_down && !q.isPending && (
        <Upload site={site} hasHome={files.some((f) => f.path === "index.html")} close={() => setUpload(false)}
          done={async (n) => { setUpload(false); find(""); await published(n, version); }} />
      )}
    </section>
  );
}

function Upload({ site, hasHome, close, done }: { site: Site; hasHome: boolean; close: () => void; done: (version: number) => void }) {
  const me = useMe().data!;
  const call = useApi();
  const [files, setFiles] = useState<File[]>([]);
  const [keep, setKeep] = useState(true);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <Dialog open onOpenChange={() => !busy && close()} title={"Upload files to " + siteLabel(site, me)}>
      <form noValidate onSubmit={async (e) => {
        e.preventDefault();
        const problem = uploadError(files, keep && hasHome);
        if (problem) return setError(problem);
        setBusy(true);
        setError("");
        try {
          const result = await publish(call, site, me, files, keep);
          done(result.version);
        } catch (e) {
          setError((e as Error).message);
          setBusy(false);
        }
      }}>
        <FilePick files={files} onChange={(f) => { setFiles(f); setError(""); }} error={error} />
        <Check checked={keep} onChange={(v) => { setKeep(v); setError(""); }} hint={keep ? undefined : "Only the files you choose will stay."}>
          Keep my other files
        </Check>
        <DialogActions>
          <Button onClick={close} disabled={busy}>Cancel</Button>
          <Button type="submit" variant="primary" disabled={busy}>{busy ? "Publishing…" : "Publish"}</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
