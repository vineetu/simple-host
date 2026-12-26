import { useEffect, useMemo, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { ActionsProvider } from "@kit/admin/actions";
import { useAdmin, type AdminData } from "@kit/admin/data";
import { GrowthTab } from "@kit/admin/Growth";
import { Network } from "@kit/admin/Network";
import { OverviewTab } from "@kit/admin/Overview";
import { UsersTab, usersStart } from "@kit/admin/Users";
import { PageTitle } from "@kit/components/ui/page-shell";
import { Stat } from "@kit/components/ui/stat";
import { SectionTabs, TabsContent } from "@kit/components/ui/tabs";
import { useMe } from "@/app/data";
import { Failed, Loading } from "@/app/states";
import { useHack } from "@/lib/client";
import type { AdminEvent } from "@/lib/client/operator";
import { Events, eventsStart } from "./Events";
import { Reports, Sites, start } from "./Sites";
import { siteRows } from "./data";

const sections = ["Overview", "Events", "People", "Sites", "Reports", "Growth", "Network"].map(label => ({ id: label.toLowerCase(), label }));
const accountLabels = { suspend: "Suspend account", restore: "Restore account", suspended: "Account suspended.", restored: "Account restored." };

export default function Admin() {
  const me = useMe();
  useEffect(() => {
    if (me.isSuccess && !me.data.operator) location.reload();
  }, [me.isSuccess, me.data]);
  if (me.isError) return <Failed error={me.error} retry={me.refetch} />;
  if (!me.data?.operator) return <Loading />;
  return <><PageTitle>Admin</PageTitle><Lists /></>;
}

function Lists() {
  const api = useHack();
  const admin = useAdmin();
  const all = useQuery({ queryKey: ["admin", "events"], queryFn: api.operator.events, retry: false });
  const error = admin.error || all.error;
  if (error) return <Failed error={error} retry={() => { void admin.refetch(); void all.refetch(); }} />;
  if (!admin.data || !all.data) return <Loading />;
  return <ActionsProvider accountLabels={accountLabels}><Console d={admin.data} events={all.data} /></ActionsProvider>;
}

function Console({ d, events }: { d: AdminData; events: AdminEvent[] }) {
  const { hash } = useLocation();
  const navigate = useNavigate();
  const tab = sections.find(s => "#" + s.id === hash)?.id ?? "overview";
  const show = (id: string) => navigate({ hash: id === "overview" ? "" : id });
  const [filters, setFilters] = useState(eventsStart);
  const [people, setPeople] = useState(usersStart);
  const [sites, setSites] = useState(start);
  const rows = useMemo(() => siteRows(events, d.sites), [events, d.sites]);
  const stored = new Map(rows.filter(r => r.site).map(r => [r.id, r]));
  const organised = new Map<string, string[]>();
  for (const e of events) for (const id of e.organiser_ids) organised.set(id, [...(organised.get(id) || []), e.title]);
  const figures = [
    { label: "Events", value: events.length, open: () => { setFilters(eventsStart); show("events"); } },
    { label: "Events taken down", value: events.filter(e => e.taken_down).length, open: () => { setFilters({ ...eventsStart, status: "Taken down" }); show("events"); } },
    { label: "Teams", value: events.reduce((n, e) => n + e.teams.length, 0), open: () => { setFilters({ ...eventsStart, sorting: [{ id: "teams", desc: true }] }); show("events"); } },
    { label: "Reports shown", value: d.overview.reports.length, open: () => show("reports") },
  ];

  return (
    <SectionTabs label="Admin sections" phoneLabel="Admin section" options={sections} value={tab} onValueChange={show} className="mt-4">
      <TabsContent value="overview">
        <OverviewTab
          d={d}
          network={false}
          people="People"
          liveSite={s => stored.get(s.id)?.status === "Live"}
          siteOwner={s => stored.get(s.id)?.event.title || "—"}
          extra={figures.map(f => <button key={f.label} className="min-w-0 cursor-pointer text-left hover:underline" onClick={f.open}><Stat label={f.label} value={f.value} /></button>)}
          go={to => {
            if (to === "users") { setPeople(usersStart); show("people"); }
            else if (to === "restrictions") show("reports");
            else {
              setSites(to === "sites" ? { ...start, filter: "Live" } : { ...start, sorting: [{ id: to === "sites-by-views" ? "views" : "size", desc: true }] });
              show("sites");
            }
          }}
        />
      </TabsContent>
      <TabsContent value="events" forceMount className="data-[state=inactive]:hidden">
        <Events events={events} people={d.byId} sites={rows} st={filters} set={setFilters} />
      </TabsContent>
      <TabsContent value="people" forceMount className="data-[state=inactive]:hidden">
        <UsersTab d={d} st={people} set={setPeople}
          activity={{ id: "events", header: "Events organised", accessorFn: u => organised.get(u.id)?.length || 0, sortDescFirst: true, meta: { sortNames: ["Most first", "Fewest first"] } }}
          details={u => <p>{organised.get(u.id)?.join(", ")}</p>} />
      </TabsContent>
      <TabsContent value="sites" forceMount className="data-[state=inactive]:hidden">
        <Sites rows={rows} st={sites} set={setSites} />
      </TabsContent>
      <TabsContent value="reports" forceMount className="data-[state=inactive]:hidden">
        <Reports d={d} rows={rows} events={events} />
      </TabsContent>
      <TabsContent value="growth"><GrowthTab wrap /></TabsContent>
      <TabsContent value="network"><Network d={d} /></TabsContent>
    </SectionTabs>
  );
}
