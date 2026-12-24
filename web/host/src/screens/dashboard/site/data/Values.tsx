import { useState } from "react";
import { Badge } from "@kit/components/ui/badge";
import { Button } from "@kit/components/ui/button";
import { Field, Input, NativeSelect, Textarea } from "@kit/components/ui/input";
import { Menu } from "@kit/components/ui/menu";
import { Row } from "../../bits";
import { Action, useList, type Items, type Store } from "./List";
import { parseValue, valueText } from "./saved";

type Value = { key: string; value: unknown };

export function Values({ site, ns }: Store) {
  const list = useList<Items<Value>>(site, "/storage/kv/" + encodeURIComponent(ns) + "/keys", "Values");
  const [edit, setEdit] = useState<Value | "add">();
  const [remove, setRemove] = useState("");
  if (!list.data) return list.state;
  const items = list.data.items;
  const url = (key: string) => list.url("/" + encodeURIComponent(key));
  return (
    <>
      {!site.taken_down && <Button className="my-2" onClick={() => setEdit("add")}>Add value</Button>}
      {list.state || (items.length ? (
        <ul className="my-2">
          {items.map((v) => {
            const text = valueText(v.value);
            const json = typeof v.value !== "string";
            return (
              <Row key={v.key} end={!site.taken_down && (
                <>
                  <Button variant="ghost" className="px-3" aria-label={"Edit " + v.key} onClick={() => setEdit(v)}>Edit</Button>
                  <Menu label={"Actions for " + v.key + " in " + ns} items={[
                    { label: "Delete value", danger: true, onSelect: () => setRemove(v.key) },
                  ]} />
                </>
              )}>
                <div className="grid gap-1 md:grid-cols-[1fr_2fr] md:gap-4">
                  <span>{v.key}</span>
                  <span className="text-sm whitespace-pre-wrap text-ink-soft">
                    <span className={json ? "font-mono" : ""}>{text.length > 160 ? text.slice(0, 160) + "…" : text}</span>
                    {json && <> <Badge>JSON</Badge></>}
                  </span>
                </div>
              </Row>
            );
          })}
        </ul>
      ) : <p className="my-2 text-ink-soft">No values yet.</p>)}
      {list.pager(items.length)}
      {edit && !site.taken_down && (
        <ValueForm ns={ns} item={edit === "add" ? undefined : edit} cancel={() => setEdit(undefined)}
          save={async (key, value) => {
            if (edit === "add" && await list.exists(key, "key")) return false;
            await list.call("PUT", url(key), { value });
            if (edit === "add") list.done("Added " + key + " to " + ns + ".");
            else list.done("Saved " + key + ".", { item: key, run: () => list.call("PUT", url(key), { value: edit.value }) });
            setEdit(undefined);
            return true;
          }} />
      )}
      {remove && !site.taken_down && (
        <Action title={"Delete " + remove + " from " + ns + "?"} description="You can’t bring this value back."
          label="Delete value" pending="Deleting value…" danger cancel={() => setRemove("")}
          submit={async () => {
            await list.call("DELETE", url(remove));
            list.afterDelete(items.length);
            list.done("Deleted " + remove + " from " + ns + ".");
            setRemove("");
          }} />
      )}
    </>
  );
}

function ValueForm({ ns, item, save, cancel }: {
  ns: string; item?: Value; save: (key: string, value: unknown) => Promise<boolean>; cancel: () => void;
}) {
  const [key, setKey] = useState(item?.key || "");
  const [json, setJson] = useState(!!item && typeof item.value !== "string");
  const [text, setText] = useState(item ? valueText(item.value, true) : "");
  const [nameError, setNameError] = useState("");
  const [invalid, setInvalid] = useState(false);
  return (
    <Action title={(item ? "Edit value" : "Add value") + " · " + ns} description={item?.key}
      label={item ? "Save" : "Add value"} pending={item ? "Saving value…" : "Adding value…"} cancel={cancel}
      submit={async () => {
        if (!item && (!key.trim() || key === "." || key === "..")) return setNameError("Enter a name.");
        let value: unknown;
        try {
          value = parseValue(text, json);
        } catch {
          return setInvalid(true);
        }
        if (!await save(key, value)) setNameError(key + " already exists. Use Edit to change it.");
      }}>
      {!item && (
        <Field id="value-name" label="Name" error={nameError}>
          <Input id="value-name" value={key} onChange={(e) => { setKey(e.target.value); setNameError(""); }}
            aria-invalid={!!nameError} aria-describedby={nameError ? "value-name-msg" : undefined} />
        </Field>
      )}
      <Field id="value-format" label="Format">
        <NativeSelect id="value-format" className="w-full" value={json ? "json" : "text"}
          onChange={(e) => { setJson(e.target.value === "json"); setInvalid(false); }}>
          <option value="text">Plain text</option>
          <option value="json">JSON</option>
        </NativeSelect>
      </Field>
      <Field id="value" label="Value" error={invalid ? "Check the JSON or choose Plain text." : undefined}>
        <Textarea id="value" rows={6} code={json} value={text} aria-invalid={invalid} aria-describedby={invalid ? "value-msg" : undefined}
          onChange={(e) => { setText(e.target.value); setInvalid(false); }} />
      </Field>
    </Action>
  );
}
