-- Simple Hack judging (HK3 SPEC b1 judging, cards 9 and 10): how the event
-- is judged, the rubric, the scores, who judges which team, the track panels
-- and the conflicts. A departed judge needs no table: a score whose judge is
-- no longer one of the event's judges is a former judge's, and still counts
-- (R5).

-- How the event is judged. A row is made, with the default rubric, the
-- first time anyone reads or sets the event's judging. organiser_judges are
-- the organisers who ticked "I judge".
CREATE TABLE hack_judging (
  event_id         UUID PRIMARY KEY REFERENCES hack_events(id) ON DELETE CASCADE,
  mode             TEXT NOT NULL DEFAULT 'every' CHECK (mode IN ('every', 'assigned')),
  judges_per_team  INTEGER NOT NULL DEFAULT 2 CHECK (judges_per_team BETWEEN 1 AND 20),
  score_mode       TEXT NOT NULL DEFAULT 'raw' CHECK (score_mode IN ('raw', 'normalised')),
  tie_criterion_id UUID,
  organiser_judges UUID[] NOT NULL DEFAULT '{}',
  closes_at        TIMESTAMPTZ
);

-- The rubric, in position order.
CREATE TABLE hack_criteria (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id    UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  position    INTEGER NOT NULL,
  name        TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  weight      INTEGER NOT NULL,
  max_points  INTEGER NOT NULL
);
CREATE INDEX hack_criteria_event ON hack_criteria (event_id, position);
ALTER TABLE hack_judging ADD FOREIGN KEY (tie_criterion_id) REFERENCES hack_criteria(id) ON DELETE SET NULL;

-- One judge's score for one team: whole points by criterion id, and one
-- comment for the team.
CREATE TABLE hack_scores (
  event_id   UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  judge_id   UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  team_id    UUID NOT NULL REFERENCES hack_teams(id) ON DELETE CASCADE,
  points     JSONB NOT NULL DEFAULT '{}',
  comment    TEXT NOT NULL DEFAULT '',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (judge_id, team_id)
);
CREATE INDEX hack_scores_event ON hack_scores (event_id);

-- Who judges which team, in the Assigned mode.
CREATE TABLE hack_assignments (
  event_id UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  judge_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  team_id  UUID NOT NULL REFERENCES hack_teams(id) ON DELETE CASCADE,
  PRIMARY KEY (event_id, judge_id, team_id)
);

-- A track's panel: the judges Assign uses for that track's teams. The track
-- is named as teams name it (its slug).
CREATE TABLE hack_panels (
  event_id UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  track    TEXT NOT NULL,
  judge_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  PRIMARY KEY (event_id, track, judge_id)
);

-- A judge who may not judge a team: declared by the judge or an organiser.
CREATE TABLE hack_conflicts (
  event_id    UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  judge_id    UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  team_id     UUID NOT NULL REFERENCES hack_teams(id) ON DELETE CASCADE,
  declared_by TEXT NOT NULL CHECK (declared_by IN ('judge', 'organiser')),
  created_at  TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
  PRIMARY KEY (event_id, judge_id, team_id)
);
