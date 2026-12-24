import { supportURL } from "@kit/lib/brand";
// One site: its name, address and state at the top with Open site (the one
// filled button), then its sections as tabs. The open tab is the #hash.
import { Link, useLocation, useNavigate, useParams } from "react-router";
import { ApiError } from "@/lib/api";
import { Button } from "@kit/components/ui/button";
import { Menu } from "@kit/components/ui/menu";
import { useEffect, useRef, useState } from "react";
import { useSiteActions } from "../SiteActions";
import { Versions } from "./Versions";
import { EmptyState } from "@kit/components/ui/empty-state";
import { Notice } from "@kit/components/ui/notice";
import { Skeleton } from "@kit/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@kit/components/ui/tabs";
import { Badge } from "@kit/components/ui/badge";
import { ACCESS_WORDS, host, useMe, useSite, type Site } from "../data";
import { External, SiteState } from "../bits";
import { Visitors } from "./Visitors";
import { WhoCanOpen } from "./WhoCanOpen";
import { Files } from "./Files";
import { SavedData } from "./SavedData";
import { Address } from "./Address";
import { Alerts } from "./Alerts";
import { Settings } from "./Settings";

const TABS = [
  ["visitors", "Visitors"],
  ["versions", "Versions"],
  ["files", "Files"],
  ["data", "Saved data"],
  ["access", "Who can open"],
  ["address", "Address"],
  ["alerts", "Alerts"],
  ["settings", "Settings"],
] as const;

export function SitePage() {
  const { owner = "", name = "" } = useParams();
  const q = useSite(owner, name);
  return (
    <div className="pt-4">
      <Link to="/dashboard" className="inline-flex min-h-11 items-center text-sm">
        ← Your sites
      </Link>
      {q.isPending ? (
        <Loading />
      ) : q.isError ? (
        (q.error as ApiError).status === 404 ? (
          <EmptyState
            title={"No site called " + name}
            action={
              <Button asChild>
                <Link to="/dashboard">Back to your sites</Link>
              </Button>
            }
          >
            It may have been deleted, renamed with its owner's new name, or belong to a team you are not in.
          </EmptyState>
        ) : (
          <EmptyState title={"Could not load " + name} action={<Button onClick={() => q.refetch()}>Try again</Button>}>
            {(q.error as Error).message}
          </EmptyState>
        )
      ) : (
        <Loaded site={q.data} />
      )}
    </div>
  );
}

function Loading() {
  return (
    <div role="status" aria-label="Loading the site">
      <Skeleton className="mt-3 h-9 w-56" />
      <Skeleton className="mt-2 h-5 w-72 max-w-full" />
      <Skeleton className="mt-6 h-11" />
      <Skeleton className="mt-6 h-40" />
    </div>
  );
}

function Loaded({ site }: { site: Site }) {
  const me = useMe().data!;
  const { hash, state } = useLocation();
  const navigate = useNavigate();
  const actions = useSiteActions(site, true);
  const [upload, setUpload] = useState(false);
  const sections = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!state?.focusSection) return;
    const heading = sections.current?.querySelector<HTMLElement>('[role="tabpanel"][data-state="active"] h2');
    if (heading) {
      heading.tabIndex = -1;
      heading.focus();
    }
  }, [state]);
  const tab = TABS.some(([t]) => "#" + t === hash) ? hash.slice(1) : "visitors";
  const show = (t: string) => navigate({ hash: t === "visitors" ? "" : t }, { replace: true });

  const action = tab === "files" || tab === "alerts" || (tab === "versions" && !site.live_version) ? "ghost" : "primary";

  return (
    <>
      <header className="relative mt-2 flex flex-wrap items-start justify-between gap-x-6 gap-y-3 lg:pr-14">
        <div className="min-w-0 flex-[1_1_18rem]">
          <h1 className="type-page flex min-h-11 items-center break-all max-lg:pr-14">{site.name}</h1>
          <a href={site.url} target="_blank" rel="noopener" className="inline-flex min-h-11 min-w-0 max-w-full items-center" title={host(site.url)}>
            <span className="truncate" title={host(site.url)}>{host(site.url)}</span>
          </a>
          <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-ink-soft">
            <SiteState s={site} />
            <Badge>{ACCESS_WORDS[site.access] || site.access}</Badge>
            {site.owner !== me.handle && <span>Team {site.owner}</span>}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {!site.taken_down && (site.offline ? (
            <Button variant={action} disabled={actions.busy} onClick={actions.toggle}>{actions.toggleLabel}</Button>
          ) : site.live_version > 0 && (
            <Button variant={action} asChild className="gap-2 px-5">
              <a href={site.url} target="_blank" rel="noopener" aria-label="Open site in a new tab">Open site <External /></a>
            </Button>
          ))}
          <Button onClick={actions.copy} variant="ghost" className="px-3 text-sm" aria-live="polite">{actions.copyLabel}</Button>
          {!site.taken_down && (
            <div className="absolute top-0 right-0">
              <Menu label={"Actions for " + actions.name} items={actions.items} disabled={actions.busy} />
            </div>
          )}
        </div>
      </header>
      {actions.dialogs}
      {site.taken_down ? (
        <Notice tone="bad" title="The operator took this site down">
          You can’t make changes. <a href={supportURL}>Support</a>
        </Notice>
      ) : site.offline && (
        <Notice tone="bad" title="This site is offline">Visitors can’t open it or save anything.</Notice>
      )}

      <Tabs ref={sections} value={tab} onValueChange={show} className="mt-5">
        <TabsList aria-label={"Parts of " + site.name} className="mx-0 grid grid-cols-4 gap-x-1 overflow-visible px-0 lg:flex">
          {TABS.map(([t, label]) => (
            <TabsTrigger key={t} value={t} className="px-1 text-sm leading-tight whitespace-normal data-[state=active]:after:bottom-0 md:px-1 lg:flex-auto lg:text-base lg:whitespace-nowrap">
              {label}
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value="visitors">
          <Visitors site={site} />
        </TabsContent>
        <TabsContent value="versions">
          <Versions site={site} upload={() => { setUpload(true); show("files"); }} />
        </TabsContent>
        <TabsContent value="files">
          <Files site={site} upload={upload} setUpload={setUpload} versions={() => show("versions")} />
        </TabsContent>
        <TabsContent value="data">
          <SavedData site={site} />
        </TabsContent>
        <TabsContent value="access">
          <WhoCanOpen site={site} />
        </TabsContent>
        <TabsContent value="address">
          <Address site={site} />
        </TabsContent>
        <TabsContent value="alerts">
          <Alerts site={site} />
        </TabsContent>
        <TabsContent value="settings">
          <Settings site={site} actions={actions} />
        </TabsContent>
      </Tabs>
    </>
  );
}
