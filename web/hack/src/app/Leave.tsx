// Leave this event: one flow for every entry point (the old leave.js, same
// words). It always reads a fresh preview (GET E/leave) before it asks, draws
// the case the server names, and on a stale refusal reads it again and asks
// again with a note. After leaving it goes to Your events with a toast.
// Three cases: a participant (or someone still waiting, or turned down), a
// judge, a co-organiser. The last organiser cannot leave: the preview says
// why (it is blocked), and they end or delete the event instead.
import { useState } from "react";
import { Dialog, DialogActions } from "@kit/components/ui/dialog";
import { Button } from "@kit/components/ui/button";
import { useToast } from "@kit/components/ui/toast";
import { ApiError } from "@kit/api/call";
import { useHack, type LeavePreview } from "@/lib/client";
import { joinNames, possessive } from "@/lib/labels";
import { flash } from "@/lib/session";

const STALE = ["leave_state_changed", "last_organiser"];

function teammates(team: NonNullable<LeavePreview["team"]>) {
  const names = (team.others || []).slice();
  const extra = Math.max(0, (team.others_count || names.length) - names.length);
  if (extra > 0) names.push(extra === 1 ? "1 other" : extra + " others");
  const total = team.others_count != null ? team.others_count : (team.others || []).length;
  return joinNames(names) + " " + (total === 1 ? "keeps" : "keep");
}

/** waiting is a participant not let in yet ("pending"), or turned down ("rejected"). */
const waiting = (p: LeavePreview) => p.case === "participant" && (p.approval_status === "pending" || p.approval_status === "rejected");

/** participantWarning is the participant case's warning line (shared with a screen's danger-zone row). */
export function participantWarning(p: LeavePreview): string {
  const team = p.team;
  if (!team)
    return p.rejoin === "join"
      ? "You'll lose access to the event. You can join again while sign-up is open."
      : "You'll lose access to the event. Sign-up has closed, so you can't join again.";
  if (team.frozen) return `You'll lose access to the event. ${possessive(team.name)} entry and site stay as they are, and you won't be listed on the team any more.`;
  if (team.deleted_on_leave) return `You're the only member of ${team.name}, so the team, its entry and its website will be deleted for good.`;
  return `You'll leave ${team.name} and lose access to the event. ${teammates(team)} the team, its entry and its website.`;
}

type Ask = { title: string; lines: { text: string; muted?: boolean }[]; confirm: string };

/** ask is the dialog content for the case the server names, or null for a case this app does not know. */
export function ask(p: LeavePreview, title: string): Ask | null {
  if (waiting(p))
    return p.approval_status === "rejected"
      ? { title: `Leave ${title}?`, lines: [{ text: "It will be removed from your Home. You can apply again while the event takes applications, and the organisers decide again." }], confirm: "Leave event" }
      : { title: "Withdraw your application?", lines: [{ text: `Your application to ${title} and your answers will be removed. You can apply again while sign-up is open.` }], confirm: "Withdraw application" };
  switch (p.case) {
    case "participant": {
      const t = p.team;
      if (!t) return { title: `Leave ${title}?`, lines: [{ text: participantWarning(p) }], confirm: "Leave event" };
      if (t.frozen) return { title: `Leave ${title}?`, lines: [{ text: participantWarning(p) }, { text: "You can't rejoin this team.", muted: true }], confirm: "Leave event" };
      if (t.deleted_on_leave)
        return {
          title: `Leave ${title}?`,
          lines: [{ text: participantWarning(p) }, { text: "You'll lose access to the event. You can join again while sign-up is open.", muted: true }],
          confirm: "Delete team and leave",
        };
      return {
        title: `Leave ${title}?`,
        lines: [{ text: participantWarning(p) }, { text: `You can join again while sign-up is open, but not as part of ${t.name} unless they let you back in.`, muted: true }],
        confirm: "Leave event",
      };
    }
    case "judge": {
      const n = p.scored_teams || 0;
      return {
        title: `Leave ${title}?`,
        lines: [
          { text: n > 0 ? `You'll lose access to judging. Your scores for ${n} team${n === 1 ? "" : "s"} stay and still count in the results.` : "You'll lose access to judging." },
          { text: p.rejoin === "judge_link" ? "You can come back with the judge link until results are published." : "Results are out, so you can't rejoin as a judge.", muted: true },
        ],
        confirm: "Leave event",
      };
    }
    case "co_organiser": {
      const staying = (p.organisers_staying || []).filter(Boolean);
      return {
        title: `Leave ${title}?`,
        lines: [
          { text: `You'll stop being an organiser and lose access to everything here. ${joinNames(p.organisers_staying)} ${staying.length === 1 ? "keeps" : "keep"} running it.` },
          { text: "To come back, ask an organiser to invite you again.", muted: true },
        ],
        confirm: "Leave event",
      };
    }
  }
  return null;
}

