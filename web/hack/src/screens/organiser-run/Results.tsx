// Results (/e/{slug}/manage?s=results): whether results are published (and
// whether scores changed since), the live standings on request, and the three
// downloads. Publishing itself happens on Home, as before.
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@kit/components/ui/button";
import { Notice } from "@kit/components/ui/notice";
import { PageTitle, Section } from "@kit/components/ui/page-shell";
import { Skeleton } from "@kit/components/ui/skeleton";
import { paths, useHack } from "@/lib/client";
import type { CsvExport } from "@/lib/client/exports";
import { zonedDate } from "@/lib/time";
import { href } from "@/routes/resolve";
import { useEventDetail } from "@/app/data";
import { AppLink } from "@/app/nav";
import { Failed } from "@/app/states";
import type { ScreenProps } from "@/routes/registry";
import { useDownload } from "./common";
import { publishedRows, rankText, scoreHeading, scoreText, scoresChangedSincePublish, type Standing } from "./data-overview";

const DOWNLOADS: [CsvExport | "entries", string, string][] = [
  ["entries", "Entries and team sites (.zip)", "-entries.zip"],
  ["results", "Results (CSV)", "-results.csv"],
  ["people", "People (CSV)", "-people.csv"],
];

function StandingsTable({ rows }: { rows: Standing[] }) {
  if (!rows.length) return <p className="text-ink-soft">No team has a score yet.</p>;
  return (
    <table className="w-full border-collapse text-[15px] tabular-nums" aria-label="Current standings">
      <thead>
        <tr>
          {["Rank", "Team", scoreHeading(rows)].map((h) => (
            <th key={h} className="border-b border-rule bg-paper-lo px-2 py-1 text-left type-label text-ink-soft last:font-normal first:pl-3">
              {h}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.team_id}>
            <td className="border-b border-rule px-2 py-2 pl-3">{rankText(r)}</td>
            <td className="border-b border-rule px-2 py-2">{r.team_name || "A team"}</td>
            <td className="border-b border-rule px-2 py-2">{scoreText(r)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Preview({ rows }: { rows: Standing[] }) {
  return (
    <details className="mt-6 rounded-wobble border border-rule bg-card px-4 md:px-5">
      <summary className="flex min-h-12 cursor-pointer items-center type-section">Preview current standings</summary>
      <div className="pb-4">
        <StandingsTable rows={rows} />
        {rows[0]?.deciding_mode === "normalised" && <p className="mt-2 text-sm text-ink-soft">Evening out scores can take a total slightly above 100 or below 0.</p>}
      </div>
    </details>
  );
}

export default function Results({ match }: ScreenProps) {
  const slug = match.slug!;
  const api = useHack();
  const ev = useEventDetail(slug).data!.event;
  const download = useDownload();
  const [busy, setBusy] = useState("");
  const q = useQuery({
    queryKey: ["results-screen", slug],
    queryFn: async () => {
      const pub = await api.voting.results(slug);
      return { results: publishedRows(pub), preview: ((pub as { standings?: Standing[] }).standings || []) as Standing[] };
    },
  });
  const title = <PageTitle sub="Preview and share your standings.">Results</PageTitle>;
  if (q.isPending)
    return (
      <>
        {title}
        <div role="status" aria-busy="true" aria-label="Loading results" className="mt-6">
          <Skeleton className="h-16 w-full" />
          <Skeleton className="mt-4 h-12 w-full" />
          <Skeleton className="mt-4 h-28 w-full" />
        </div>
      </>
    );
  if (q.isError)
    return (
      <>
        {title}
        <Failed error={q.error} retry={() => q.refetch()} />
      </>
    );
  const { results, preview } = q.data;
  const published = !!results?.length;
  const stale = scoresChangedSincePublish(results, preview);
  const when = published ? zonedDate(ev.results_published_at as string | undefined, ev.time_zone) : "";
  const secondary = "Publishing takes a snapshot. Publish again if scores change.";
  const home = href("organiser", slug, "overview");

  return (
    <>
      {title}
      {published ? (
        <Notice title={when ? "Published " + when : "Published"}>{secondary}</Notice>
      ) : (
        <Notice tone="bad" title="Not published yet">
          {secondary}
        </Notice>
      )}
      {!published && (
        <p>
          Publish from <AppLink to={home}>Home</AppLink> when ready.
        </p>
      )}
      {stale && (
        <p className="mt-2 text-sm text-ink-soft">
          Scores have changed since you published. Publish again from <AppLink to={home}>Home</AppLink>.
        </p>
      )}
      <Preview rows={preview} />
      <Section title="Downloads" className="mt-7">
        <div className="flex flex-wrap gap-2.5">
          {DOWNLOADS.map(([what, label, suffix]) => (
            <Button
              key={what}
              disabled={busy === what}
              onClick={async () => {
                setBusy(what);
                await download(what === "entries" ? paths.entries(slug) : paths.csv(slug, what), slug + suffix);
                setBusy("");
              }}
            >
              {label}
            </Button>
          ))}
        </div>
      </Section>
      <p className="mt-6">
        <AppLink to={href("organiser", slug, "settings") + "&tab=results"} className="inline-flex min-h-11 items-center">
          Results settings
        </AppLink>
      </p>
    </>
  );
}
