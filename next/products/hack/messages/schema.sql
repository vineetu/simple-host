-- Simple Hack messages tables (HK3 SPEC b1 messages; cards 14, 15, 16):
-- announcements, each team's thread with the organisers, the email queue and
-- log, the reminders sent, and each event's reminders switch.

-- An event's announcements; at most one is pinned.
CREATE TABLE hack_announcements (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id   UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  title      TEXT NOT NULL,
  body       TEXT NOT NULL,
  pinned     BOOLEAN NOT NULL DEFAULT false,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX hack_announcements_event ON hack_announcements (event_id, created_at DESC);
CREATE UNIQUE INDEX hack_announcements_pinned ON hack_announcements (event_id) WHERE pinned;

-- One thread per team, shared by the team and the organisers: what the
-- organisers sent the team, and what the team wrote to them (from_team).
CREATE TABLE hack_team_messages (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id   UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  team_id    UUID NOT NULL REFERENCES hack_teams(id) ON DELETE CASCADE,
  sender_id  UUID REFERENCES people(id) ON DELETE SET NULL,
  body       TEXT NOT NULL,
  from_team  BOOLEAN NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX hack_team_messages_team ON hack_team_messages (team_id, created_at DESC);

-- Every email Simple Hack sends a person: queued with its text, then sent.
-- It is also the per-person cap (a few an hour; the rest wait). ref is the
-- announcement an announcement email belongs to.
CREATE TABLE hack_deliveries (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id     UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  person_id    UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  kind         TEXT NOT NULL,
  ref          UUID,
  subject      TEXT NOT NULL,
  text         TEXT NOT NULL,
  queued_at    TIMESTAMPTZ NOT NULL,
  attempted_at TIMESTAMPTZ,
  sent_at      TIMESTAMPTZ
);
CREATE INDEX hack_deliveries_due ON hack_deliveries (queued_at) WHERE sent_at IS NULL;
CREATE INDEX hack_deliveries_person ON hack_deliveries (person_id, sent_at);
CREATE INDEX hack_deliveries_ref ON hack_deliveries (ref) WHERE ref IS NOT NULL;

-- The reminders sent: kind (entry-24h, entry-1h, judge-24h) to target (a
-- team, or a judge) for the deadline it was sent for. A moved deadline
-- sends it again.
CREATE TABLE hack_reminders_sent (
  event_id UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  kind     TEXT NOT NULL,
  target   UUID NOT NULL,
  deadline TIMESTAMPTZ NOT NULL,
  sent_at  TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (event_id, kind, target)
);

-- Per event: reminders on or off (no row: on). Its own table because the
-- setting is messages', and no other messages table is keyed by event alone.
CREATE TABLE hack_messaging (
  event_id  UUID PRIMARY KEY REFERENCES hack_events(id) ON DELETE CASCADE,
  reminders BOOLEAN NOT NULL
);
