-- A league entrant's team belongs to that week, even after a later transfer.
UPDATE tournament_entries e
SET data = jsonb_set(e.data, '{teamId}', COALESCE(to_jsonb(la.team_id::text), 'null'::jsonb))
FROM tournaments t, league_athletes la
WHERE e.tournament_id = t.id
  AND t.league_id = la.league_id
  AND e.athlete_id = la.id
  AND NOT (e.data ? 'teamId');
