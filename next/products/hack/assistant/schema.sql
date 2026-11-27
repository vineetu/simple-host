-- hack_assistant_use (HK3 SPEC b1 assistant), owned by products/hack/assistant: one
-- row per organiser per UTC day, with the questions they asked and what those
-- answers cost (micro US dollars). A month's spend is the sum of its days'
-- rows, so the daily cap and the monthly budget read one table. No foreign key
-- to people: a removed account's spend still counts against the month.
CREATE TABLE hack_assistant_use (
  person_id  UUID NOT NULL,
  day        DATE NOT NULL,
  questions  INTEGER NOT NULL DEFAULT 0,
  cost_micro BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (person_id, day)
);
CREATE INDEX hack_assistant_use_day ON hack_assistant_use (day);
