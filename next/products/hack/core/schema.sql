-- Simple Hack core tables (HK3 SPEC b1 core): the event, who is in it, its
-- teams, people's news and the event names ever used. An event and a team are
-- each a platform team (people.is_team): their id is that team's id. The
-- event team's members are the organisers; a Hack team's members are its
-- participants (team_members, the one record of membership).

CREATE TABLE hack_events (
  id                UUID PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
  slug              TEXT NOT NULL UNIQUE,
  name              TEXT NOT NULL,
  stage             TEXT NOT NULL DEFAULT 'draft'
                      CHECK (stage IN ('draft', 'open', 'building', 'judging', 'results', 'archived')),
  time_zone         TEXT NOT NULL DEFAULT 'UTC',
  starts_at         TIMESTAMPTZ,
  ends_at           TIMESTAMPTZ,
  deadline          TIMESTAMPTZ,
  stage_changed_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  taken_down_at     TIMESTAMPTZ,
  taken_down_reason TEXT NOT NULL DEFAULT '',
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Participants and judges. An organiser has no row here: they are a member
-- of the event's platform team.
CREATE TABLE hack_members (
  event_id  UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  person_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  role      TEXT NOT NULL CHECK (role IN ('participant', 'judge')),
  status    TEXT NOT NULL DEFAULT 'in' CHECK (status IN ('waiting', 'in', 'turned_down')),
  joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (event_id, person_id)
);
CREATE INDEX hack_members_person ON hack_members (person_id);

-- A Hack team. Its site is the platform site its team owns, named by slug,
-- at <slug>--<event>.<domain>; it freezes at the team's deadline.
CREATE TABLE hack_teams (
  id                     UUID PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
  event_id               UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  slug                   TEXT NOT NULL,
  name                   TEXT NOT NULL,
  note                   TEXT NOT NULL DEFAULT '',
  track                  TEXT NOT NULL DEFAULT '',
  locked                 BOOLEAN NOT NULL DEFAULT false,
  deadline               TIMESTAMPTZ,
  link_code              TEXT NOT NULL UNIQUE,
  site_taken_down_at     TIMESTAMPTZ,
  site_taken_down_reason TEXT NOT NULL DEFAULT '',
  created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (event_id, slug)
);

-- Things that happened to a person in an event (approved, given more time, a
-- message): their news, until they open it.
CREATE TABLE hack_news (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  person_id  UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE,
  event_id   UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  kind       TEXT NOT NULL,
  text       TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  seen_at    TIMESTAMPTZ
);
CREATE INDEX hack_news_unseen ON hack_news (person_id, event_id) WHERE seen_at IS NULL;

-- Event slugs ever used. A deleted event's row and everything under it go,
-- but its slug stays retired so an old link never reaches a new event.
CREATE TABLE hack_used_names (
  slug    TEXT PRIMARY KEY,
  used_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
