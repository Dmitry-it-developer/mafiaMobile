package game

import (
	"fmt"
	"strings"
)

// Narration is the voice of the host for the current moment of the game.
// It is the same text for everybody (no secrets), so any phone can read it
// aloud with text-to-speech and the company can play without a human host.
func (r *Room) Narration() string {
	g := r.Game
	if g == nil {
		return ""
	}
	pick := func(variants ...string) string {
		return variants[(int(g.ID)+g.Round+len(g.Log))%len(variants)]
	}
	switch g.Phase {
	case PhaseRoleReveal:
		return "Город знакомится со своими ролями. Посмотрите на свою карту и никому её не показывайте."
	case PhaseNight:
		intro := pick(
			"Город засыпает.",
			"Наступает ночь. Город закрывает глаза.",
			"Фонари гаснут, город засыпает.",
		)
		return fmt.Sprintf("Ночь %d. %s Просыпается мафия и выбирает жертву. Доктор выходит на дежурство.", g.Round, intro)
	case PhaseDay:
		return "Город просыпается. " + r.lastNightStory() + " " + pick(
			"Обсуждайте: кто здесь мафия?",
			"Самое время присмотреться к соседям.",
			"У вас есть время, чтобы найти виновных.",
		)
	case PhaseVote:
		return pick(
			"Время решать. Кто сегодня покинет город? Голосуйте.",
			"Обсуждение окончено. Голосуйте за того, кому не доверяете.",
		)
	case PhaseRevote:
		return "Голоса разделились между: " + r.namesOf(g.RevoteCandidates) + ". Повторное голосование только за них."
	case PhaseFinished:
		if g.Winner == SideMafia {
			return "Мафия захватила город. Игра окончена."
		}
		return "Мирные жители очистили город от мафии. Игра окончена."
	case PhaseAborted:
		return "Партия остановлена создателем."
	}
	return ""
}

// lastNightStory retells the last night result without revealing whether
// a doctor saved someone (a tie of mafia votes sounds exactly the same).
func (r *Room) lastNightStory() string {
	g := r.Game
	for i := len(g.Log) - 1; i >= 0; i-- {
		a := g.Log[i]
		if a.Type != "night_result" {
			continue
		}
		if a.EliminatedID == nil {
			variants := []string{
				"Удивительно, но этой ночью все живы.",
				"Ночь прошла тихо: весь город в сборе.",
				"Этой ночью никто не пострадал.",
			}
			return variants[(a.Round+int(g.ID))%len(variants)]
		}
		name := "кто-то"
		if m := r.Member(*a.EliminatedID); m != nil {
			name = m.Name
		}
		variants := []string{
			"Утро выдалось мрачным: %s больше нет с нами.",
			"Этой ночью мафия добралась до игрока %s.",
			"Город недосчитался одного жителя — это %s.",
		}
		return fmt.Sprintf(variants[(a.Round+int(g.ID))%len(variants)], name)
	}
	return ""
}

func (r *Room) namesOf(ids []int64) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if m := r.Member(id); m != nil {
			names = append(names, m.Name)
		}
	}
	return strings.Join(names, ", ")
}
