package tournaments

import (
	"context"
	"fmt"
	"sort"
	"time"
)

func hasStartedMatches(t *Tournament) bool {
	for _, m := range t.Matches {
		if !lifecycleIsBye(&m) && (lifecycleHasResult(&m) || lifecycleMatchStatus(&m) == MatchStatusOngoing) {
			return true
		}
	}
	return false
}
func hasStartedMatchesForDay(t *Tournament, day int) bool {
	for _, m := range t.Matches {
		if m.Day == day && !lifecycleIsBye(&m) && (lifecycleHasResult(&m) || lifecycleMatchStatus(&m) == MatchStatusOngoing) {
			return true
		}
	}
	return false
}
func clearMatchNumbers(t *Tournament) {
	for i := range t.Matches {
		t.Matches[i].MatchNumber = nil
		t.Matches[i].ScheduledStartMinute = nil
		t.Matches[i].ScheduledEndMinute = nil
		t.Matches[i].ScheduledWaitMinutes = 0
	}
}

type DrawReadiness struct {
	Ready               bool     `json:"ready"`
	AllReady            bool     `json:"allReady"`
	ReadyDays           []int    `json:"readyDays"`
	NumberableDays      []int    `json:"numberableDays"`
	PendingWeighIns     []string `json:"pendingWeighIns"`
	UndrawnCategories   []string `json:"undrawnCategories"`
	NoContestCategories []string `json:"noContestCategories"`
}

func CheckDrawReadiness(t *Tournament) DrawReadiness {
	result := DrawReadiness{ReadyDays: []int{}, NumberableDays: []int{}, PendingWeighIns: []string{}, UndrawnCategories: []string{}, NoContestCategories: []string{}}
	for day := 1; day <= len(settingsFor(t).Schedule.Days); day++ {
		dayResult := checkDrawReadinessForDay(t, day)
		result.PendingWeighIns = append(result.PendingWeighIns, dayResult.PendingWeighIns...)
		result.UndrawnCategories = append(result.UndrawnCategories, dayResult.UndrawnCategories...)
		result.NoContestCategories = append(result.NoContestCategories, dayResult.NoContestCategories...)
		if dayResult.Ready {
			result.ReadyDays = append(result.ReadyDays, day)
			if !hasStartedMatchesForDay(t, day) {
				for _, match := range t.Matches {
					if match.Day != day || lifecycleIsBye(&match) {
						continue
					}
					result.NumberableDays = append(result.NumberableDays, day)
					break
				}
			}
		}
	}
	result.Ready = len(result.ReadyDays) > 0
	result.AllReady = len(result.ReadyDays) == len(settingsFor(t).Schedule.Days)
	return result
}

func checkDrawReadinessForDay(t *Tournament, day int) DrawReadiness {
	result := DrawReadiness{PendingWeighIns: []string{}, UndrawnCategories: []string{}, NoContestCategories: []string{}}
	for _, cat := range WeightOptions(t.AgeCategory, t.Gender) {
		if dayForCategory(t, cat) != day {
			continue
		}
		total, passed := 0, 0
		pending := false
		for _, a := range t.Athletes {
			if a.WeightCategory != cat {
				continue
			}
			total++
			if athletePassedWeighIn(a) {
				passed++
			} else if a.WeighIn == nil || a.WeighIn.Status != WeighInFailed {
				pending = true
			}
		}
		if total == 0 {
			continue
		}
		if pending {
			result.PendingWeighIns = append(result.PendingWeighIns, cat)
		}
		if passed >= 2 && !bracketExistsForCategory(t.Matches, cat) {
			result.UndrawnCategories = append(result.UndrawnCategories, cat)
		}
		if !pending && passed < 2 {
			result.NoContestCategories = append(result.NoContestCategories, cat)
		}
	}
	hasMatches := false
	for _, match := range t.Matches {
		if match.Day == day && !lifecycleIsBye(&match) {
			hasMatches = true
			break
		}
	}
	result.Ready = hasMatches && len(result.PendingWeighIns) == 0 && len(result.UndrawnCategories) == 0
	return result
}
func allDrawsComplete(t *Tournament) bool {
	readiness := CheckDrawReadiness(t)
	return len(readiness.ReadyDays) == len(settingsFor(t).Schedule.Days)
}

