// Settings → Entries: the deadline, what teams hand in, and whether teams
// and judges get the fixed reminders before their deadlines.
import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { AskDialog } from "@kit/components/ui/dialog";
import { Button } from "@kit/components/ui/button";
import { Check } from "@kit/components/ui/choice";
import { Field, FieldMessage, Input, Label, NativeSelect } from "@kit/components/ui/input";
import { Notice } from "@kit/components/ui/notice";
import { useToast } from "@kit/components/ui/toast";
import { useHack } from "@/lib/client";
import { dateTime } from "@/lib/time";
import { href } from "@/routes/resolve";
import { AppLink } from "@/app/nav";
import { Failed } from "@/app/states";
import type { TabProps } from "./Settings";
import { errorText, localInput, Panel, useRefreshEvent } from "./common";
import { impactLine, SHOW_OPTS, SHOW_ROWS, SUMMARY_OPTS, SUMMARY_ROWS, type FieldMode, type Fields } from "./settings";
import { SaveRow, submit, TabLoading, useAnchor } from "./settings-ui";
import { useUnsaved } from "@kit/guard/unsaved";
import { LockNote, writeLock } from "@/shared/locks";

type Rules = { fields?: Fields; editable?: boolean; has_tracks?: boolean; summary?: string };
/** GET E/entry-rules, and PUT's answer (with the teams a tighter rule leaves short). */
type RulesAnswer = { rules?: Rules; editable?: boolean; affected?: string[] };
const rulesOf = (a: RulesAnswer, editable = a.editable): Rules => ({ ...(a.rules || {}), editable });

