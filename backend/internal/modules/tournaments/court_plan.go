package tournaments

import (
	"context"
	"fmt"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"sort"
	"strings"
	"time"
)

type categoryLoad struct {
	category    string
	load, first int
	pinned      bool
	courts      []int
}

func categoryStats(t *Tournament) []categoryLoad {
	stats := []categoryLoad{}
	positions := map[string]int{}
	for _, m := range t.Matches {
		i, ok := positions[m.WeightCategory]
		if !ok {
			i = len(stats)
			positions[m.WeightCategory] = i
			stats = append(stats, categoryLoad{category: m.WeightCategory})
		}
		if lifecycleIsBye(&m) {
			continue
		}
		s := &stats[i]
		s.load++
		if m.Round == 1 {
			s.first++
		}
		if m.WinnerID != nil || m.MovedAt != nil || lifecycleMatchStatus(&m) == MatchStatusOngoing {
			s.pinned = true
		}
		if m.Court > 0 {
			found := false
			for _, c := range s.courts {
				if c == m.Court {
					found = true
				}
			}
			if !found {
				s.courts = append(s.courts, m.Court)
			}
		}
	}
	for i := range stats {
		sort.Ints(stats[i].courts)
	}
	return stats
}
func applyCourtPlanSingleDay(t *Tournament) {
	stats := categoryStats(t)
	loads := make([]int, t.Courts+1)
	assignment := map[string][]int{}
	free := []categoryLoad{}
	settings := settingsFor(t).Schedule
	for _, stat := range stats {
		if stat.pinned {
			assignment[stat.category] = stat.courts
			for _, m := range t.Matches {
				if m.WeightCategory == stat.category && !lifecycleIsBye(&m) && m.Court > 0 && m.Court <= t.Courts {
					loads[m.Court]++
				}
			}
		} else {
			free = append(free, stat)
		}
	}
	sort.SliceStable(free, func(i, j int) bool { return free[i].load > free[j].load })
	for _, stat := range free {
		if stat.load == 0 {
			assignment[stat.category] = []int{}
			continue
		}
		courts := make([]int, t.Courts)
		for i := range courts {
			courts[i] = i + 1
		}
		sort.SliceStable(courts, func(i, j int) bool { return loads[courts[i]] < loads[courts[j]] })
		switch settings.Mode {
		case "single_court":
			courts = []int{settings.SingleCourt}
		case "split_halves":
			courts = courts[:min(2, t.Courts)]
		case "balanced":
			// All compatible courts participate; keep split halves as a separate mode.
		}
		if settings.Mode == "balanced" {
			assignCategoryCourtsBalanced(t.Matches, stat.category, courts, loads)
		} else {
			assignCategoryCourts(t.Matches, stat.category, courts)
		}
		used := map[int]bool{}
		maxRound := 0
		for _, m := range t.Matches {
			if m.WeightCategory == stat.category {
				maxRound = max(maxRound, m.Round)
			}
		}
		for i := range t.Matches {
			m := &t.Matches[i]
			if m.WeightCategory != stat.category || lifecycleIsBye(m) {
				continue
			}
			if settings.Mode != "single_court" && settings.FinalCourtPolicy == "fixed" && m.Round == maxRound {
				m.Court = settings.FinalCourt
			}
			loads[m.Court]++
			used[m.Court] = true
		}
		assignment[stat.category] = []int{}
		for c := 1; c <= t.Courts; c++ {
			if used[c] {
				assignment[stat.category] = append(assignment[stat.category], c)
			}
		}
	}
	syncCategoryOrders(t)
	t.CourtAssignment = assignment
}

// applyCourtPlanForDay isolates court planning to one event day. Other days
// may already be running or completed and must remain byte-for-byte stable.
func applyCourtPlanForDay(t *Tournament, day int) error {
	dayTournament := *t
	dayTournament.Matches = nil
	dayTournament.CourtAssignment = map[string][]int{}
	for _, match := range t.Matches {
		if match.Day == day {
			dayTournament.Matches = append(dayTournament.Matches, match)
		}
	}
	if err := applyCourtPlan(&dayTournament); err != nil {
		return err
	}
	planned := map[string]Match{}
	for _, match := range dayTournament.Matches {
		planned[match.ID] = match
	}
	for i := range t.Matches {
		if match, ok := planned[t.Matches[i].ID]; ok {
			t.Matches[i] = match
		}
	}
	if t.CourtAssignment == nil {
		t.CourtAssignment = map[string][]int{}
	}
	for category, courts := range dayTournament.CourtAssignment {
		t.CourtAssignment[category] = courts
	}
	return nil
}

