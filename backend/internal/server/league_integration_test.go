package server

import (
	"net/http"
	"testing"

	"backend/internal/modules/leagues"
	"backend/internal/modules/tournaments"
	"backend/internal/testutil"
)

func TestPostgresLeagueRosterCreatesTournamentSnapshot(t *testing.T) {
	pool := testutil.Database(t)
	router := NewRouter(pool)
	token, org := setupAccount(t, router, pool, "league@example.test")
	base := "/api/v1/organizations/" + org
	club := decode[map[string]any](t, requestJSON(t, router, http.MethodPost, base+"/clubs", token, map[string]any{"name": "Club One"}, 200))
	league := decode[leagues.League](t, requestJSON(t, router, http.MethodPost, base+"/leagues", token, map[string]any{"name": "Season 1", "gender": "male", "ageCategory": "بزرگسالان", "seasonName": "2026", "stageCount": 1, "weeksPerStage": 1, "groupNames": []string{"A"}}, 200))
	if len(league.Stages) != 1 || len(league.Stages[0].Weeks) != 1 || len(league.Groups) != 1 {
		t.Fatalf("league structure missing: %#v", league)
	}
	league = decode[leagues.League](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/teams", token, map[string]any{"clubId": club["id"], "groupId": league.Groups[0].ID}, 200))
	athlete := decode[leagues.Athlete](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/athletes", token, map[string]any{"name": "League Athlete", "gender": "male", "clubId": club["id"], "teamId": league.Teams[0].ID, "groupId": league.Groups[0].ID, "weightCategory": "-54"}, 200))
	reloaded := decode[leagues.League](t, requestJSON(t, router, http.MethodGet, base+"/leagues/"+league.ID, token, nil, 200))
	if len(reloaded.Athletes) != 1 || reloaded.Athletes[0].Name != "League Athlete" || reloaded.Athletes[0].TeamID == nil || reloaded.Athletes[0].GroupID == nil {
		t.Fatalf("league athlete did not survive a database reload: %#v", reloaded.Athletes)
	}
	requestJSON(t, router, http.MethodPut, base+"/leagues/"+league.ID+"/groups/"+league.Groups[0].ID, token, map[string]any{"name": "Group One"}, 200)
	event := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/tournaments", token, map[string]any{"name": "Week A", "date": "2026-10-01", "courts": 2, "stageId": league.Stages[0].ID, "weekId": league.Stages[0].Weeks[0].ID, "groupId": league.Groups[0].ID}, 200))
	if len(event.Athletes) != 1 || event.Athletes[0].ProfileID == nil || *event.Athletes[0].ProfileID != athlete.ProfileID {
		t.Fatalf("league roster was not imported: %#v", event.Athletes)
	}
	path := base + "/tournaments/" + event.ID + "/athletes/" + event.Athletes[0].ID + "/weigh-in"
	requestJSON(t, router, http.MethodPost, path, token, map[string]any{"weightKg": 54.2}, 200)
	requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/tournaments/"+event.ID+"/sync-roster", token, nil, 409)
	late := decode[leagues.Athlete](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/athletes", token, map[string]any{"name": "Late teammate", "gender": "male", "clubId": club["id"], "teamId": league.Teams[0].ID, "groupId": league.Groups[0].ID, "weightCategory": "-58"}, 200))
	event = decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodGet, base+"/tournaments/"+event.ID, token, nil, 200))
	found := false
	for _, entry := range event.Athletes {
		if entry.ID == late.ID && entry.WeightCategory == "-58" && entry.Club == "Club One" {
			found = true
		}
	}
	if !found {
		t.Fatalf("late league teammate was not attached to the existing week: %#v", event.Athletes)
	}
}

func TestPostgresLateLeagueAthleteJoinsDrawnWeek(t *testing.T) {
	pool := testutil.Database(t)
	router := NewRouter(pool)
	token, org := setupAccount(t, router, pool, "late-drawn-league@example.test")
	base := "/api/v1/organizations/" + org
	club := decode[map[string]any](t, requestJSON(t, router, http.MethodPost, base+"/clubs", token, map[string]any{"name": "Drawn Club"}, 200))
	league := decode[leagues.League](t, requestJSON(t, router, http.MethodPost, base+"/leagues", token, map[string]any{"name": "Drawn week", "gender": "male", "ageCategory": "بزرگسالان", "seasonName": "2026", "stageCount": 1, "weeksPerStage": 1, "groupNames": []string{"A"}}, 200))
	league = decode[leagues.League](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/teams", token, map[string]any{"clubId": club["id"], "groupId": league.Groups[0].ID}, 200))
	for _, name := range []string{"First", "Second"} {
		requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/athletes", token, map[string]any{"name": name, "gender": "male", "clubId": club["id"], "teamId": league.Teams[0].ID, "groupId": league.Groups[0].ID, "weightCategory": "-58"}, 200)
	}
	event := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/tournaments", token, map[string]any{"name": "Week 1", "date": "2026-10-01", "courts": 2, "stageId": league.Stages[0].ID, "weekId": league.Stages[0].Weeks[0].ID, "groupId": league.Groups[0].ID}, 200))
	path := base + "/tournaments/" + event.ID
	for _, athlete := range event.Athletes {
		requestJSON(t, router, http.MethodPost, path+"/athletes/"+athlete.ID+"/weigh-in", token, map[string]any{"weightKg": 57.2}, 200)
	}
	event = decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, path+"/draw", token, map[string]any{"type": "ranked", "weightCategory": "-58"}, 200))
	if len(event.Matches) != 1 {
		t.Fatalf("expected drawn final: %#v", event.Matches)
	}
	requestJSON(t, router, http.MethodPost, path+"/matches/"+event.Matches[0].ID+"/start", token, nil, 200)
	late := decode[leagues.Athlete](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/athletes", token, map[string]any{"name": "Late", "gender": "male", "clubId": club["id"], "teamId": league.Teams[0].ID, "groupId": league.Groups[0].ID, "weightCategory": "-58"}, 200))
	reloaded := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodGet, path, token, nil, 200))
	if len(reloaded.Athletes) != 3 || len(reloaded.Matches) != 1 || reloaded.Matches[0].ID != event.Matches[0].ID {
		t.Fatalf("late entry changed draw: athletes=%#v matches=%#v", reloaded.Athletes, reloaded.Matches)
	}
	found := false
	for _, athlete := range reloaded.Athletes {
		if athlete.ID == late.ID && !athlete.WeighedIn {
			found = true
		}
	}
	if !found {
		t.Fatal("late league athlete missing from drawn tournament")
	}
	// Finish week one, then register for week two without rewriting history.
	m := event.Matches[0]
	requestJSON(t, router, http.MethodPost, path+"/matches/"+m.ID+"/result", token, map[string]any{"winType": "WDR", "blueId": *m.Athlete1ID, "redId": *m.Athlete2ID, "winnerId": *m.Athlete1ID, "rounds": []any{}}, 200)
	finished := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodGet, path, token, nil, 200))
	// Week creation is normally done before the season starts.
	var weekID string
	if err := pool.QueryRow(t.Context(), `INSERT INTO league_weeks(league_id,stage_id,name,position) VALUES($1,$2,'Week 2',2) RETURNING id::text`, league.ID, league.Stages[0].ID).Scan(&weekID); err != nil {
		t.Fatal(err)
	}
	next := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/tournaments", token, map[string]any{"name": "Week 2", "date": "2026-10-08", "courts": 2, "stageId": league.Stages[0].ID, "weekId": weekID, "groupId": league.Groups[0].ID}, 200))
	newcomer := decode[leagues.Athlete](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/athletes", token, map[string]any{"name": "Week two newcomer", "gender": "male", "teamId": league.Teams[0].ID, "groupId": league.Groups[0].ID, "weightCategory": "-58", "ranking": 1}, 200))
	after := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodGet, path, token, nil, 200))
	if after.Revision != finished.Revision || len(after.Athletes) != len(finished.Athletes) {
		t.Fatal("finished week was modified by new registration")
	}
	syncResult := decode[map[string]int](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/tournaments/"+event.ID+"/sync-missing-athletes", token, nil, 200))
	if syncResult["added"] != 0 {
		t.Fatal("manual sync imported a new athlete into a finished weight")
	}
	afterSync := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodGet, path, token, nil, 200))
	if afterSync.Revision != finished.Revision || len(afterSync.Athletes) != len(finished.Athletes) {
		t.Fatal("manual sync changed a finished week's roster")
	}
	next = decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodGet, base+"/tournaments/"+next.ID, token, nil, 200))
	found = false
	for _, a := range next.Athletes {
		if a.ID == newcomer.ID {
			found = true
			if a.Ranking != nil {
				t.Fatal("newcomer displaced previous week's seed")
			}
		}
	}
	if !found {
		t.Fatal("new league member missing from week two")
	}
}

