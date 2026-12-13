package game

import "math"

// CompositionStat is how a role composition actually played out on this
// server: finished games with that many players, mafia and doctors.
type CompositionStat struct {
	Players   int `json:"players"`
	Mafia     int `json:"mafia_count"`
	Doctors   int `json:"doctor_count"`
	Games     int `json:"games"`
	MafiaWins int `json:"mafia_wins"`
}

type BalanceOption struct {
	Mafia        int      `json:"mafia_count"`
	Doctors      int      `json:"doctor_count"`
	Civilians    int      `json:"civilian_count"`
	Games        int      `json:"games"`
	MafiaWinRate *float64 `json:"mafia_win_rate,omitempty"` // nil until enough games
	Verdict      string   `json:"verdict"`                  // balanced | mafia_favored | town_favored | not_enough_data
	VerdictText  string   `json:"verdict_text"`
	Recommended  bool     `json:"recommended"`
}

type Balance struct {
	Players     int             `json:"players"`
	Recommended BalanceOption   `json:"recommended"`
	Options     []BalanceOption `json:"options"`
	Source      string          `json:"source"` // statistics | heuristic
}

// BalanceMinGames is how many finished games a composition needs before its
// observed win rate is trusted.
const BalanceMinGames = 5

// heuristicMafia is the classic table: 5–6 players: 1, 7–10: 2, 11–12: 3.
func heuristicMafia(n int) int {
	if m := (n + 1) / 4; m > 1 {
		return m
	}
	return 1
}

func heuristicDoctors(n int) int {
	if n >= 11 {
		return 2
	}
	return 1
}

// Recommend suggests the fairest composition for n players: the one whose
// real mafia win rate is closest to 50%, or a classic heuristic while the
// server has too few games.
func Recommend(n int, stats []CompositionStat) Balance {
	byKey := map[[2]int]CompositionStat{}
	for _, s := range stats {
		if s.Players == n {
			byKey[[2]int{s.Mafia, s.Doctors}] = s
		}
	}
	b := Balance{Players: n, Options: []BalanceOption{}, Source: "heuristic"}
	best, bestScore := -1, math.Inf(1)
	for mafia := 1; mafia < n; mafia++ {
		for doctors := 1; doctors <= 2; doctors++ {
			if ValidateComposition(mafia, doctors, n) != nil {
				continue
			}
			s := byKey[[2]int{mafia, doctors}]
			o := BalanceOption{Mafia: mafia, Doctors: doctors, Civilians: n - mafia - doctors, Games: s.Games}
			if s.Games >= BalanceMinGames {
				rate := float64(s.MafiaWins) / float64(s.Games)
				o.MafiaWinRate = &rate
				switch {
				case rate > 0.6:
					o.Verdict, o.VerdictText = "mafia_favored", "Перевес мафии"
				case rate < 0.4:
					o.Verdict, o.VerdictText = "town_favored", "Перевес мирных"
				default:
					o.Verdict, o.VerdictText = "balanced", "Баланс"
				}
				if score := math.Abs(rate - 0.5); score < bestScore {
					best, bestScore = len(b.Options), score
				}
			} else {
				o.Verdict, o.VerdictText = "not_enough_data", "Мало данных"
			}
			b.Options = append(b.Options, o)
		}
	}
	if best >= 0 {
		b.Source = "statistics"
	} else {
		hm, hd := heuristicMafia(n), heuristicDoctors(n)
		for i, o := range b.Options {
			if o.Mafia == hm && o.Doctors == hd {
				best = i
			}
		}
		if best < 0 && len(b.Options) > 0 {
			best = 0
		}
	}
	if best >= 0 {
		b.Options[best].Recommended = true
		b.Recommended = b.Options[best]
	}
	return b
}
