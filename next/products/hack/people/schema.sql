-- Simple Hack people (HK3 SPEC b1 people): an event's sign-up settings and
-- each person's sign-up answers. Who is in the event is core's (hack_members,
-- and the event's platform team for organisers).

-- Sign-up settings and links. No row yet: no questions, approval off, new
-- people accepted, not listed; the row (with its two codes) is made the first
-- time it is read.
CREATE TABLE hack_signup (
  event_id          UUID PRIMARY KEY REFERENCES hack_events(id) ON DELETE CASCADE,
  questions         JSONB NOT NULL DEFAULT '[]',
  approval_required BOOLEAN NOT NULL DEFAULT false, -- join-link sign-ups wait for an organiser
  accept_new_people BOOLEAN NOT NULL DEFAULT true,
  listed            BOOLEAN NOT NULL DEFAULT false, -- in Find a hackathon, with public sign-up (R1)
  join_code         TEXT NOT NULL UNIQUE,
  judge_code        TEXT NOT NULL UNIQUE
);

-- A participant's or judge's sign-up: the answers they gave, when they
-- accepted the code of conduct, and who decided on them. It goes with their
-- place in the event.
CREATE TABLE hack_answers (
  event_id    UUID NOT NULL,
  person_id   UUID NOT NULL,
  answers     JSONB NOT NULL DEFAULT '[]',
  accepted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  decided_by  UUID REFERENCES people(id) ON DELETE SET NULL,
  decided_at  TIMESTAMPTZ,
  PRIMARY KEY (event_id, person_id),
  FOREIGN KEY (event_id, person_id) REFERENCES hack_members (event_id, person_id) ON DELETE CASCADE
);
