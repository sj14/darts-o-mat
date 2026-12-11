package tournament

import (
	"errors"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
)

// A game without a winner can't be a tournament.
func TestNoWinnerModeIsNoTournament(t *testing.T) {
	t.Parallel()
	tr := Tournament{
		Format:   Knockout,
		Settings: game.Settings{Mode: game.ModeFreeThrow, Legs: 1, Sets: 1, Rules: &freethrow.Settings{}},
	}
	if err := tr.Validate(); !errors.Is(err, game.ErrNoWinner) {
		t.Errorf("a free throw tournament: %v, want ErrNoWinner", err)
	}
}