// A large bracket can use two fixed halves; smaller categories stay on one court.
func categoryCourtCount(playable, available int) int {
	if playable >= 16 && available >= 2 {
		return 2
	}
	return 1
}
func syncCategoryOrders(t *Tournament) {
	ranks := map[string]int{}
	for i, cat := range WeightOptions(t.AgeCategory, t.Gender) {
		ranks[cat] = i
	}
	indices := []int{}
	for i, m := range t.Matches {
		if !lifecycleIsBye(&m) {
			indices = append(indices, i)
		}
	}
	sort.SliceStable(indices, func(i, j int) bool {
		a, b := t.Matches[indices[i]], t.Matches[indices[j]]
		if a.Court != b.Court {
			return a.Court < b.Court
		}
		if a.WeightCategory != b.WeightCategory {
			return ranks[a.WeightCategory] < ranks[b.WeightCategory]
		}
		if a.Round != b.Round {
			return a.Round < b.Round
		}
		if a.BracketIndex != nil && b.BracketIndex != nil {
			return *a.BracketIndex < *b.BracketIndex
		}
		return false
	})
	counters := map[int]int{}
	for _, i := range indices {
		m := &t.Matches[i]
		counters[m.Court]++
		m.Order = counters[m.Court]
	}
}

func assignCategoryCourts(matches []Match, category string, courts []int) {
	if len(courts) == 0 {
		courts = []int{1}
	}
	rounds := map[int][]int{}
	maxRound := 0
	for i, m := range matches {
		if m.WeightCategory != category {
			continue
		}
		rounds[m.Round] = append(rounds[m.Round], i)
		maxRound = max(maxRound, m.Round)
	}
	for round, indices := range rounds {
		sort.SliceStable(indices, func(i, j int) bool {
			a, b := matches[indices[i]].BracketIndex, matches[indices[j]].BracketIndex
			return a != nil && b != nil && *a < *b
		})
		for position, i := range indices {
			m := &matches[i]
			if lifecycleIsBye(m) {
				m.Court = 0
				m.Order = 0
				continue
			}
			if round == maxRound {
				m.Court = courts[0]
			} else {
				m.Court = courts[min(len(courts)-1, position*len(courts)/len(indices))]
			}
		}
	}
}

