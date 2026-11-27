-- Simple Hack account (HK3 SPEC b1 account): what Hack adds to a platform
-- person. Only the email-updates switch (card 16); no row means on.
CREATE TABLE hack_preferences (
  person_id     UUID PRIMARY KEY REFERENCES people(id) ON DELETE CASCADE,
  email_updates BOOLEAN NOT NULL DEFAULT true
);
