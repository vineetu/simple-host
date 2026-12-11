-- Overview now reads the team's open requests and the person's current team.
UPDATE hack_news SET seen_at = now()
WHERE seen_at IS NULL AND kind IN ('team_request', 'team_joined');