function Deadline({ d }: TabProps) {
  const api = useHack();
  const toast = useToast();
  const slug = d.event.slug;
  const ev = d.event;
  const refresh = useRefreshEvent(slug);
  const lock = writeLock(d);
  const saved = localInput(ev.submission_deadline, ev.time_zone);
  const [value, setValue] = useState(saved);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => setValue(saved), [saved]);
  useUnsaved(value !== saved);
  const put = async (v: string) => {
    await api.event.update(slug, { submission_deadline: v });
    await refresh();
  };
  const save = async () => {
    if (!value) return setError("Choose a date and time.");
    setError("");
    setBusy(true);
    try {
      await put(value);
      toast("Saved");
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const clear = async () => {
    setError("");
    const before = saved;
    try {
      await put("");
      toast("Deadline cleared. Teams can keep changing sites and entries until you set a new one.", {
        undo: { label: "Undo", run: () => void put(before).catch((e) => toast(errorText(e), { bad: true })) },
      });
    } catch (e) {
      setError(errorText(e));
    }
  };
  if (ev.stage === "archived")
    return (
      <Panel id="deadline" title="Deadline">
        <p>{ev.submission_deadline ? "Entries closed " + dateTime(ev.submission_deadline, ev) + "." : "No deadline was set."}</p>
      </Panel>
    );
  return (
    <Panel id="deadline" title="Deadline">
      <form onSubmit={submit(save)} noValidate>
        <Field
          id="deadline-input"
          label={"Entries close · " + (ev.time_zone || "UTC")}
          error={error}
          hint={
            <>
              {ev.submission_deadline ? "Entries close " + dateTime(ev.submission_deadline, ev) + "." : "No deadline yet."} At the deadline, each team’s entry is what it has then. One still missing something is judged too,
              marked Incomplete. You can exclude one on <AppLink to={href("organiser", slug, "entries")}>Entries</AppLink>.
            </>
          }
        >
          <Input id="deadline-input" type="datetime-local" value={value} disabled={!!lock} onChange={(e) => setValue(e.target.value)} className="max-w-72" aria-invalid={!!error} />
        </Field>
        {["judging", "results"].includes(ev.stage) && <p className="text-sm text-ink-soft">To reopen, move the event back to Building on Home.</p>}
        <SaveRow label="Save deadline" busy={busy} disabled={!!lock}>
          <Button disabled={!!lock || !ev.submission_deadline} onClick={() => void clear()}>
            Clear deadline
          </Button>
        </SaveRow>
      </form>
    </Panel>
  );
}

function HandIn({ d }: TabProps) {
  const api = useHack();
  const qc = useQueryClient();
  const toast = useToast();
  const slug = d.event.slug;
  const q = useQuery({ queryKey: ["entry-rules", slug], queryFn: async () => rulesOf((await api.entries.rules(slug)) as RulesAnswer) });
  const [rules, setRules] = useState<Rules | null>(null);
  const [impact, setImpact] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    if (q.data) setRules(q.data);
  }, [q.data]);
  const dirty = !!rules && !!q.data && JSON.stringify(rules) !== JSON.stringify(q.data);
  useUnsaved(dirty);
  if (q.isPending) return <TabLoading />;
  if (q.isError) return <Failed error={q.error} retry={() => q.refetch()} />;
  if (!rules) return null;
  const lock = writeLock(d) || (rules.editable === false ? "These stopped changing at the deadline." : "");
  const mode = (f: string) => (rules.fields?.[f] || "optional") as FieldMode;
  const tracks = ((d.event.tracks as unknown[]) || []).length;

  const body = () => ({ fields: rules.fields });
  const put = async () => {
    setBusy(true);
    try {
      const r = (await api.entries.setRules(slug, body())) as RulesAnswer;
      qc.setQueryData(["entry-rules", slug], rulesOf(r, true));
      void qc.invalidateQueries({ queryKey: ["entry-rules", slug] });
      toast("Saved");
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const save = async () => {
    setError("");
    setBusy(true);
    let line = "";
    try {
      const dr = (await api.entries.setRules(slug, body(), true)) as RulesAnswer;
      line = impactLine(dr.affected);
    } catch (e) {
      setBusy(false);
      return setError(errorText(e) || "Could not check the impact of this change");
    }
    setBusy(false);
    if (line) setImpact(line);
    else await put();
  };
  const row = (r: { id: string; label: string; help?: string }, opts: [FieldMode, string][]) => (
    <li key={r.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 border-b border-rule py-2 last:border-b-0">
      <div className="min-w-0 flex-[1_1_14rem]">
        <Label htmlFor={"rule-" + r.id} className="mb-0 text-base text-ink">
          {r.label}
        </Label>
        {r.help && <p className="text-sm text-ink-soft">{r.help}</p>}
      </div>
      <NativeSelect id={"rule-" + r.id} value={mode(r.id)} disabled={!!lock} onChange={(e) => setRules({ ...rules, fields: { ...(rules.fields || {}), [r.id]: e.target.value as FieldMode } })} className="w-40">
        {opts.map(([v, t]) => (
          <option key={v} value={v}>
            {t}
          </option>
        ))}
      </NativeSelect>
    </li>
  );
  const summary = SUMMARY_ROWS.filter((r) => r.id !== "track" || rules.has_tracks).map((r) => (r.id === "track" ? { ...r, help: tracks + " tracks in this event" } : r));
  return (
    <Panel id="entry-rules" title="What teams hand in" sub="Change any line. An entry missing something Required at the deadline is still judged, marked Incomplete.">
      {lock && <Notice title={lock} />}
      <form onSubmit={submit(save)} id="handin">
        <h3 className="mt-1 type-label text-ink-soft">Summary card</h3>
        <ul className="m-0 list-none p-0">
          <li className="flex flex-wrap items-center gap-x-4 border-b border-rule py-2">
            <div className="min-w-0 flex-[1_1_14rem]">
              <p className="text-base">Project name</p>
              <p className="text-sm text-ink-soft">Always required</p>
            </div>
            <span className="w-40 px-3 text-ink-soft">Required</span>
          </li>
          {summary.map((r) => row(r, SUMMARY_OPTS))}
        </ul>
        <h3 className="mt-5 type-label text-ink-soft">Show your work</h3>
        <ul className="m-0 list-none p-0">{SHOW_ROWS.map((r) => row(r, SHOW_OPTS))}</ul>
        <p className="mt-2 text-sm text-ink-soft">One of: teams need at least one of the lines marked One of.{rules.summary ? " Here: " + rules.summary + "." : ""}</p>
        <SaveRow primary busy={busy} disabled={!!lock || !dirty} error={error} />
      </form>
      <AskDialog open={!!impact} onOpenChange={(o) => !o && setImpact("")} title="Save these changes to what teams hand in?" body={impact} confirmLabel="Save" onConfirm={put} />
      {error && !dirty && <FieldMessage tone="bad">{error}</FieldMessage>}
    </Panel>
  );
}

export function EntriesTab({ d }: TabProps) {
  useAnchor(true);
  return (
    <>
      <LockNote reason={writeLock(d)} />
      <Deadline d={d} />
      <HandIn d={d} />
      <Reminders d={d} />
    </>
  );
}

/** Reminders is the one switch for the fixed reminders (GET/PUT E/reminders {on}). */
function Reminders({ d }: TabProps) {
  const api = useHack();
  const qc = useQueryClient();
  const toast = useToast();
  const slug = d.event.slug;
  const lock = writeLock(d);
  const q = useQuery({ queryKey: ["reminders", slug], queryFn: () => api.event.reminders(slug) as Promise<{ on?: boolean }> });
  const [busy, setBusy] = useState(false);
  const set = async (on: boolean) => {
    setBusy(true);
    try {
      const r = (await api.event.setReminders(slug, { on })) as { on?: boolean };
      qc.setQueryData(["reminders", slug], r);
      toast(on ? "Reminders are on" : "Reminders are off");
    } catch (e) {
      toast(errorText(e) || "Could not save reminders.", { bad: true });
    } finally {
      setBusy(false);
    }
  };
  return (
    <Panel id="reminders" title="Reminders">
      {q.isPending ? (
        <TabLoading />
      ) : q.isError ? (
        <Failed error={q.error} retry={() => q.refetch()} />
      ) : (
        <Check
          checked={!!q.data.on}
          disabled={!!lock || busy}
          onChange={(on) => void set(on)}
          hint="Teams still missing something are emailed 24 hours and 1 hour before their deadline. Judges with teams left are reminded 24 hours before judging closes."
        >
          Send reminders
        </Check>
      )}
    </Panel>
  );
}
