package game

import (
	"sort"
	"time"
)

// RoleStats counts games and wins for one role.
type RoleStats struct {
	Games int `json:"games"`
	Wins  int `json:"wins"`
}

// Stats is a player's summary computed from their history.
type Stats struct {
	GamesPlayed      int                `json:"games_played"` // as a player, including aborted
	GamesHosted      int                `json:"games_hosted"`
	Finished         int                `json:"finished"`
	Aborted          int                `json:"aborted"`
	Wins             int                `json:"wins"`
	Losses           int                `json:"losses"`
	WinRate          float64            `json:"win_rate"` // wins / finished games as a player, 0..1
	Survived         int                `json:"survived"` // finished games where you were alive at the end
	ByRole           map[Role]RoleStats `json:"by_role"`
	FavoriteRole     Role               `json:"favorite_role,omitempty"`
	CurrentStreak    int                `json:"current_streak"` // consecutive wins up to the latest game
	BestStreak       int                `json:"best_streak"`
	TotalPlaySeconds int                `json:"total_play_seconds"`
	LastPlayedAt     *time.Time         `json:"last_played_at,omitempty"`
	Title            string             `json:"title"`
}

// ComputeStats aggregates history records of one user (any order).
func ComputeStats(uid int64, recs []HistoryRecord) Stats {
	sorted := append([]HistoryRecord(nil), recs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].EndedAt.Before(sorted[j].EndedAt) })
	s := Stats{ByRole: map[Role]RoleStats{}}
	streak := 0
	for _, h := range sorted {
		s.TotalPlaySeconds += h.DurationSeconds
		t := h.EndedAt
		s.LastPlayedAt = &t
		if h.Result == "host" {
			s.GamesHosted++
			continue
		}
		s.GamesPlayed++
		rs := s.ByRole[h.Role]
		rs.Games++
		if h.Status == GameAborted {
			s.Aborted++
			s.ByRole[h.Role] = rs
			continue
		}
		s.Finished++
		if h.Result == "win" {
			s.Wins++
			rs.Wins++
			streak++
			if streak > s.BestStreak {
				s.BestStreak = streak
			}
		} else {
			s.Losses++
			streak = 0
		}
		s.ByRole[h.Role] = rs
		for _, p := range h.Roster {
			if p.UserID == uid && p.Alive {
				s.Survived++
			}
		}
	}
	s.CurrentStreak = streak
	if s.Finished > 0 {
		s.WinRate = float64(s.Wins) / float64(s.Finished)
	}
	best := 0
	for _, role := range []Role{RoleMafia, RoleDoctor, RoleCivilian} {
		if g := s.ByRole[role].Games; g > best {
			best = g
			s.FavoriteRole = role
		}
	}
	s.Title = title(s)
	return s
}

// title is a light-hearted rank for the profile screen.
func title(s Stats) string {
	mafia, doctor, civ := s.ByRole[RoleMafia], s.ByRole[RoleDoctor], s.ByRole[RoleCivilian]
	switch {
	case s.GamesPlayed+s.GamesHosted == 0:
		return "Новичок в городе"
	case s.GamesHosted >= 10 && s.GamesHosted > s.GamesPlayed:
		return "Голос города"
	case mafia.Wins >= 5:
		return "Крёстный отец"
	case doctor.Wins >= 5:
		return "Главврач"
	case s.BestStreak >= 5:
		return "Непобедимый"
	case civ.Wins >= 5:
		return "Гроза мафии"
	case s.Finished >= 10 && s.WinRate < 0.3:
		return "Вечно подозреваемый"
	case s.Finished >= 3:
		return "Завсегдатай"
	}
	return "Новичок в городе"
}
