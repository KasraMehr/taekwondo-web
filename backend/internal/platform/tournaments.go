package platform

import (
	"backend/internal/modules/tournaments"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

func numberingDay(r *Request) (int, error) {
	if raw := r.C.Query("day"); raw != "" {
		day, err := strconv.Atoi(raw)
		if err != nil || day < 1 {
			return 0, bad("invalid numbering day")
		}
		return day, nil
	}
	return 0, nil
}

func refreshLeagueStandings(r *Request, tournamentID string) error {
	tournament, err := r.Service().GetByID(r.Context(), tournamentID)
	if err != nil {
		return err
	}
	if tournament.LeagueID == nil || *tournament.LeagueID == "" {
		return nil
	}
	_, err = r.LeagueService().Publish(r.Context(), *tournament.LeagueID, tournamentID)
	return err
}

func tournamentBody[T any](a *API, permission string, fn func(*Request, T) (any, error)) gin.HandlerFunc {
	return a.route(true, true, func(r *Request) (any, error) {
		var err error
		if id := r.C.Param("tournament"); id != "" {
			if matchID := r.C.Param("match"); matchID != "" && permission == permMatchesOperate {
				err = r.authorizeMatch(permission, id, matchID)
			} else {
				err = r.authorizeTournament(permission, id)
			}
		} else {
			err = r.permit(permission)
		}
		if err != nil {
			return nil, err
		}
		in, err := bind[T](r)
		if err != nil {
			return nil, err
		}
		return fn(r, in)
	})
}
func (a *API) tournamentRoutes(org *gin.RouterGroup) {
	org.GET("/tournament-settings-options", a.route(true, true, func(r *Request) (any, error) {
		if err := r.permit(permTournamentsRead); err != nil {
			return nil, err
		}
		return gin.H{
			"scheduleModes":      []gin.H{{"value": "single_court", "label": "همه بازی‌ها روی یک زمین"}, {"value": "split_halves", "label": "دو نیمه جدول روی دو زمین تا فینال"}, {"value": "balanced", "label": "بلوک‌های وزن با توازن زمین‌ها"}},
			"numberingScopes":    []gin.H{{"value": "tournament", "label": "شماره یکتا در کل تورنومنت"}, {"value": "day", "label": "شروع مجدد در هر روز"}, {"value": "court_day", "label": "شروع مجدد برای هر زمین در هر روز"}},
			"numberingOrders":    []gin.H{{"value": "category", "label": "اولویت وزن‌های سبک‌تر در هر مرحله"}, {"value": "rounds", "label": "اولویت دورها، سپس ترتیب قرعه"}},
			"dayAssignments":     []gin.H{{"value": "manual", "label": "انتخاب دستی روز هر وزن"}, {"value": "alternating", "label": "اوزان فرد روز اول، زوج روز دوم"}, {"value": "alternating_reverse", "label": "اوزان زوج روز اول، فرد روز دوم"}},
			"finalCourtPolicies": []gin.H{{"value": "primary", "label": "زمین اصلی همان وزن"}, {"value": "fixed", "label": "زمین منتخب برای فینال‌ها"}},
			"ageCategories":      tournaments.AgeCategories(),
		}, nil
	}))
	group := org.Group("/tournaments")
	group.POST("", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.CreateTournamentInput) (any, error) {
		return r.Service().Create(r.Context(), in)
	}))
	group.GET("", a.route(true, true, func(r *Request) (any, error) {
		if err := r.official(); err != nil {
			return nil, err
		}
		limit, _ := strconv.Atoi(r.C.Query("limit"))
		offset, _ := strconv.Atoi(r.C.Query("offset"))
		items, err := r.Service().List(r.Context(), tournaments.TournamentListFilter{Limit: limit, Offset: offset})
		if err != nil {
			return nil, err
		}
		if len(r.Scope.TournamentIDs) == 0 {
			return items, nil
		}
		filtered := []tournaments.Tournament{}
		for _, item := range items {
			if r.permitsTournament(item.ID) {
				filtered = append(filtered, item)
			}
		}
		return filtered, nil
	}))
	group.GET("/:tournament", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsRead, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		return r.Service().GetByID(r.Context(), r.C.Param("tournament"))
	}))
	group.PUT("/:tournament", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.UpdateTournamentInput) (any, error) {
		return r.Service().Update(r.Context(), r.C.Param("tournament"), in)
	}))
	group.POST("/:tournament/import", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.ImportTournamentInput) (any, error) {
		return r.Service().ImportSnapshot(r.Context(), r.C.Param("tournament"), in)
	}))
	group.DELETE("/:tournament", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		return nil, r.Service().Delete(r.Context(), r.C.Param("tournament"))
	}))
	group.GET("/:tournament/settings", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsRead, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		t, err := r.Service().GetByID(r.Context(), r.C.Param("tournament"))
		if err != nil {
			return nil, err
		}
		return t.Settings, nil
	}))
	group.PUT("/:tournament/settings", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.TournamentSettings) (any, error) {
		return r.Service().UpdateSettings(r.Context(), r.C.Param("tournament"), in)
	}))
	group.POST("/:tournament/athletes", tournamentBody(a, permAthletesManage, func(r *Request, in tournaments.AddAthleteInput) (any, error) {
		return r.Service().AddAthlete(r.Context(), r.C.Param("tournament"), in)
	}))
	group.PUT("/:tournament/athletes/:entry", tournamentBody(a, permAthletesManage, func(r *Request, in tournaments.UpdateAthleteInput) (any, error) {
		updated, err := r.Service().UpdateAthlete(r.Context(), r.C.Param("tournament"), r.C.Param("entry"), in)
		if err != nil {
			return nil, err
		}
		t, err := r.Service().GetByID(r.Context(), r.C.Param("tournament"))
		if err != nil {
			return nil, err
		}
		if t.LeagueID != nil && updated.ProfileID != nil {
			var leagueAthleteID string
			err = r.Tx.QueryRow(r.Context(), `SELECT id::text FROM league_athletes WHERE league_id=$1 AND profile_id=$2`, *t.LeagueID, *updated.ProfileID).Scan(&leagueAthleteID)
			if err != nil {
				return nil, err
			}
			if err = r.LeagueService().SyncTournamentAthlete(r.Context(), *t.LeagueID, leagueAthleteID, in); err != nil {
				return nil, err
			}
		}
		return updated, nil
	}))
	group.DELETE("/:tournament/athletes/:entry", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permAthletesManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		return nil, r.Service().RemoveAthlete(r.Context(), r.C.Param("tournament"), r.C.Param("entry"))
	}))
	group.POST("/:tournament/athletes/:entry/weigh-in/preview", tournamentBody(a, permWeighInManage, func(r *Request, in tournaments.PreviewWeighInInput) (any, error) {
		return r.Service().PreviewWeighIn(r.Context(), r.C.Param("tournament"), r.C.Param("entry"), in)
	}))
	group.POST("/:tournament/athletes/:entry/weigh-in", tournamentBody(a, permWeighInManage, func(r *Request, in tournaments.RecordWeighInInput) (any, error) {
		return r.Service().RecordWeighIn(r.Context(), r.C.Param("tournament"), r.C.Param("entry"), in)
	}))
	group.POST("/:tournament/athletes/:entry/weigh-in/signature", tournamentBody(a, permWeighInManage, func(r *Request, in tournaments.SignWeighInInput) (any, error) {
		return r.Service().SignWeighIn(r.Context(), r.C.Param("tournament"), r.C.Param("entry"), in)
	}))
	group.DELETE("/:tournament/athletes/:entry/weigh-in", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permWeighInManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		return r.Service().ResetWeighIn(r.Context(), r.C.Param("tournament"), r.C.Param("entry"))
	}))
	group.DELETE("/:tournament/athletes/:entry/weigh-in/signature", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permWeighInManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		return r.Service().ClearWeighInSignature(r.Context(), r.C.Param("tournament"), r.C.Param("entry"))
	}))
	group.POST("/:tournament/weigh-in/approve-all", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permWeighInManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		return r.Service().ApproveAllWeighIns(r.Context(), r.C.Param("tournament"))
	}))
	group.POST("/:tournament/weigh-in/approve-category", tournamentBody(a, permWeighInManage, func(r *Request, in struct {
		WeightCategory string `json:"weightCategory"`
	}) (any, error) {
		return r.Service().ApproveWeighInsForCategory(r.Context(), r.C.Param("tournament"), in.WeightCategory)
	}))
	group.POST("/:tournament/refresh-seeds", tournamentBody(a, permDrawManage, func(r *Request, in struct{}) (any, error) {
		if err := r.LeagueService().RefreshTournamentSeeds(r.Context(), r.C.Param("tournament")); err != nil {
			return nil, err
		}
		return r.Service().GetByID(r.Context(), r.C.Param("tournament"))
	}))
	type drawInput struct {
		Type           string `json:"type"`
		WeightCategory string `json:"weightCategory"`
	}
	group.POST("/:tournament/draw", tournamentBody(a, permDrawManage, func(r *Request, in drawInput) (any, error) {
		if err := r.LeagueService().RefreshTournamentSeeds(r.Context(), r.C.Param("tournament")); err != nil {
			return nil, err
		}
		if in.Type == "" {
			t, err := r.Service().GetByID(r.Context(), r.C.Param("tournament"))
			if err != nil {
				return nil, err
			}
			in.Type = t.Settings.Draw.Type
		}
		if in.WeightCategory != "" {
			return r.Service().DrawBracketForCategory(r.Context(), r.C.Param("tournament"), in.WeightCategory, in.Type)
		}
		return r.Service().DrawBracket(r.Context(), r.C.Param("tournament"), in.Type)
	}))
	group.POST("/:tournament/reset-category", tournamentBody(a, permDrawManage, func(r *Request, in struct {
		WeightCategory string `json:"weightCategory"`
	}) (any, error) {
		return r.Service().ResetCategoryBracketAndWeighIns(r.Context(), r.C.Param("tournament"), in.WeightCategory)
	}))
	group.GET("/:tournament/draw-readiness", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsRead, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		t, err := r.Service().GetByID(r.Context(), r.C.Param("tournament"))
		if err != nil {
			return nil, err
		}
		return tournaments.CheckDrawReadiness(t), nil
	}))
	group.POST("/:tournament/numbering/preview", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		day, err := numberingDay(r)
		if err != nil {
			return nil, err
		}
		return r.Service().NumberMatchesForDay(r.Context(), r.C.Param("tournament"), true, day)
	}))
	group.POST("/:tournament/numbering/ai/preview", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		id := r.C.Param("tournament")
		var input struct {
			Courts  map[string][]int                   `json:"courts"`
			Options tournaments.GuidedNumberingOptions `json:"options"`
		}
		if err := r.C.ShouldBindJSON(&input); err != nil || input.Courts == nil {
			return nil, bad("select courts for every playable weight")
		}
		t, err := r.Service().GetByID(r.Context(), id)
		if err != nil {
			return nil, err
		}
		if !tournaments.CheckDrawReadiness(t).Ready {
			return nil, httpError{409, "finish weigh-ins and draws before AI numbering"}
		}
		for _, match := range t.Matches {
			_, selected := input.Courts[match.WeightCategory]
			if selected && match.MovedAt != nil {
				return nil, httpError{409, "AI numbering requires an automatic schedule; manual court positions are present"}
			}
		}
		day, err := numberingDay(r)
		if err != nil {
			return nil, err
		}
		if _, err := r.Service().NumberMatchesWithPlanForDay(r.Context(), id, true, nil, input.Courts, &input.Options, day); err != nil {
			return nil, err
		}
		inventory := map[string]int(nil)
		if input.Options.LimitHogu {
			inventory = input.Options.HoguPairs
		}
		plan, err := suggestNumbering(r.Context(), t, input.Courts, inventory)
		if err != nil {
			return nil, err
		}
		preview, err := r.Service().NumberMatchesWithPlanForDay(r.Context(), id, true, plan.Priority, input.Courts, &input.Options, day)
		if err != nil {
			return nil, err
		}
		return struct {
			*tournaments.Tournament
			Priority        []string                           `json:"priority"`
			SelectedCourts  map[string][]int                   `json:"selectedCourts"`
			SelectedOptions tournaments.GuidedNumberingOptions `json:"selectedOptions"`
			Reason          string                             `json:"reason"`
		}{preview, plan.Priority, input.Courts, input.Options, plan.Reason}, nil
	}))
	group.POST("/:tournament/numbering/ai", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		var input struct {
			Priority []string                           `json:"priority"`
			Courts   map[string][]int                   `json:"courts"`
			Options  tournaments.GuidedNumberingOptions `json:"options"`
		}
		if err := r.C.ShouldBindJSON(&input); err != nil {
			return nil, bad("invalid AI numbering plan")
		}
		if len(input.Priority) == 0 || input.Courts == nil {
			return nil, bad("AI numbering plan is empty")
		}
		day, err := numberingDay(r)
		if err != nil {
			return nil, err
		}
		return r.Service().NumberMatchesWithPlanForDay(r.Context(), r.C.Param("tournament"), false, input.Priority, input.Courts, &input.Options, day)
	}))
	group.POST("/:tournament/numbering", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		day, err := numberingDay(r)
		if err != nil {
			return nil, err
		}
		return r.Service().NumberMatchesForDay(r.Context(), r.C.Param("tournament"), false, day)
	}))
	group.POST("/:tournament/rebalance", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsManage, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		day, err := numberingDay(r)
		if err != nil {
			return nil, err
		}
		if day > 0 {
			return r.Service().RebalanceCourtsForDay(r.Context(), r.C.Param("tournament"), day)
		}
		return r.Service().RebalanceCourts(r.Context(), r.C.Param("tournament"))
	}))
	group.POST("/:tournament/matches/:match/start", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeMatch(permMatchesOperate, r.C.Param("tournament"), r.C.Param("match")); err != nil {
			return nil, err
		}
		return r.Service().StartMatch(r.Context(), r.C.Param("tournament"), r.C.Param("match"))
	}))
	group.POST("/:tournament/matches/:match/result", tournamentBody(a, permMatchesOperate, func(r *Request, in tournaments.MatchResultInput) (any, error) {
		tournamentID := r.C.Param("tournament")
		match, err := r.Service().RecordMatchResult(r.Context(), tournamentID, r.C.Param("match"), in)
		if err != nil {
			return nil, err
		}
		if err = refreshLeagueStandings(r, tournamentID); err != nil {
			return nil, err
		}
		if _, err = r.Tx.Exec(r.Context(), `DELETE FROM match_live_scores WHERE tournament_id=$1 AND match_id=$2`, tournamentID, r.C.Param("match")); err != nil {
			return nil, err
		}
		return match, nil
	}))
	group.PUT("/:tournament/matches/:match/live", tournamentBody(a, permMatchesOperate, a.saveLiveScore))
	group.DELETE("/:tournament/matches/:match/result", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeMatch(permMatchesOverride, r.C.Param("tournament"), r.C.Param("match")); err != nil {
			return nil, err
		}
		tournamentID := r.C.Param("tournament")
		match, err := r.Service().ClearMatchResult(r.Context(), tournamentID, r.C.Param("match"))
		if err != nil {
			return nil, err
		}
		if err = refreshLeagueStandings(r, tournamentID); err != nil {
			return nil, err
		}
		return match, nil
	}))
	group.PUT("/:tournament/matches/:match/number", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.SetMatchNumberInput) (any, error) {
		return r.Service().SetMatchNumber(r.Context(), r.C.Param("tournament"), r.C.Param("match"), in)
	}))
	group.POST("/:tournament/matches/:match/move", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.MoveMatchInput) (any, error) {
		return r.Service().MoveMatch(r.Context(), r.C.Param("tournament"), r.C.Param("match"), in)
	}))
	group.POST("/:tournament/matches/:match/reassign-court", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.ReassignMatchCourtInput) (any, error) {
		return r.Service().ReassignMatchCourt(r.Context(), r.C.Param("tournament"), r.C.Param("match"), in)
	}))
	group.POST("/:tournament/matches/:match/swap-position", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.SwapMatchPositionsInput) (any, error) {
		return r.Service().SwapMatchPositions(r.Context(), r.C.Param("tournament"), r.C.Param("match"), in)
	}))
	group.POST("/:tournament/matches/:match/swap-athlete", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.SwapAthletesInput) (any, error) {
		return r.Service().SwapAthletes(r.Context(), r.C.Param("tournament"), r.C.Param("match"), in)
	}))
	group.POST("/:tournament/matches/:match/place-athlete", tournamentBody(a, permTournamentsManage, func(r *Request, in tournaments.PlaceAthleteInput) (any, error) {
		return r.Service().PlaceAthlete(r.Context(), r.C.Param("tournament"), r.C.Param("match"), in)
	}))
	group.POST("/:tournament/rankings/reset", tournamentBody(a, permTournamentsManage, func(r *Request, in struct {
		WeightCategory string `json:"weightCategory"`
	}) (any, error) {
		return r.Service().ResetRankings(r.Context(), r.C.Param("tournament"), in.WeightCategory)
	}))
	group.GET("/:tournament/access", a.route(true, true, func(r *Request) (any, error) {
		if err := r.authorizeTournament(permTournamentsRead, r.C.Param("tournament")); err != nil {
			return nil, err
		}
		return gin.H{"role": r.Role, "permissions": r.Permissions, "scope": r.Scope}, nil
	}))
	group.GET("/:tournament/sheets/ta", a.route(true, true, func(r *Request) (any, error) {
		id := r.C.Param("tournament")
		if err := r.authorizeTournament(permSheetsTA, id); err != nil {
			return nil, err
		}
		if err := r.authorizeStation("ta"); err != nil {
			return nil, err
		}
		courtText := r.C.Query("court")
		if courtText == "" {
			return nil, bad("court is required")
		}
		court := 0
		if n, e := strconv.Atoi(courtText); e == nil {
			court = n
		} else if len([]rune(courtText)) == 1 {
			court = int([]rune(strings.ToUpper(courtText))[0]-'A') + 1
		}
		if court < 1 || !r.permitsCourt(court) {
			return nil, forbidden()
		}
		t, err := r.Service().GetByID(r.Context(), id)
		if err != nil {
			return nil, err
		}
		matches := []tournaments.Match{}
		for _, m := range t.Matches {
			if m.Court == court {
				matches = append(matches, m)
			}
		}
		return gin.H{"tournamentId": id, "court": courtLabel(court), "matches": matches}, nil
	}))
}
