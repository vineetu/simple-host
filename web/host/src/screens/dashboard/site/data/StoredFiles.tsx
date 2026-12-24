import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { useApi } from "@/lib/api";
import { Button } from "@kit/components/ui/button";
import { Field, FieldMessage, Input } from "@kit/components/ui/input";
import { Menu } from "@kit/components/ui/menu";
import { bytes } from "@kit/lib/format";
import { External, Row } from "../../bits";
import { sitePath, useMe } from "../../data";
import { Action, useList, type Items, type Store } from "./List";
import { filePath } from "./saved";
import { upload } from "./upload";

export function Photos({ site, ns }: Store) {
  const me = useMe().data;
  const call = useApi();
  const open = useMutation({
    mutationFn: () => call<{ url: string }>("POST", sitePath(site, me, "/upload-links"), { kind: "files", namespace: ns }),
    onSuccess: (r) => window.location.assign(r.url),
  });
  return (
    <>
      <Button variant="ghost" disabled={open.isPending} onClick={() => open.mutate()}>
        {open.isPending ? "Opening photo upload…" : "Add photos"}
      </Button>
      {open.error && <FieldMessage tone="bad">{open.error.message}</FieldMessage>}
    </>
  );
}

type Stored = { path: string; bytes: number; content_type: string };

export function StoredFiles({ site, ns }: Store) {
  const list = useList<Items<Stored>>(site, "/storage/files/" + encodeURIComponent(ns) + "/objects", "Stored files");
  const [adding, setAdding] = useState(false);
  const [remove, setRemove] = useState("");
  if (!list.data) return list.state;
  const items = list.data.items;
  return (
    <>
      {!site.taken_down && (
        <div className="my-2 flex flex-wrap gap-2">
          <Button onClick={() => setAdding(true)}>Upload file</Button>
          <Photos site={site} ns={ns} />
        </div>
      )}
      {list.state || (items.length ? (
        <ul className="my-2">
          {items.map((f) => (
            <Row key={f.path} end={
              <>
                <Button asChild variant="ghost" className="px-3">
                  <a href={list.url("/" + filePath(f.path))} target="_blank" rel="noopener" aria-label={"Open " + f.path + " in a new tab"}>
                    Open <External />
                  </a>
                </Button>
                {!site.taken_down && (
                  <Menu label={"Actions for " + f.path + " in " + ns}
                    items={[{ label: "Delete file", danger: true, onSelect: () => setRemove(f.path) }]} />
                )}
              </>
            }>
              <div className="grid gap-1 md:grid-cols-2 md:gap-4">
                <span>{f.path}</span>
                <span className="text-sm text-ink-soft">{bytes(f.bytes)}{f.content_type && " · " + f.content_type}</span>
              </div>
            </Row>
          ))}
        </ul>
      ) : <p className="my-2 text-ink-soft">No stored files yet.</p>)}
      {list.pager(items.length)}
      {adding && !site.taken_down && (
        <Upload ns={ns} cancel={() => setAdding(false)} exists={(name) => list.exists(name, "path")}
          save={async (file, path, replace) => {
            await upload(list.url("/" + filePath(path)), file);
            list.done((replace ? "Replaced " + path + " in " : "Uploaded " + path + " to ") + ns + ".");
            setAdding(false);
          }} />
      )}
      {remove && !site.taken_down && (
        <Action title={"Delete " + remove + " from " + ns + "?"} description="You can’t bring this file back."
          label="Delete file" pending="Deleting file…" danger cancel={() => setRemove("")}
          submit={async () => {
            await list.call("DELETE", list.url("/" + filePath(remove)));
            list.afterDelete(items.length);
            list.done("Deleted " + remove + " from " + ns + ".");
            setRemove("");
          }} />
      )}
    </>
  );
}

function Upload({ ns, cancel, exists, save }: {
  ns: string; cancel: () => void; exists: (name: string) => Promise<boolean>;
  save: (file: File, path: string, replace: boolean) => Promise<void>;
}) {
  const [file, setFile] = useState<File>();
  const [path, setPath] = useState("");
  const [replace, setReplace] = useState(false);
  const [check, setCheck] = useState(false);
  function choose(f?: File) {
    setFile(f);
    setPath(f?.name || "");
    setCheck(false);
  }
  if (replace && file) return (
    <Action key="replace" title={"Replace " + path + " in " + ns + "?"} description="You can’t bring the old file back."
      label="Replace file" pending="Replacing file…" danger cancel={() => setReplace(false)} submit={() => save(file, path, true)} />
  );
  const invalid = check && !!file && !filePath(path);
  return (
    <Action title={"Upload file to " + ns} description="The original file is saved as it is."
      label="Upload" pending="Uploading…" cancel={cancel}
      submit={async () => {
        if (!file || !filePath(path)) return setCheck(true);
        if (await exists(path)) return setReplace(true);
        await save(file, path, false);
      }}>
      <div className="mb-4">
        <Button asChild>
          <label>
            Choose file
            <input className="sr-only" type="file" aria-invalid={check && !file} aria-describedby={check && !file ? "pick-error" : undefined}
              onChange={(e) => { if (e.target.files?.length) choose(e.target.files[0]); e.target.value = ""; }} />
          </label>
        </Button>
        {file && (
          <div className="mt-2 flex items-center justify-between gap-2">
            <span>{file.name} · {bytes(file.size)}</span>
            <Button variant="ghost" onClick={() => choose()}>Clear</Button>
          </div>
        )}
        {check && !file && <FieldMessage id="pick-error" tone="bad">Choose a file.</FieldMessage>}
      </div>
      <Field id="file-path" label="File path" error={invalid ? "Use a path like receipts/42.pdf." : undefined}>
        <Input id="file-path" value={path} onChange={(e) => setPath(e.target.value)}
          aria-invalid={invalid} aria-describedby={invalid ? "file-path-msg" : undefined} />
      </Field>
    </Action>
  );
}