// Numbering runs only after the entire event's draws are complete. Preview has no writes.
func (s *tournamentService) NumberMatches(ctx context.Context, id string, preview bool) (*Tournament, error) {
	return s.numberMatchesWithPriority(ctx, id, preview, nil, nil, nil, 0)
}

func (s *tournamentService) NumberMatchesForDay(ctx context.Context, id string, preview bool, day int) (*Tournament, error) {
	return s.numberMatchesWithPriority(ctx, id, preview, nil, nil, nil, day)
}

// NumberMatchesWithPriority applies a validated AI suggested category priority.
// All bracket, rest, court and number constraints still use the normal scheduler.
func (s *tournamentService) NumberMatchesWithPriority(ctx context.Context, id string, preview bool, priority []string) (*Tournament, error) {
	return s.numberMatchesWithPriority(ctx, id, preview, priority, nil, nil, 0)
}

type GuidedNumberingOptions struct {
	MatchMinutes int            `json:"matchMinutes"`
	RestMinutes  int            `json:"restMinutes"`
	StartAt      int            `json:"startAt"`
	LimitHogu    bool           `json:"limitHogu"`
	HoguPairs    map[string]int `json:"hoguPairs"`
}

func (s *tournamentService) NumberMatchesWithPlan(ctx context.Context, id string, preview bool, priority []string, courts map[string][]int, options *GuidedNumberingOptions) (*Tournament, error) {
	return s.numberMatchesWithPriority(ctx, id, preview, priority, courts, options, 0)
}

func (s *tournamentService) NumberMatchesWithPlanForDay(ctx context.Context, id string, preview bool, priority []string, courts map[string][]int, options *GuidedNumberingOptions, day int) (*Tournament, error) {
	return s.numberMatchesWithPriority(ctx, id, preview, priority, courts, options, day)
}

