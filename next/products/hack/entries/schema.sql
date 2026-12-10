-- Simple Hack entries' tables (HK3 SPEC b1 entries, card 7): each team's
-- summary card with its screenshot, and each event's entry rules. An entry is
-- what is here at the team's deadline, whether or not a teammate pressed Submit.

CREATE TABLE hack_entries (
  team_id         UUID PRIMARY KEY REFERENCES hack_teams(id) ON DELETE CASCADE,
  event_id        UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  title           TEXT NOT NULL DEFAULT '',
  tagline         TEXT NOT NULL DEFAULT '',
  problem         TEXT NOT NULL DEFAULT '',
  audience        TEXT NOT NULL DEFAULT '',
  tools           TEXT[] NOT NULL DEFAULT '{}',
  maturity        TEXT NOT NULL DEFAULT '' CHECK (maturity IN ('', 'working', 'partial', 'concept')),
  description     TEXT NOT NULL DEFAULT '',
  video_url       TEXT NOT NULL DEFAULT '',
  code_url        TEXT NOT NULL DEFAULT '',
  screenshot      BYTEA,
  screenshot_type TEXT NOT NULL DEFAULT '',
  excluded_at     TIMESTAMPTZ, -- an organiser took it out of judging
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX hack_entries_event ON hack_entries (event_id);

-- An event's entry rules: each item required, optional, off, or one of a
-- group (video, website, code, screenshot). No row: the rules every event
-- starts with (hackentries.Default).
CREATE TABLE hack_entry_rules (
  event_id UUID PRIMARY KEY REFERENCES hack_events(id) ON DELETE CASCADE,
  rules    JSONB NOT NULL
);
