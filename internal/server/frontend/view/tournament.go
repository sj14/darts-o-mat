package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func tournamentURL(id int64, suffix string) string {
	return "/tournaments/" + strconv.FormatInt(id, 10) + suffix
}

func formatName(t Texts, f tournament.Format) string {
	if f == tournament.Knockout {
		return t.Knockout()
	}
	return t.RoundRobin()
}

func tournamentLabel(texts Texts, t tournament.Tournament) string {
	return formatName(texts, t.Format) + " · " + modeLabel(texts, t.Settings)
}

func tournamentPlayerName(ctx context.Context, v service.TournamentView, id int64) string {
	for _, p := range v.Players {
		if p.ID == id {
			return displayName(ctx, p)
		}
	}
	return "?"
}

// leftTournament reports whether the player left the running tournament.
func leftTournament(v service.TournamentView, playerID int64) bool {
	p, _ := v.Tournament.Participant(playerID)
	return p.LeftAt != nil
}

// scoreUnit is what the score of a match counts: sets, or legs in games without sets.
func scoreUnit(t Texts, g game.Settings) string {
	if g.Sets > 1 {
		return t.Sets()
	}
	return t.Legs()
}

// signed writes a difference with its sign, e.g. +3.
func signed(n int) string {
	if n > 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