func (s *tournamentService) numberMatchesWithPriority(ctx context.Context, id string, preview bool, priority []string, courts map[string][]int, options *GuidedNumberingOptions, day int) (*Tournament, error) {
	t, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if day > 0 {
		if day > len(settingsFor(t).Schedule.Days) {
			return nil, fmt.Errorf("%w: invalid event day", ErrInvalidTournamentInput)
		}
		return s.numberReadyDays(ctx, t, preview, priority, courts, options, day)
	}
	if len(settingsFor(t).Schedule.Days) > 1 && (!allDrawsComplete(t) || hasStartedMatches(t)) {
		return s.numberReadyDays(ctx, t, preview, priority, courts, options, 0)
	}
	if !allDrawsComplete(t) {
		return nil, fmt.Errorf("%w: finish all weigh-ins and category draws before numbering", ErrMatchLocked)
	}
	if hasStartedMatches(t) {
		return nil, fmt.Errorf("%w: numbering is locked after the first match starts", ErrMatchLocked)
	}
	if options != nil {
		if options.MatchMinutes < 1 || options.MatchMinutes > 60 || options.RestMinutes < 0 || options.RestMinutes > 120 || options.StartAt < 1 || options.StartAt > 1000000 {
			return nil, fmt.Errorf("%w: invalid guided numbering settings", ErrInvalidTournamentInput)
		}
		settings := settingsFor(t)
		settings.Schedule.MatchMinutes = options.MatchMinutes
		settings.Schedule.RestMinutes = options.RestMinutes
		settings.Numbering.StartAt = options.StartAt
		applyDefaultHoguSizes(t, &settings.Hogu)
		settings.Hogu.Enabled = options.LimitHogu
		if options.LimitHogu {
			settings.Hogu.PairCounts = map[string]int{}
			settings.Hogu.CourtSizes = map[int][]string{}
			for size, count := range options.HoguPairs {
				if !validHoguSize(size) || count < 0 || count > 100 {
					return nil, fmt.Errorf("%w: invalid hogu inventory", ErrInvalidTournamentInput)
				}
				settings.Hogu.PairCounts[size] = count
				if count > 0 {
					for court := 1; court <= t.Courts; court++ {
						settings.Hogu.CourtSizes[court] = append(settings.Hogu.CourtSizes[court], size)
					}
				}
			}
			for _, m := range t.Matches {
				if !lifecycleIsBye(&m) && settings.Hogu.PairCounts[settings.Hogu.CategorySizes[m.WeightCategory]] < 1 {
					return nil, fmt.Errorf("%w: hogu size %s is unavailable", ErrInvalidTournamentInput, settings.Hogu.CategorySizes[m.WeightCategory])
				}
			}
		} else {
			settings.Hogu.PairCounts = nil
		}
		t.Settings = &settings
	}
	if courts != nil {
		if hasManualSchedule(t) {
			return nil, fmt.Errorf("%w: guided numbering requires an automatic court schedule", ErrMatchLocked)
		}
		playable := map[string]bool{}
		for _, m := range t.Matches {
			if !lifecycleIsBye(&m) {
				playable[m.WeightCategory] = true
			}
		}
		if len(courts) != len(playable) {
			return nil, fmt.Errorf("%w: select courts for every playable category", ErrInvalidTournamentInput)
		}
		settings := settingsFor(t)
		for category, selected := range courts {
			if !playable[category] || len(selected) < 1 || len(selected) > 2 {
				return nil, fmt.Errorf("%w: invalid court selection", ErrInvalidTournamentInput)
			}
			seen := map[int]bool{}
			for _, court := range selected {
				if court < 1 || court > t.Courts || seen[court] {
					return nil, fmt.Errorf("%w: invalid court selection", ErrInvalidTournamentInput)
				}
				if settings.Hogu.Enabled && !containsString(settings.Hogu.CourtSizes[court], settings.Hogu.CategorySizes[category]) {
					return nil, fmt.Errorf("%w: selected court has incompatible hogu", ErrInvalidCourt)
				}
				seen[court] = true
			}
		}
	}
	if len(priority) > 0 {
		allowed := map[string]bool{}
		for _, category := range WeightOptions(t.AgeCategory, t.Gender) {
			allowed[category] = true
		}
		seen := map[string]bool{}
		for _, category := range priority {
			if !allowed[category] || seen[category] {
				return nil, fmt.Errorf("%w: invalid category priority", ErrInvalidTournamentInput)
			}
			seen[category] = true
		}
		if hasManualSchedule(t) {
			return nil, fmt.Errorf("%w: AI numbering requires an automatic court schedule", ErrMatchLocked)
		}
	}
	// Never redistribute an approved manual queue during ordinary numbering.
	if !hasManualSchedule(t) {
		clearMatchNumbers(t)
		if courts == nil {
			if err = applyCourtPlan(t); err != nil {
				return nil, err
			}
		} else {
			for category, selected := range courts {
				assignCategoryCourts(t.Matches, category, selected)
			}
			syncCategoryOrders(t)
		}
	}
	if err = buildScheduleTimelineWithPlan(t, hasManualSchedule(t), priority, courts); err != nil {
		return nil, err
	}
	needsNumbers := !hasManualSchedule(t)
	for _, m := range t.Matches {
		if !lifecycleIsBye(&m) && m.MatchNumber == nil {
			needsNumbers = true
		}
	}
	if needsNumbers {
		if err = assignMatchNumbers(t); err != nil {
			return nil, err
		}
	}
	if preview {
		return t, nil
	}
	t.UpdatedAt = time.Now().UTC()
	if err = s.repository.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// numberReadyDays schedules or replans only complete, unstarted event days.
// This lets each day use guided numbering as soon as its own weigh-ins and
// draws are ready, without waiting for or rewriting another event day.
func (s *tournamentService) numberReadyDays(ctx context.Context, t *Tournament, preview bool, priority []string, courts map[string][]int, options *GuidedNumberingOptions, selectedDay int) (*Tournament, error) {
	readiness := CheckDrawReadiness(t)
	if t.CourtAssignment == nil {
		t.CourtAssignment = map[string][]int{}
	}
	ready := map[int]bool{}
	for _, day := range readiness.NumberableDays {
		if selectedDay == 0 || day == selectedDay {
			ready[day] = true
		}
	}
	targetCategories := map[string]bool{}
	for _, match := range t.Matches {
		if ready[match.Day] && !lifecycleIsBye(&match) {
			targetCategories[match.WeightCategory] = true
		}
	}
	if len(targetCategories) == 0 {
		return nil, fmt.Errorf("%w: no complete event day is available for numbering", ErrMatchLocked)
	}
	if options != nil {
		if options.MatchMinutes < 1 || options.MatchMinutes > 60 || options.RestMinutes < 0 || options.RestMinutes > 120 || options.StartAt < 1 || options.StartAt > 1000000 {
			return nil, fmt.Errorf("%w: invalid guided numbering settings", ErrInvalidTournamentInput)
		}
		settings := settingsFor(t)
		settings.Schedule.MatchMinutes = options.MatchMinutes
		settings.Schedule.RestMinutes = options.RestMinutes
		settings.Numbering.StartAt = options.StartAt
		applyDefaultHoguSizes(t, &settings.Hogu)
		settings.Hogu.Enabled = options.LimitHogu
		if options.LimitHogu {
			settings.Hogu.PairCounts = map[string]int{}
			settings.Hogu.CourtSizes = map[int][]string{}
			for size, count := range options.HoguPairs {
				if !validHoguSize(size) || count < 0 || count > 100 {
					return nil, fmt.Errorf("%w: invalid hogu inventory", ErrInvalidTournamentInput)
				}
				settings.Hogu.PairCounts[size] = count
				if count > 0 {
					for court := 1; court <= t.Courts; court++ {
						settings.Hogu.CourtSizes[court] = append(settings.Hogu.CourtSizes[court], size)
					}
				}
			}
		} else {
			settings.Hogu.PairCounts = nil
		}
		t.Settings = &settings
	}
	if courts != nil {
		if len(courts) != len(targetCategories) {
			return nil, fmt.Errorf("%w: select courts for every playable category", ErrInvalidTournamentInput)
		}
		settings := settingsFor(t)
		for category, selected := range courts {
			if !targetCategories[category] || len(selected) < 1 || len(selected) > 2 {
				return nil, fmt.Errorf("%w: invalid court selection", ErrInvalidTournamentInput)
			}
			seen := map[int]bool{}
			for _, court := range selected {
				if court < 1 || court > t.Courts || seen[court] {
					return nil, fmt.Errorf("%w: invalid court selection", ErrInvalidTournamentInput)
				}
				if settings.Hogu.Enabled && !containsString(settings.Hogu.CourtSizes[court], settings.Hogu.CategorySizes[category]) {
					return nil, fmt.Errorf("%w: selected court has incompatible hogu", ErrInvalidCourt)
				}
				seen[court] = true
			}
		}
	}
	if len(priority) > 0 {
		seen := map[string]bool{}
		for _, category := range priority {
			if !targetCategories[category] || seen[category] {
				return nil, fmt.Errorf("%w: invalid category priority", ErrInvalidTournamentInput)
			}
			seen[category] = true
		}
		if len(seen) != len(targetCategories) {
			return nil, fmt.Errorf("%w: select every playable category", ErrInvalidTournamentInput)
		}
	}
	changed := false
	for day := 1; day <= len(settingsFor(t).Schedule.Days); day++ {
		if !ready[day] || hasStartedMatchesForDay(t, day) {
			continue
		}
		dayTournament := *t
		dayTournament.Matches = nil
		dayTournament.CourtAssignment = map[string][]int{}
		for _, match := range t.Matches {
			if match.Day == day {
				dayTournament.Matches = append(dayTournament.Matches, match)
			}
		}
		if settingsFor(t).Numbering.Scope == "tournament" {
			maximum := settingsFor(t).Numbering.StartAt - 1
			for _, match := range t.Matches {
				if match.Day != day && match.MatchNumber != nil && *match.MatchNumber > maximum {
					maximum = *match.MatchNumber
				}
			}
			settings := settingsFor(&dayTournament)
			settings.Numbering.StartAt = maximum + 1
			dayTournament.Settings = &settings
		}
		manual := hasManualSchedule(&dayTournament)
		if manual && (courts != nil || len(priority) > 0) {
			return nil, fmt.Errorf("%w: guided numbering requires an automatic court schedule", ErrMatchLocked)
		}
		clearMatchNumbers(&dayTournament)
		dayCourts := map[string][]int(nil)
		if manual {
			// Keep the approved court and order; only compute times and numbers.
		} else if courts == nil {
			if err := applyCourtPlan(&dayTournament); err != nil {
				return nil, err
			}
		} else {
			dayCourts = map[string][]int{}
			for category := range targetCategories {
				if dayForCategory(t, category) == day {
					dayCourts[category] = courts[category]
					assignCategoryCourts(dayTournament.Matches, category, courts[category])
				}
			}
			syncCategoryOrders(&dayTournament)
		}
		dayPriority := make([]string, 0, len(priority))
		for _, category := range priority {
			if dayForCategory(t, category) == day {
				dayPriority = append(dayPriority, category)
			}
		}
		if err := buildScheduleTimelineWithPlan(&dayTournament, manual, dayPriority, dayCourts); err != nil {
			return nil, err
		}
		if err := assignMatchNumbers(&dayTournament); err != nil {
			return nil, err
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
		for category, assigned := range dayTournament.CourtAssignment {
			t.CourtAssignment[category] = assigned
		}
		changed = true
	}
	if !changed {
		return nil, fmt.Errorf("%w: no complete event day is available for numbering", ErrMatchLocked)
	}
	if preview {
		return t, nil
	}
	t.UpdatedAt = time.Now().UTC()
	if err := s.repository.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// Automatic scheduling uses shared minutes across all courts.
func scheduleRestAwareOrders(t *Tournament) error {
	return buildScheduleTimeline(t, hasManualSchedule(t))
}

func assignMatchNumbers(t *Tournament) error {
	if err := lifecycleValidateBracket(t); err != nil {
		return err
	}
	// Each court queue and each bracket feeder imposes an ordering dependency.
	indices := []int{}
	deps := map[string][]string{}
	done := map[string]bool{}
	for i, m := range t.Matches {
		if lifecycleIsBye(&m) {
			done[m.ID] = true
			continue
		}
		indices = append(indices, i)
	}
	sort.SliceStable(indices, func(i, j int) bool {
		a, b := t.Matches[indices[i]], t.Matches[indices[j]]
		if a.Day != b.Day {
			return a.Day < b.Day
		}
		if a.ScheduledStartMinute != nil && b.ScheduledStartMinute != nil && *a.ScheduledStartMinute != *b.ScheduledStartMinute {
			return *a.ScheduledStartMinute < *b.ScheduledStartMinute
		}
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		if a.Court != b.Court {
			return a.Court < b.Court
		}
		return a.ID < b.ID
	})
	previous := map[[2]int]string{}
	for _, i := range indices {
		m := t.Matches[i]
		key := [2]int{m.Day, m.Court}
		if prev := previous[key]; prev != "" {
			deps[m.ID] = append(deps[m.ID], prev)
		}
		previous[key] = m.ID
	}
	for _, m := range t.Matches {
		if m.NextMatchID != nil {
			deps[*m.NextMatchID] = append(deps[*m.NextMatchID], m.ID)
		}
	}
	counters := map[string]int{}
	remaining := len(indices)
	settings := settingsFor(t).Numbering
	for remaining > 0 {
		selected := -1
		for _, i := range indices {
			m := t.Matches[i]
			if done[m.ID] {
				continue
			}
			ready := true
			for _, dep := range deps[m.ID] {
				if !done[dep] {
					ready = false
					break
				}
			}
			if ready {
				selected = i
				break
			}
		}
		if selected < 0 {
			return fmt.Errorf("%w: court order contradicts bracket dependencies", ErrInvalidMatchPosition)
		}
		m := &t.Matches[selected]
		key := "all"
		switch settings.Scope {
		case "day":
			key = fmt.Sprint(m.Day)
		case "court_day":
			key = fmt.Sprintf("%d/%d", m.Day, m.Court)
		}
		number := settings.StartAt + counters[key]
		counters[key]++
		m.MatchNumber = &number
		done[m.ID] = true
		remaining--
	}
	return nil
}

func sameNumberScope(t *Tournament, day, court int, other Match) bool {
	switch settingsFor(t).Numbering.Scope {
	case "day":
		return other.Day == day
	case "court_day":
		return other.Day == day && other.Court == court
	default:
		return true
	}
}
