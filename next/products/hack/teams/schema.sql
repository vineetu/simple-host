-- Simple Hack teams (HK3 SPEC b1 teams): the event's team settings, and the
-- finding-a-team list. The teams themselves are core's (hack_teams and their
-- platform teams).

-- Per event: the organiser's maximum team size and the team-finding switch.
-- No row: 20 and on.
CREATE TABLE hack_team_rules (
  event_id      UUID PRIMARY KEY REFERENCES hack_events(id) ON DELETE CASCADE,
  team_size_max INTEGER NOT NULL DEFAULT 20 CHECK (team_size_max >= 1),
  team_finding  BOOLEAN NOT NULL DEFAULT true
);

-- Finding a team. A row with no team is a person's "looking for a team"
-- mark with its one-line intro; a request is a person asking a team, an
-- invite a team asking a person who is looking. A row goes when it is
-- answered, when the person joins any team, and when they leave the event.
CREATE TABLE hack_team_requests (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id   UUID NOT NULL,
  person_id  UUID NOT NULL,
  team_id    UUID REFERENCES hack_teams(id) ON DELETE CASCADE,
  kind       TEXT NOT NULL CHECK (kind IN ('looking', 'request', 'invite')),
  intro      TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
  CHECK ((kind = 'looking') = (team_id IS NULL)),
  FOREIGN KEY (event_id, person_id) REFERENCES hack_members (event_id, person_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX hack_team_requests_looking ON hack_team_requests (event_id, person_id) WHERE team_id IS NULL;
CREATE UNIQUE INDEX hack_team_requests_team ON hack_team_requests (team_id, person_id) WHERE team_id IS NOT NULL;
