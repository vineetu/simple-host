ALTER TABLE hack_news ADD COLUMN IF NOT EXISTS team_id UUID REFERENCES hack_teams(id) ON DELETE SET NULL;

-- Older banners stored only the name. Link those that identify one existing team.
UPDATE hack_news n SET team_id = origin.team_id
FROM (
  SELECT n.id, (array_agg(t.id))[1] AS team_id
  FROM hack_news n JOIN hack_teams t ON t.event_id = n.event_id AND t.created_at <= n.created_at
  WHERE n.team_id IS NULL AND n.seen_at IS NULL AND n.kind = 'team_message'
    AND n.text = t.name || ' wrote to the organisers.'
  GROUP BY n.id HAVING count(*) = 1
) origin
WHERE origin.id = n.id;
