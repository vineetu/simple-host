-- Simple Hack sites' tables (HK3 SPEC b1 sites): webhooks on team and event
-- sites (decision 4). A webhook belongs to its
-- site, so every teammate (or, on the event's own site, every organiser)
-- sees and manages it. The delivery job reads the site's data changes the
-- platform records for Hack (notify_rules kind 'hook') after the hook's
-- cursor, and posts each one, signed with the hook's secret (sealed with
-- Sites.Seal).

CREATE TABLE hack_site_hooks (
  id                TEXT PRIMARY KEY,
  site_id           UUID NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  url               TEXT NOT NULL,
  events            TEXT[] NOT NULL,
  storage           TEXT NOT NULL DEFAULT '', -- one saved-data namespace, or '' for all
  label             TEXT NOT NULL DEFAULT '',
  created_by        UUID REFERENCES people(id) ON DELETE CASCADE, -- the teammate who added it; it goes when they leave the team
  secret            BYTEA NOT NULL,
  cursor            BIGINT NOT NULL DEFAULT 0,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX hack_site_hooks_site ON hack_site_hooks (site_id);
