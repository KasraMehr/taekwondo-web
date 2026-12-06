package server

import (
	"backend/internal/modules/tournaments"
	"backend/internal/testutil"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPostgresTwoCourtsSaveResultsConcurrently(t *testing.T) {
	pool := testutil.Database(t)
	router := NewRouter(pool)
	token, org := setupAccount(t, router, pool, "two-court-results@example.test")
	base := "/api/v1/organizations/" + org + "/tournaments"
	event := decode[tournaments.Tournament](t, requestJSON(t, router, "POST", base, token, map[string]any{"name": "Two operators", "date": "2026-12-06", "courts": 2, "gender": "male", "ageCategory": "بزرگسالان", "format": "grandPrix"}, 200))
	path := base + "/" + event.ID
	for _, name := range []string{"A", "B", "C", "D"} {
		entry := decode[tournaments.TournamentAthlete](t, requestJSON(t, router, "POST", path+"/athletes", token, map[string]any{"name": name, "weightCategory": "-54"}, 200))
		requestJSON(t, router, "POST", path+"/athletes/"+entry.ID+"/weigh-in", token, map[string]any{"weightKg": 53}, 200)
	}
	event = decode[tournaments.Tournament](t, requestJSON(t, router, "POST", path+"/draw", token, map[string]any{"type": "random"}, 200))
	games := []tournaments.Match{}
	for _, m := range event.Matches {
		if m.Round == 1 {
			games = append(games, m)
		}
	}
	if len(games) != 2 {
		t.Fatal("expected two semifinals")
	}
	for i, m := range games {
		if _, err := pool.Exec(t.Context(), `UPDATE tournament_matches SET data=jsonb_set(data,'{court}',to_jsonb($3::int)) WHERE tournament_id=$1 AND id=$2`, event.ID, m.ID, i+1); err != nil {
			t.Fatal(err)
		}
		requestJSON(t, router, "POST", path+"/matches/"+m.ID+"/start", token, nil, 200)
	}
	start := make(chan struct{})
	results := make(chan int, 2)
	for _, m := range games {
		body, err := json.Marshal(map[string]any{"winType": "WDR", "blueId": *m.Athlete1ID, "redId": *m.Athlete2ID, "winnerId": *m.Athlete1ID, "rounds": []any{}})
		if err != nil {
			t.Fatal(err)
		}
		go func(id string, payload []byte) {
			<-start
			req := httptest.NewRequest("POST", path+"/matches/"+id+"/result", bytes.NewReader(payload))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			results <- rec.Code
		}(m.ID, body)
	}
	close(start)
	for range games {
		if status := <-results; status != 200 {
			t.Fatalf("concurrent result failed: %d", status)
		}
	}
	event = decode[tournaments.Tournament](t, requestJSON(t, router, "GET", path, token, nil, 200))
	completed := 0
	for _, m := range event.Matches {
		if m.Round == 1 && m.Result != nil && m.WinnerID != nil {
			completed++
		}
		if m.Round == 2 && (m.Athlete1ID == nil || m.Athlete2ID == nil) {
			t.Fatal("lost a finalist during concurrent saves")
		}
	}
	if completed != 2 {
		t.Fatal("a result was lost")
	}
}

func TestPostgresPublicReadDoesNotBlockOperatorsAndArchivesPastEvents(t *testing.T) {
	pool := testutil.Database(t)
	router := NewRouter(pool)
	token, org := setupAccount(t, router, pool, "public-safety@example.test")
	var today string
	if err := pool.QueryRow(t.Context(), `SELECT ((now() AT TIME ZONE 'Asia/Tehran')::date)::text`).Scan(&today); err != nil {
		t.Fatal(err)
	}
	base := "/api/v1/organizations/" + org + "/tournaments"
	event := decode[tournaments.Tournament](t, requestJSON(t, router, http.MethodPost, base, token, map[string]any{"name": "Public lock test", "date": today, "courts": 2, "gender": "male", "ageCategory": "بزرگسالان", "format": "grandPrix"}, 200))
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(t.Context(), `SELECT id FROM tournaments WHERE id=$1 FOR UPDATE`, event.ID); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/competitions/"+event.ID, nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("public read waited for operator lock: %d %s", rec.Code, rec.Body.String())
	}
	if err = tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	// The authenticated operator can still inspect an archived event.
	if _, err = pool.Exec(t.Context(), `UPDATE tournaments SET event_date='2000-01-01',settings=jsonb_set(settings,'{schedule,days}','[]'::jsonb) WHERE id=$1`, event.ID); err != nil {
		t.Fatal(err)
	}
	requestJSON(t, router, http.MethodGet, base+"/"+event.ID, token, nil, 200)
	archived := decode[map[string]any](t, requestJSON(t, router, http.MethodGet, "/api/v1/public/competitions/"+event.ID, "", nil, 200))
	if archived["date"] != "2000-01-01" || archived["activeDay"] != float64(0) {
		t.Fatalf("archived competition was not returned as a full historical event: %#v", archived)
	}
	archiveList := decode[struct { Items []struct { ID string `json:"id"` } `json:"items"` }](t, requestJSON(t, router, http.MethodGet, "/api/v1/public/competitions?q=Public%20lock%20test", "", nil, 200))
	if len(archiveList.Items) != 1 || archiveList.Items[0].ID != event.ID {
		t.Fatalf("archived competition missing from search: %#v", archiveList.Items)
	}
	for _, url := range []string{"/api/v1/public/competitions/" + event.ID + "/live", "/api/v1/public/ovr?tournamentId=" + event.ID} {
		requestJSON(t, router, http.MethodGet, url, "", nil, 404)
	}
	// An event with a later scheduled day is not an archive yet.
	if _, err = pool.Exec(t.Context(), `UPDATE tournaments SET settings=jsonb_set(settings,'{schedule,days}',jsonb_build_array(jsonb_build_object('day',2,'date',((now() AT TIME ZONE 'Asia/Tehran')::date+1)::text))) WHERE id=$1`, event.ID); err != nil {
		t.Fatal(err)
	}
	requestJSON(t, router, http.MethodGet, "/api/v1/public/competitions/"+event.ID, "", nil, 404)
	futureList := decode[struct { Items []struct { ID string `json:"id"` } `json:"items"` }](t, requestJSON(t, router, http.MethodGet, "/api/v1/public/competitions?q=Public%20lock%20test", "", nil, 200))
	if len(futureList.Items) != 0 {
		t.Fatal("an unfinished multi-day event appeared in the archive")
	}
	// A two-day event remains public on its second day.
	if _, err = pool.Exec(t.Context(), `UPDATE tournaments SET settings=jsonb_set(settings,'{schedule,days}',jsonb_build_array(jsonb_build_object('day',2,'date',$2::text))) WHERE id=$1`, event.ID, today); err != nil {
		t.Fatal(err)
	}
	requestJSON(t, router, http.MethodGet, "/api/v1/public/competitions/"+event.ID, "", nil, 200)
}