func TestPostgresManualSyncAddsDayTwoAfterDayOneResult(t *testing.T) {
	pool := testutil.Database(t)
	router := NewRouter(pool)
	token, org := setupAccount(t, router, pool, "day-two-league-sync@example.test")
	base := "/api/v1/organizations/" + org
	club := decode[map[string]any](t, requestJSON(t, router, http.MethodPost, base+"/clubs", token, map[string]any{"name": "Two-day Club"}, 200))
	league := decode[leagues.League](t, requestJSON(t, router, http.MethodPost, base+"/leagues", token, map[string]any{"name": "Two-day week", "gender": "male", "ageCategory": "بزرگسالان", "seasonName": "2026", "stageCount": 1, "weeksPerStage": 1, "groupNames": []string{"A"}}, 200))
	league = decode[leagues.League](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/teams", token, map[string]any{"clubId": club["id"], "groupId": league.Groups[0].ID}, 200))
	for _, name := range []string{"First", "Second"} {
		requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/athletes", token, map[string]any{"name": name, "gender": "male", "teamId": league.Teams[0].ID, "groupId": league.Groups[0].ID, "weightCategory": "-54"}, 200)
	}
	event := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/tournaments", token, map[string]any{"name": "Week 1", "date": "2026-10-01", "courts": 2, "stageId": league.Stages[0].ID, "weekId": league.Stages[0].Weeks[0].ID, "groupId": league.Groups[0].ID}, 200))
	path := base + "/tournaments/" + event.ID
	settings := *event.Settings
	settings.Schedule.Days = append(settings.Schedule.Days, tournaments.EventDay{Day: 2, Date: "2026-10-02", Label: "Day 2"})
	for _, category := range tournaments.WeightOptions(event.AgeCategory, event.Gender) {
		settings.Schedule.CategoryDays[category] = 1
	}
	settings.Schedule.CategoryDays["-58"] = 2
	requestJSON(t, router, http.MethodPut, path+"/settings", token, settings, 200)
	for _, athlete := range event.Athletes {
		requestJSON(t, router, http.MethodPost, path+"/athletes/"+athlete.ID+"/weigh-in", token, map[string]any{"weightKg": 53.2}, 200)
	}
	event = decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, path+"/draw", token, map[string]any{"type": "ranked", "weightCategory": "-54"}, 200))
	if len(event.Matches) != 1 || event.Matches[0].Day != 1 {
		t.Fatalf("expected one day-one final: %#v", event.Matches)
	}
	m := event.Matches[0]
	requestJSON(t, router, http.MethodPost, path+"/matches/"+m.ID+"/start", token, nil, 200)
	requestJSON(t, router, http.MethodPost, path+"/matches/"+m.ID+"/result", token, map[string]any{"winType": "WDR", "blueId": *m.Athlete1ID, "redId": *m.Athlete2ID, "winnerId": *m.Athlete1ID, "rounds": []any{}}, 200)
	late := decode[leagues.Athlete](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/athletes", token, map[string]any{"name": "Day-two athlete", "gender": "male", "teamId": league.Teams[0].ID, "groupId": league.Groups[0].ID, "weightCategory": "-58"}, 200))
	// Simulate an existing league member missing from the week snapshot.
	if _, err := pool.Exec(t.Context(), `DELETE FROM tournament_entries WHERE tournament_id=$1 AND athlete_id=$2`, event.ID, late.ID); err != nil {
		t.Fatal(err)
	}
	result := decode[map[string]int](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/tournaments/"+event.ID+"/sync-missing-athletes", token, nil, 200))
	if result["added"] != 1 {
		t.Fatalf("day-two athlete was not restored: %#v", result)
	}
	after := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodGet, path, token, nil, 200))
	if len(after.Matches) != 1 || after.Matches[0].ID != m.ID || after.Matches[0].Status == nil || *after.Matches[0].Status != tournaments.MatchStatusCompleted {
		t.Fatal("day-one result changed while importing a day-two athlete")
	}
	found := false
	for _, athlete := range after.Athletes {
		if athlete.ID == late.ID && athlete.WeightCategory == "-58" {
			found = true
		}
	}
	if !found {
		t.Fatal("day-two athlete is absent after manual sync")
	}
}

