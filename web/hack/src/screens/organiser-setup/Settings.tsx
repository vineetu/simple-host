// Settings (/e/{slug}/manage?s=settings&tab=…): the event's rules and
// administration, one section at a time in nine tabs (navigation.json's
// settings_tabs). Public page content is on Event page. Each tab loads what
// it needs; an old #anchor link opens the tab that holds that section.
import type { ComponentType } from "react";
import { PageTitle } from "@kit/components/ui/page-shell";
import { SectionTabs, TabsContent } from "@kit/components/ui/tabs";
import { useEventDetail } from "@/app/data";
import { Loading } from "@/app/states";
import type { EventDetail } from "@/lib/client";
import type { ScreenProps } from "@/routes/registry";
import { useTab } from "./common";
import { HASH_TAB, SETTINGS_TABS, TAB_LABEL, type SettingsTab } from "./settings";
import { LinksTab, OrganisersTab } from "./settings-admin";
import { DangerTab } from "./settings-danger";
import { EntriesTab } from "./settings-entries";
import { JudgingTab } from "./settings-judging";
import { NotificationsTab } from "./settings-notifications";
import { ResultsTab } from "./settings-results";
import { SignupTab, TeamsTab } from "./settings-signup";

export type TabProps = { d: EventDetail };

const BODY: Record<SettingsTab, ComponentType<TabProps>> = {
  signup: SignupTab,
  teams: TeamsTab,
  entries: EntriesTab,
  judging: JudgingTab,
  results: ResultsTab,
  organisers: OrganisersTab,
  links: LinksTab,
  notifications: NotificationsTab,
  danger: DangerTab,
};

export default function Settings({ match }: ScreenProps) {
  const d = useEventDetail(match.slug).data;
  const [tab, setTab] = useTab(SETTINGS_TABS, HASH_TAB);
  if (!d) return <Loading />;
  return (
    <>
      <PageTitle>Settings</PageTitle>
      <SectionTabs
        value={tab} onValueChange={(t) => setTab(t as SettingsTab)} className="mt-4"
        label="Settings sections" phoneLabel="Settings section"
        options={SETTINGS_TABS.map((id) => ({ id, label: TAB_LABEL[id] }))}
      >
        {SETTINGS_TABS.map((t) => {
          const Body = BODY[t];
          return (
            <TabsContent key={t} value={t}>
              <Body d={d} />
            </TabsContent>
          );
        })}
      </SectionTabs>
    </>
  );
}
