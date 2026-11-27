// Settings → Results: how teams are ranked, what the public page shows
// once results are published, and people's choice (one switch: voting is
// open during Judging for anyone signed in). Publishing itself is on Home and Results.
import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Badge } from "@kit/components/ui/badge";
import { Check } from "@kit/components/ui/choice";
import { FieldMessage, Label, NativeSelect } from "@kit/components/ui/input";
import { useToast } from "@kit/components/ui/toast";
import { useHack } from "@/lib/client";
import { Failed } from "@/app/states";
import type { TabProps } from "./Settings";
import { errorText, Panel } from "./common";
import { locks, SaveRow, submit, TabLoading, useAnchor } from "./settings-ui";
import { useUnsaved } from "@kit/guard/unsaved";
import { LockNote } from "@/shared/locks";

type Scoring = { score_mode?: string; public_scores?: boolean; public_ranks?: boolean };
/** GET/PUT E/voting: people's choice on or off. */
type Voting = { enabled?: boolean; status?: string };
type Results = { results?: unknown[] | null; full_ranking?: boolean } | unknown[];

const STATUS: Record<string, [string, "ok" | "neutral" | "down"]> = {
  open: ["Voting open", "ok"],
  upcoming: ["Voting upcoming", "neutral"],
  closed: ["Voting closed", "neutral"],
  disabled: ["Voting off", "neutral"],
};

export function ResultsTab({ d }: TabProps) {
  const api = useHack();
  const qc = useQueryClient();
  const toast = useToast();
  const ev = d.event;
  const slug = ev.slug;
  const lock = locks(d).settings;
  const off = !!lock;
  const scoring = useQuery({ queryKey: ["judging-settings", slug], queryFn: () => api.judging.settings(slug) as Promise<Scoring> });
  const results = useQuery({ queryKey: ["results", slug], queryFn: () => api.voting.results(slug) as Promise<Results> });
  const voting = useQuery({ queryKey: ["voting", slug], queryFn: () => api.voting.settings(slug) as Promise<Voting> });
  const s = scoring.data;
  const v = voting.data;
  const published = Array.isArray(results.data) ? results.data : results.data?.results || null;
  const fullRanking = !Array.isArray(results.data) && !!results.data?.full_ranking;

  const [scoreMode, setScoreMode] = useState("raw");
  const [vis, setVis] = useState({ full: false, scores: false, ranks: false });
  const [busy, setBusy] = useState("");
  const [err, setErr] = useState<Record<string, string>>({});
  useEffect(() => {
    if (s) setScoreMode(s.score_mode || "raw");
  }, [s]);
  useEffect(() => {
    if (s) setVis({ full: fullRanking, scores: !!s.public_scores, ranks: !!s.public_ranks });
  }, [s, fullRanking]);
  const dirty = {
    ranking: !!s && scoreMode !== (s.score_mode || "raw"),
    vis: !!s && (vis.full !== fullRanking || vis.scores !== !!s.public_scores || vis.ranks !== !!s.public_ranks),
  };
  useUnsaved(Object.values(dirty).some(Boolean));
  const ready = !scoring.isPending && !results.isPending && !voting.isPending;
  useAnchor(ready);
  if (!ready) return <TabLoading />;
  if (scoring.isError || voting.isError) return <Failed error={scoring.error || voting.error} retry={() => void Promise.all([scoring.refetch(), voting.refetch(), results.refetch()])} />;

  const run = async (part: string, fn: () => Promise<unknown>, done = "Saved") => {
    setBusy(part);
    setErr({ ...err, [part]: "" });
    try {
      await fn();
      toast(done);
    } catch (e) {
      setErr({ ...err, [part]: errorText(e) });
    } finally {
      setBusy("");
    }
  };
  const saveScoring = (body: Scoring) =>
    api.judging.setSettings(slug, body).then((r) => {
      qc.setQueryData(["judging-settings", slug], { ...s, ...(r as Scoring) });
    });
  const saveVis = () =>
    run("vis", async () => {
      await saveScoring({ public_scores: vis.scores, public_ranks: vis.ranks });
      if (published) {
        await api.voting.setResults(slug, { full_ranking: vis.full });
        await qc.invalidateQueries({ queryKey: ["results", slug] });
      }
    });
  const setVoting = (enabled: boolean) =>
    run("voting", async () => {
      const r = (await api.voting.setSettings(slug, { enabled })) as Voting;
      qc.setQueryData(["voting", slug], { ...v, ...r });
    });
  const [label, tone] = STATUS[v?.status || "disabled"] || STATUS.disabled;

  return (
    <>
      <LockNote reason={lock} />
      <Panel id="ranking" title="How teams are ranked">
        <form onSubmit={submit(() => void run("ranking", () => saveScoring({ score_mode: scoreMode })))}>
          <Label htmlFor="res-score-mode">Score used for ranking</Label>
          <NativeSelect id="res-score-mode" value={scoreMode} disabled={off} onChange={(e) => setScoreMode(e.target.value)} className="w-full max-w-md">
            <option value="normalised">Average, adjusted for strict and generous judges</option>
            <option value="raw">Average score</option>
          </NativeSelect>
          <SaveRow busy={busy === "ranking"} disabled={off || !dirty.ranking} error={err.ranking} />
        </form>
      </Panel>
      <Panel title="Show on the public page" sub="Tip: Full ranking with scores off lists every team without a scoreboard.">
        <form onSubmit={submit(saveVis)}>
          <Label htmlFor="res-visibility">Visibility</Label>
          <NativeSelect id="res-visibility" value={String(vis.full)} disabled={off || !published} onChange={(e) => setVis({ ...vis, full: e.target.value === "true" })} className="w-full max-w-md">
            <option value="true">Full ranking</option>
            <option value="false">Winners only</option>
          </NativeSelect>
          <Check checked={vis.scores} disabled={off} onChange={(on) => setVis({ ...vis, scores: on })} hint="Teams always see their own score.">
            Show scores
          </Check>
          <Check checked={vis.ranks} disabled={off} onChange={(on) => setVis({ ...vis, ranks: on })}>
            Show ranks
          </Check>
          <SaveRow busy={busy === "vis"} disabled={off || !dirty.vis} error={err.vis} note={!published && !off ? "Publish results first to control what the public page shows." : undefined} />
        </form>
      </Panel>
      <Panel id="voting" title="People’s choice" action={<Badge tone={tone}>{label}</Badge>}>
        <Check
          checked={!!v?.enabled}
          disabled={off || busy === "voting"}
          onChange={(on) => void setVoting(on)}
          hint="Voting is open during Judging, for anyone signed in. One vote each, never for their own team. The counts show when you publish results."
        >
          Let people vote for their favourite team
        </Check>
        {err.voting && <FieldMessage tone="bad">{err.voting}</FieldMessage>}
      </Panel>
    </>
  );
}
