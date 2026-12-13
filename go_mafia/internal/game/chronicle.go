package game

import (
	"fmt"
	"sort"
	"strings"
)

// Chronicle is the full story of a finished game: what really happened each
// night and day (now that all roles are revealed) and fun awards. It is only
// built after the game is over, so it never leaks secrets during play.
type Chronicle struct {
	Entries []ChronicleEntry `json:"entries"`
	Awards  []Award          `json:"awards"`
}

type ChronicleEntry struct {
	Round        int    `json:"round"`
	Kind         string `json:"kind"` // night | vote | revote | end
	Text         string `json:"text"`
	EliminatedID *int64 `json:"eliminated_id,omitempty"`
}

type Award struct {
	Code   string `json:"code"`
	Title  string `json:"title"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// Chronicle returns nil while the game is running.
func (r *Room) Chronicle() *Chronicle {
	g := r.Game
	if g == nil || g.Status == GameActive {
		return nil
	}
	c := &Chronicle{Entries: []ChronicleEntry{}, Awards: []Award{}}
	name := func(id int64) string {
		if m := r.Member(id); m != nil {
			return m.Name
		}
		return "?"
	}
	who := func(id int64) string {
		if m := r.Member(id); m != nil && m.Role != RoleNone {
			return fmt.Sprintf("%s (%s)", m.Name, strings.ToLower(RoleTitle(m.Role)))
		}
		return name(id)
	}
	role := func(id int64) Role {
		if m := r.Member(id); m != nil {
			return m.Role
		}
		return RoleNone
	}

	votesAgainst := map[int64]int{}
	mafiaHits := map[int64]int{}    // town voters' votes against mafia
	friendlyFire := map[int64]int{} // town voters' votes against town
	traitors := map[int64]int{}     // mafia votes against allies
	saves := map[int64]int{}        // doctor -> successful saves
	var firstBlood *int64

	for _, a := range g.Log {
		d := a.Detail
		switch a.Type {
		case "night_result":
			e := ChronicleEntry{Round: a.Round, Kind: "night", EliminatedID: a.EliminatedID}
			switch {
			case d != nil && d.Saved && d.MafiaChoice != nil:
				var docs []string
				for doc, t := range d.Heals {
					if t == *d.MafiaChoice {
						saves[doc]++
						docs = append(docs, name(doc))
					}
				}
				sort.Strings(docs)
				e.Text = fmt.Sprintf("Ночь %d: мафия пришла за игроком %s, но доктор %s успел(а) спасти.",
					a.Round, name(*d.MafiaChoice), strings.Join(docs, " и "))
			case a.EliminatedID != nil:
				e.Text = fmt.Sprintf("Ночь %d: мафия устранила игрока %s.", a.Round, who(*a.EliminatedID))
				if firstBlood == nil {
					firstBlood = a.EliminatedID
				}
			case d != nil && len(d.MafiaTargets) > 0:
				e.Text = fmt.Sprintf("Ночь %d: мафия не договорилась о жертве — все живы.", a.Round)
			default:
				e.Text = fmt.Sprintf("Ночь %d: мафия так никого и не выбрала.", a.Round)
			}
			c.Entries = append(c.Entries, e)
		case "vote_result", "revote":
			// A tie is followed by a revote: count only the final round of
			// the day, so nobody gets two votes per day in the awards.
			if d != nil && a.Type == "vote_result" {
				for voter, t := range d.Votes {
					votesAgainst[t]++
					vr, tr := role(voter), role(t)
					switch {
					case vr == RoleMafia && tr == RoleMafia:
						traitors[voter]++
					case vr != RoleMafia && tr == RoleMafia:
						mafiaHits[voter]++
					case vr != RoleMafia:
						friendlyFire[voter]++
					}
				}
			}
			e := ChronicleEntry{Round: a.Round, Kind: "vote", EliminatedID: a.EliminatedID}
			switch {
			case a.Type == "revote":
				e.Kind = "revote"
				names := make([]string, 0, len(a.Candidates))
				for _, id := range a.Candidates {
					names = append(names, name(id))
				}
				e.Text = fmt.Sprintf("День %d: голоса разделились между %s — переголосование.", a.Round, strings.Join(names, ", "))
			case a.EliminatedID != nil:
				var voters []string
				if d != nil {
					for v, t := range d.Votes {
						if t == *a.EliminatedID {
							voters = append(voters, name(v))
						}
					}
				}
				sort.Strings(voters)
				e.Text = fmt.Sprintf("День %d: город изгнал игрока %s. Голосовали: %s.", a.Round, who(*a.EliminatedID), strings.Join(voters, ", "))
			default:
				e.Text = fmt.Sprintf("День %d: город так и не решил, кого изгнать.", a.Round)
			}
			c.Entries = append(c.Entries, e)
		case "game_over":
			text := fmt.Sprintf("Мирные жители победили за %d раунд(а).", a.Round)
			if a.Winner == SideMafia {
				var mafia []string
				for _, p := range r.Players() {
					if p.Role == RoleMafia {
						mafia = append(mafia, p.Name)
					}
				}
				text = fmt.Sprintf("Мафия захватила город за %d раунд(а). Мафия: %s.", a.Round, strings.Join(mafia, ", "))
			}
			c.Entries = append(c.Entries, ChronicleEntry{Round: a.Round, Kind: "end", Text: text})
		case "game_aborted":
			c.Entries = append(c.Entries, ChronicleEntry{Round: a.Round, Kind: "end", Text: a.Text})
		}
	}

	award := func(code, title string, id int64, reason string) {
		c.Awards = append(c.Awards, Award{Code: code, Title: title, UserID: id, Name: name(id), Reason: reason})
	}
	if id, n := top(mafiaHits); n >= 2 {
		award("sherlock", "Шерлок", id, fmt.Sprintf("%d голос(а) против мафии — чутьё не подвело", n))
	}
	if id, n := top(saves); n >= 1 {
		award("guardian_angel", "Ангел-хранитель", id, fmt.Sprintf("Спас(ла) жизнь %d раз(а) прямо из-под носа мафии", n))
	}
	for _, p := range r.Players() {
		if p.Role == RoleMafia && p.Alive && votesAgainst[p.UserID] == 0 && g.Status == GameFinished {
			award("shadow", "Тень", p.UserID, "Мафия, против которой за всю игру не подали ни одного голоса")
			break
		}
	}
	if id, n := top(votesAgainst); n >= 3 {
		award("lightning_rod", "Громоотвод", id, fmt.Sprintf("Собрал(а) %d голос(а) против — город явно что-то чувствовал", n))
	}
	if id, n := top(friendlyFire); n >= 2 {
		award("friendly_fire", "Огонь по своим", id, fmt.Sprintf("%d раз(а) голосовал(а) против мирных", n))
	}
	if id, n := top(traitors); n >= 1 {
		award("family_traitor", "Предатель семьи", id, "Мафия, голосовавшая против своих ради алиби")
	}
	if firstBlood != nil {
		award("first_blood", "Первая кровь", *firstBlood, "Первая жертва мафии — кто-то же должен был")
	}
	return c
}

// top returns the key with the maximum value (lowest id on ties).
func top(m map[int64]int) (int64, int) {
	var best int64
	n := 0
	for id, v := range m {
		if v > n || (v == n && v > 0 && id < best) {
			best, n = id, v
		}
	}
	return best, n
}
