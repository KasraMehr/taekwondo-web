package leagues

import (
	"backend/internal/modules/tournaments"
	"testing"
)

func TestLateLeagueRegistrationPreservesCompletedDays(t *testing.T) {
	completed := tournaments.MatchStatusCompleted
	pending := tournaments.MatchStatusPending
	event := &tournaments.Tournament{Settings: &tournaments.TournamentSettings{Schedule: tournaments.ScheduleSettings{CategoryDays: map[string]int{"-54": 1, "-58": 2}}}}
	if !acceptsLateLeagueAthlete(event, "-54") {
		t.Fatal("undrawn week blocked")
	}
	event.Matches = []tournaments.Match{{WeightCategory: "-54", Day: 1, Status: &completed}}
	if acceptsLateLeagueAthlete(event, "-54") {
		t.Fatal("completed weight accepts new members")
	}
	if acceptsLateLeagueAthlete(event, "-63") {
		t.Fatal("completed first day accepts historical entrant")
	}
	if !acceptsLateLeagueAthlete(event, "-58") {
		t.Fatal("undrawn second day blocked after first day finished")
	}
	event.Matches = append(event.Matches, tournaments.Match{WeightCategory: "-58", Day: 2, Status: &pending})
	if !acceptsLateLeagueAthlete(event, "-58") {
		t.Fatal("pending draw blocks new member")
	}
	event.Matches[1].Status = &completed
	if acceptsLateLeagueAthlete(event, "-58") {
		t.Fatal("finished second day accepts new member")
	}
}
