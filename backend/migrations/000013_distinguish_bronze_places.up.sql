-- Existing published weeks must seed the next week using the same third/fourth
-- distinction as newly published results. Both places keep their bronze points.
UPDATE league_point_events e
SET event_key = e.event_key || CASE
  WHEN semi.data->>'winnerId' = final.data->>'winnerId' THEN ':third'
  ELSE ':fourth'
END
FROM tournament_matches semi
JOIN tournament_matches final
  ON final.tournament_id = semi.tournament_id
 AND final.id::text = semi.data->>'nextMatchId'
WHERE e.tournament_id = semi.tournament_id
  AND e.event_type = 'bronze'
  AND e.event_key = 'medal:' || e.weight_category || ':bronze:' || semi.id::text
  AND final.data->>'nextMatchId' IS NULL
  AND semi.data->>'winnerId' IS NOT NULL
  AND final.data->>'winnerId' IS NOT NULL;
