-- Departed participants on a judged roster have no active team membership.
CREATE TABLE hack_former_teammates (
  team_id UUID NOT NULL REFERENCES hack_teams(id) ON DELETE CASCADE,
  person_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  joined_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (team_id, person_id)
);
