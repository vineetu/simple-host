import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useApi } from "@/lib/api";
import { Button } from "@kit/components/ui/button";
import { Caret } from "./List";
import { Check } from "@kit/components/ui/choice";
import { FieldMessage, Label, Textarea } from "@kit/components/ui/input";
import { useToast } from "@kit/components/ui/toast";
import { sitePath, useMe, type Namespace, type Site } from "../../data";

/** Rules is who may read, add, change and delete each part of a store. */
export function Rules({ site, ns }: { site: Site; ns: Namespace }) {
  const me = useMe().data;
  const call = useApi();
  const qc = useQueryClient();
  const toast = useToast();
  const [text, setText] = useState(ns.rules ? JSON.stringify(ns.rules, null, 2) : "{}");
  const [spam, setSpam] = useState(ns.spam_check);
  const [error, setError] = useState("");
  return (
    <details className="group mt-8 border-t border-rule pt-2">
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-2 type-section [&::-webkit-details-marker]:hidden">
        <Caret />
        Who may read and write {ns.name}
      </summary>
      <p className="mt-1 mb-3 max-w-[70ch] text-sm text-ink-soft">
        For each table, and for “_values” and “_files”: who may read, add, change and delete (anyone, signed-in people, the person who added it,
        or only you). With no rules, only you can.
      </p>
      <Label htmlFor={"rules-" + ns.name}>Rules</Label>
      <Textarea id={"rules-" + ns.name} code rows={8} value={text} onChange={(e) => (setText(e.target.value), setError(""))} spellCheck={false} aria-invalid={!!error} />
      <Check checked={spam} onChange={setSpam}>
        Visitors who are not signed in pass a spam check before they add anything
      </Check>
      <Button
        onClick={async () => {
          let rules: unknown;
          try {
            rules = JSON.parse(text || "{}");
          } catch (e) {
            return setError("The rules are not valid JSON: " + (e as Error).message);
          }
          try {
            await call("PUT", sitePath(site, me, "/storage/" + encodeURIComponent(ns.name) + "/rules"), { rules, spam_check: spam });
            await qc.invalidateQueries({ queryKey: ["site", site.owner, site.name] });
            toast("Rules saved for " + ns.name + ".");
          } catch (e) {
            setError((e as Error).message);
          }
        }}
      >
        Save rules
      </Button>
      {error && <FieldMessage tone="bad">{error}</FieldMessage>}
    </details>
  );
}