func TestPostgresLeagueStandingsRefreshAfterEachTournamentResult(t *testing.T) {
	pool := testutil.Database(t)
	var today string
	if err := pool.QueryRow(t.Context(), `SELECT ((now() AT TIME ZONE 'Asia/Tehran')::date)::text`).Scan(&today); err != nil {
		t.Fatal(err)
	}
	router := NewRouter(pool)
	token, org := setupAccount(t, router, pool, "live-league@example.test")
	base := "/api/v1/organizations/" + org
	league := decode[leagues.League](t, requestJSON(t, router, http.MethodPost, base+"/leagues", token, map[string]any{"name": "Live season", "gender": "male", "ageCategory": "بزرگسالان", "seasonName": "2026", "stageCount": 1, "weeksPerStage": 1, "groupNames": []string{"A"}}, 200))

	for i, name := range []string{"Blue", "Red"} {
		club := decode[map[string]any](t, requestJSON(t, router, http.MethodPost, base+"/clubs", token, map[string]any{"name": name + " Club"}, 200))
		profile := decode[map[string]any](t, requestJSON(t, router, http.MethodPost, base+"/athletes", token, map[string]any{"name": name, "gender": "male", "clubId": club["id"]}, 200))
		league = decode[leagues.League](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/teams", token, map[string]any{"clubId": club["id"], "groupId": league.Groups[0].ID}, 200))
		requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/athletes", token, map[string]any{"profileId": profile["id"], "teamId": league.Teams[i].ID, "groupId": league.Groups[0].ID, "weightCategory": "-54", "ranking": i + 1}, 200)
	}

	event := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, base+"/leagues/"+league.ID+"/tournaments", token, map[string]any{"name": "Week 1", "date": today, "courts": 2, "stageId": league.Stages[0].ID, "weekId": league.Stages[0].Weeks[0].ID, "groupId": league.Groups[0].ID}, 200))
	path := base + "/tournaments/" + event.ID
	// Tournament operators may add a guest that is not managed in the league
	// roster. Its profile_id is NULL and must not break the automatic refresh.
	requestJSON(t, router, http.MethodPost, path+"/athletes", token, map[string]any{"name": "Guest", "club": "Guest Club", "weightCategory": "-58"}, 200)
	event = decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodGet, path, token, nil, 200))
	for _, athlete := range event.Athletes {
		weight := 54.2
		if athlete.WeightCategory == "-58" {
			weight = 57.2
		}
		requestJSON(t, router, http.MethodPost, path+"/athletes/"+athlete.ID+"/weigh-in", token, map[string]any{"weightKg": weight}, 200)
	}
	event = decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, path+"/draw", token, map[string]any{"type": "ranked", "weightCategory": "-54"}, 200))
	if len(event.Matches) != 1 {
		t.Fatalf("expected one final, got %d", len(event.Matches))
	}
	ovr := decode[map[string]any](t, requestJSON(t, router, http.MethodGet, "/api/v1/public/ovr?tournamentId="+event.ID, "", nil, 200))
	if ovr["tournament"] == nil || len(ovr["courts"].([]any)) != event.Courts {
		t.Fatalf("public OVR did not expose the tournament courts: %#v", ovr)
	}
	match := event.Matches[0]
	requestJSON(t, router, http.MethodPost, path+"/matches/"+match.ID+"/start", token, nil, 200)
	requestJSON(t, router, http.MethodPost, path+"/matches/"+match.ID+"/result", token, map[string]any{"winType": "WDR", "blueId": *match.Athlete1ID, "redId": *match.Athlete2ID, "winnerId": *match.Athlete1ID, "rounds": []any{}}, 200)

	standings := decode[leagues.Standings](t, requestJSON(t, router, http.MethodGet, base+"/leagues/"+league.ID+"/standings", token, nil, 200))
	if len(standings.Players) != 3 || standings.Players[0].TotalPoints != 13 || standings.Players[0].Gold != 1 || standings.Players[1].TotalPoints != 7 || standings.Players[1].Silver != 1 || standings.Players[2].Name != "Guest" || standings.Players[2].ID == "" {
		t.Fatalf("standings were not refreshed from the result: %#v", standings.Players)
	}
	if standings.Players[0].Wins != 1 || standings.Players[1].Losses != 1 || standings.Players[0].GroupID == "" || len(standings.Teams) != 2 || standings.Teams[0].Wins != 1 || standings.Teams[1].Losses != 1 {
		t.Fatalf("grouped individual/team win-loss totals are incomplete: players=%#v teams=%#v", standings.Players, standings.Teams)
	}
}
