-- products/hack/content (card 2): the event page's words, look and website
-- mode, and the event's tracks.

-- One row per event once anything is set; no row reads as the defaults.
CREATE TABLE hack_event_content (
  event_id        UUID PRIMARY KEY REFERENCES hack_events(id) ON DELETE CASCADE,
  tagline         TEXT NOT NULL DEFAULT '',
  about           TEXT NOT NULL DEFAULT '',
  rules           TEXT NOT NULL DEFAULT '',
  prizes          TEXT NOT NULL DEFAULT '',
  overall_prizes  JSONB NOT NULL DEFAULT '[]',
  coc_text        TEXT NOT NULL DEFAULT '',
  sponsors        JSONB NOT NULL DEFAULT '[]',
  faq             JSONB NOT NULL DEFAULT '[]',
  schedule        JSONB NOT NULL DEFAULT '[]',
  accent_color    TEXT NOT NULL DEFAULT '',
  theme           TEXT NOT NULL DEFAULT '',
  website_mode    TEXT NOT NULL DEFAULT 'builtin' CHECK (website_mode IN ('builtin', 'custom')),
  icon_bytes      BYTEA,
  icon_media_type TEXT NOT NULL DEFAULT '',
  icon_changed_at TIMESTAMPTZ,
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- The event's tracks, in the order the organiser gave them. A team names its
-- track by slug (hack_teams.track).
CREATE TABLE hack_tracks (
  id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id  UUID NOT NULL REFERENCES hack_events(id) ON DELETE CASCADE,
  slug      TEXT NOT NULL,
  name      TEXT NOT NULL,
  challenge TEXT NOT NULL DEFAULT '',
  prize     TEXT NOT NULL DEFAULT '',
  position  INTEGER NOT NULL DEFAULT 0,
  UNIQUE (event_id, slug)
);