func assignCategoryCourtsBalanced(matches []Match, category string, courts, currentLoads []int) {
	if len(courts) == 0 {
		courts = []int{1}
	}
	projected := append([]int(nil), currentLoads...)
	indices := []int{}
	for i := range matches {
		if matches[i].WeightCategory == category {
			indices = append(indices, i)
		}
	}
	sort.SliceStable(indices, func(i, j int) bool {
		a, b := matches[indices[i]], matches[indices[j]]
		if a.Round != b.Round {
			return a.Round < b.Round
		}
		if a.BracketIndex != nil && b.BracketIndex != nil {
			return *a.BracketIndex < *b.BracketIndex
		}
		return a.ID < b.ID
	})
	for _, index := range indices {
		match := &matches[index]
		if lifecycleIsBye(match) {
			match.Court = 0
			match.Order = 0
			continue
		}
		best := courts[0]
		for _, court := range courts[1:] {
			if projected[court] < projected[best] || projected[court] == projected[best] && court < best {
				best = court
			}
		}
		match.Court = best
		projected[best]++
	}
}
func syncMatchOrders(matches []Match) {
	maxima := map[string]int{}
	active := []int{}
	for i, m := range matches {
		if m.Court < 1 || lifecycleIsBye(&m) {
			continue
		}
		active = append(active, i)
		maxima[m.WeightCategory] = max(maxima[m.WeightCategory], m.Round)
	}
	sizes := map[string]map[int]int{}
	for _, i := range active {
		m := matches[i]
		phase := maxima[m.WeightCategory] - m.Round
		if sizes[m.WeightCategory] == nil {
			sizes[m.WeightCategory] = map[int]int{}
		}
		sizes[m.WeightCategory][phase]++
	}
	comparer := collate.New(language.Persian)
	sort.SliceStable(active, func(i, j int) bool {
		a, b := matches[active[i]], matches[active[j]]
		ad := a.WinnerID != nil || lifecycleMatchStatus(&a) == MatchStatusOngoing
		bd := b.WinnerID != nil || lifecycleMatchStatus(&b) == MatchStatusOngoing
		if ad != bd {
			return ad
		}
		if ad {
			return a.Order < b.Order
		}
		pa, pb := maxima[a.WeightCategory]-a.Round, maxima[b.WeightCategory]-b.Round
		if pa != pb {
			return pa > pb
		}
		if a.Court != b.Court {
			return a.Court < b.Court
		}
		if sizes[a.WeightCategory][pa] != sizes[b.WeightCategory][pb] {
			return sizes[a.WeightCategory][pa] > sizes[b.WeightCategory][pb]
		}
		if a.WeightCategory != b.WeightCategory {
			return comparer.CompareString(a.WeightCategory, b.WeightCategory) < 0
		}
		return a.Side < b.Side
	})
	orders := map[[2]int]int{}
	for _, i := range active {
		m := &matches[i]
		key := [2]int{m.Day, m.Court}
		orders[key]++
		m.Order = orders[key]
	}
}
func (s *tournamentService) RebalanceCourts(ctx context.Context, id string) (*Tournament, error) {
	t, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if hasStartedMatches(t) {
		if len(settingsFor(t).Schedule.Days) < 2 {
			return nil, ErrMatchLocked
		}
		changed := false
		for _, day := range settingsFor(t).Schedule.Days {
			if hasStartedMatchesForDay(t, day.Day) {
				continue
			}
			subset := *t
			subset.Matches = nil
			subset.CourtAssignment = map[string][]int{}
			indices := []int{}
			for i, match := range t.Matches {
				if match.Day == day.Day {
					subset.Matches = append(subset.Matches, match)
					indices = append(indices, i)
				}
			}
			if len(indices) == 0 {
				continue
			}
			clearManualSchedule(&subset)
			clearMatchNumbers(&subset)
			if err := applyCourtPlan(&subset); err != nil {
				return nil, err
			}
			for j, i := range indices {
				t.Matches[i] = subset.Matches[j]
			}
			if t.CourtAssignment == nil {
				t.CourtAssignment = map[string][]int{}
			}
			for category, courts := range subset.CourtAssignment {
				t.CourtAssignment[category] = courts
			}
			changed = true
		}
		if !changed {
			return nil, ErrMatchLocked
		}
		t.UpdatedAt = time.Now().UTC()
		if err := s.repository.Update(ctx, t); err != nil {
			return nil, err
		}
		return t, nil
	}
	clearManualSchedule(t)
	clearMatchNumbers(t)
	if err := applyCourtPlan(t); err != nil {
		return nil, err
	}
	if allDrawsComplete(t) {
		if err := scheduleRestAwareOrders(t); err != nil {
			return nil, err
		}
		if err := assignMatchNumbers(t); err != nil {
			return nil, err
		}
	}
	t.UpdatedAt = time.Now().UTC()
	if err = s.repository.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *tournamentService) RebalanceCourtsForDay(ctx context.Context, id string, day int) (*Tournament, error) {
	t, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if day < 1 || day > len(settingsFor(t).Schedule.Days) {
		return nil, ErrInvalidTournamentInput
	}
	if hasStartedMatchesForDay(t, day) {
		return nil, ErrMatchLocked
	}
	subset := *t
	subset.Matches = nil
	subset.CourtAssignment = map[string][]int{}
	indices := []int{}
	for i, match := range t.Matches {
		if match.Day == day {
			subset.Matches = append(subset.Matches, match)
			indices = append(indices, i)
		}
	}
	if len(indices) == 0 {
		return nil, ErrMatchLocked
	}
	clearManualSchedule(&subset)
	clearMatchNumbers(&subset)
	if err := applyCourtPlan(&subset); err != nil {
		return nil, err
	}
	for j, i := range indices {
		t.Matches[i] = subset.Matches[j]
	}
	if t.CourtAssignment == nil {
		t.CourtAssignment = map[string][]int{}
	}
	for category, courts := range subset.CourtAssignment {
		t.CourtAssignment[category] = courts
	}
	t.UpdatedAt = time.Now().UTC()
	if err := s.repository.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func clearManualSchedule(t *Tournament) {
	for i := range t.Matches {
		t.Matches[i].MovedAt = nil
		t.Matches[i].SourceCourt = nil
		t.Matches[i].SourceOrder = nil
		t.Matches[i].SourceLabel = nil
	}
}

func applyCourtPlan(t *Tournament) error {
	assignment := map[string][]int{}
	for _, day := range settingsFor(t).Schedule.Days {
		subset := *t
		subset.Matches = []Match{}
		indices := []int{}
		for i, m := range t.Matches {
			if dayForCategory(t, m.WeightCategory) == day.Day {
				m.Day = day.Day
				subset.Matches = append(subset.Matches, m)
				indices = append(indices, i)
			}
		}
		applyCourtPlanSingleDay(&subset)
		if err := applyHoguCourtPlan(&subset); err != nil {
			return err
		}
		for i, index := range indices {
			t.Matches[index] = subset.Matches[i]
		}
		for cat, courts := range subset.CourtAssignment {
			assignment[cat] = courts
		}
	}
	t.CourtAssignment = assignment
	return nil
}

// Keep each weight category on courts carrying its required protector size.
func applyHoguCourtPlan(t *Tournament) error {
	hogu := settingsFor(t).Hogu
	if !hogu.Enabled {
		return nil
	}
	loads := make([]int, t.Courts+1)
	categories := make([]string, 0, len(t.CourtAssignment))
	for category := range t.CourtAssignment {
		categories = append(categories, category)
	}
	sort.SliceStable(categories, func(i, j int) bool {
		left, right := 0, 0
		for _, match := range t.Matches {
			if lifecycleIsBye(&match) {
				continue
			}
			if match.WeightCategory == categories[i] {
				left++
			}
			if match.WeightCategory == categories[j] {
				right++
			}
		}
		if left == right {
			return categories[i] < categories[j]
		}
		return left > right
	})
	for _, category := range categories {
		size := strings.TrimSpace(hogu.CategorySizes[category])
		if size == "" {
			continue
		}
		compatible := []int{}
		for court := 1; court <= t.Courts; court++ {
			for _, available := range hogu.CourtSizes[court] {
				if strings.TrimSpace(available) == size {
					compatible = append(compatible, court)
					break
				}
			}
		}
		if len(compatible) == 0 {
			return fmt.Errorf("%w: no court has hogu size %s required for category %s", ErrInvalidTournamentInput, size, category)
		}
		scheduleMode := settingsFor(t).Schedule.Mode
		if scheduleMode == "single_court" {
			single := settingsFor(t).Schedule.SingleCourt
			if !containsInt(compatible, single) {
				return fmt.Errorf("%w: court %d does not have hogu size %s required for category %s", ErrInvalidTournamentInput, single, size, category)
			}
			compatible = []int{single}
		}
		moved := map[string]int{}
		for _, match := range t.Matches {
			if match.WeightCategory == category && match.MovedAt != nil && !lifecycleIsBye(&match) {
				if !containsInt(compatible, match.Court) {
					return fmt.Errorf("%w: manually moved match in category %s is on a court without hogu size %s", ErrInvalidTournamentInput, category, size)
				}
				moved[match.ID] = match.Court
			}
		}
		sort.SliceStable(compatible, func(i, j int) bool {
			if loads[compatible[i]] == loads[compatible[j]] {
				return compatible[i] < compatible[j]
			}
			return loads[compatible[i]] < loads[compatible[j]]
		})
		if scheduleMode == "split_halves" && len(compatible) > 2 {
			compatible = compatible[:2]
		}
		if scheduleMode == "balanced" {
			assignCategoryCourtsBalanced(t.Matches, category, compatible, loads)
		} else {
			assignCategoryCourts(t.Matches, category, compatible)
		}

		maxRound := 0
		for _, m := range t.Matches {
			if m.WeightCategory == category {
				maxRound = max(maxRound, m.Round)
			}
		}
		for i := range t.Matches {
			m := &t.Matches[i]
			if m.WeightCategory == category && !lifecycleIsBye(m) && scheduleMode != "single_court" && settingsFor(t).Schedule.FinalCourtPolicy == "fixed" && m.Round == maxRound {
				finalCourt := settingsFor(t).Schedule.FinalCourt
				if !containsString(hogu.CourtSizes[finalCourt], size) {
					return fmt.Errorf("%w: final court does not have hogu size %s", ErrInvalidCourt, size)
				}
				m.Court = finalCourt
			}
			if court, ok := moved[t.Matches[i].ID]; ok {
				t.Matches[i].Court = court
			}
		}
		used := []int{}
		for _, m := range t.Matches {
			if m.WeightCategory == category && !lifecycleIsBye(&m) && m.Court > 0 {
				loads[m.Court]++
				if !containsInt(used, m.Court) {
					used = append(used, m.Court)
				}
			}
		}
		t.CourtAssignment[category] = used
	}
	syncCategoryOrders(t)
	return nil
}

func containsInt(values []int, value int) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}