/** doneText is the toast Your events shows afterwards. */
export function doneText(p: LeavePreview, title: string): string {
  if (waiting(p)) return p.approval_status === "rejected" ? `You left ${title}.` : `You withdrew your application to ${title}.`;
  return `You left ${title}.`;
}

type State = { preview: LeavePreview; warn?: string } | null;

/** useLeave returns [open(slug, title), the dialog to render]. */
export function useLeave(): [(slug: string, title: string) => void, React.ReactNode] {
  const api = useHack();
  const toast = useToast();
  const [ev, setEv] = useState<{ slug: string; title: string } | null>(null);
  const [state, setState] = useState<State>(null);
  const [blocked, setBlocked] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const load = async (slug: string, title: string, warn?: string) => {
    setEv({ slug, title });
    setState(null);
    try {
      const preview = await api.event.leavePreview(slug);
      if (preview.blocked) {
        setBlocked(preview.blocked.message || "This event can't be left right now.");
        return;
      }
      if (!ask(preview, title)) {
        toast("This event can't be left right now.", { bad: true });
        return;
      }
      setState({ preview, warn });
    } catch (e) {
      if ((e as ApiError).status !== 401) toast((e as Error).message, { bad: true });
    }
  };

  const close = () => setState(null);
  const go = async () => {
    if (!state || !ev) return;
    setBusy(true);
    try {
      await api.event.leave(ev.slug, { confirm: ev.slug });
      flash(doneText(state.preview, ev.title));
      location.assign("/events");
    } catch (e) {
      const err = e as ApiError;
      if (STALE.includes(err.code)) await load(ev.slug, ev.title, "Something changed while this was open. Check the details again.");
      else if (err.status !== 401) {
        close();
        toast(err.message, { bad: true });
      }
    } finally {
      setBusy(false);
    }
  };

  let dialog: React.ReactNode = null;
  if (blocked && ev)
    dialog = (
      <Dialog open onOpenChange={() => setBlocked(null)} title={`Leave ${ev.title}?`} description={blocked}>
        <DialogActions>
          <Button variant="primary" onClick={() => setBlocked(null)}>
            OK
          </Button>
        </DialogActions>
      </Dialog>
    );
  else if (state && ev) {
    const simple = ask(state.preview, ev.title)!;
    dialog = (
      <Dialog open onOpenChange={(o) => !o && close()} title={simple.title}>
        {state.warn && (
          <p role="alert" className="mb-3 rounded-field border border-bad px-3 py-2 text-sm text-bad">
            {state.warn}
          </p>
        )}
        {simple.lines.map((l, i) => (
          <p key={i} className={l.muted ? "mt-2 text-sm text-ink-soft" : "mt-2"}>
            {l.text}
          </p>
        ))}
        <DialogActions>
          <Button onClick={close}>Cancel</Button>
          <Button variant="danger" onClick={go} disabled={busy}>
            {simple.confirm}
          </Button>
        </DialogActions>
      </Dialog>
    );
  }
  return [(slug, title) => void load(slug, title), dialog];
}
