-- Simple Hack sites' tables (HK3 SPEC b1 sites): webhooks on team and event
-- sites (decision 4) and what was sent to them. A webhook belongs to its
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
  prev_secret       BYTEA,                    -- still signs beside the new one until prev_secret_until
  prev_secret_until TIMESTAMPTZ,
  paused            BOOLEAN NOT NULL DEFAULT false,
  cursor            BIGINT NOT NULL DEFAULT 0,
  failures          INTEGER NOT NULL DEFAULT 0, -- tries of the change at the cursor
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_attempt_at   TIMESTAMPTZ,
  last_success_at   TIMESTAMPTZ,
  last_result       TEXT NOT NULL DEFAULT ''
);
CREATE INDEX hack_site_hooks_site ON hack_site_hooks (site_id);

-- What was sent to a hook, kept for a week.
CREATE TABLE hack_hook_deliveries (
  id          BIGSERIAL PRIMARY KEY,
  hook_id     TEXT NOT NULL REFERENCES hack_site_hooks(id) ON DELETE CASCADE,
  event_id    TEXT NOT NULL,
  name        TEXT NOT NULL,
  state       TEXT NOT NULL CHECK (state IN ('delivered', 'pending', 'failed', 'skipped')),
  status      INTEGER NOT NULL DEFAULT 0,
  result      TEXT NOT NULL DEFAULT '',
  attempts    INTEGER NOT NULL DEFAULT 1,
  duration_ms INTEGER NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX hack_hook_deliveries_hook ON hack_hook_deliveries (hook_id, id DESC);
