-- Simple Hack results' tables (HK3 SPEC b1 results; cards 12, 13, 17):
-- each event's people's choice switch, what the public sees of its results,
-- and the published snapshot; and the people's choice votes.

-- One row per event, made the first time anything here is set. No row: off,
-- winners only, no totals, entries not public, nothing published. snapshot
-- is the standings as published (with the people's choice count when it was
-- on); comments are the judges' comments by team id at publishing, shown
-- to that team only, without names.
CREATE TABLE hack_results (
  event_id       UUID PRIMARY KEY REFERENCES hack_events(id) ON DELETE CASCADE,
  voting         BOOLEAN NOT NULL DEFAULT false,
  full_ranking   BOOLEAN NOT NULL DEFAULT false,
  show_totals    BOOLEAN NOT NULL DEFAULT false,
  entries_public BOOLEAN NOT NULL DEFAULT false,
  snapshot       JSONB,
  comments       JSONB,
  published_at   TIMESTAMPTZ
);

-- One vote per person per event, never for their own team; changing it
-- replaces it.
CREATE TABLE hack_votes (
  event_id  UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  person_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  team_id   UUID NOT NULL REFERENCES hack_teams(id) ON DELETE CASCADE,
  voted_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (event_id, person_id)
);
CREATE INDEX hack_votes_team ON hack_votes (team_id);
