package view

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/common/i18n"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

// TestBoardFields checks that every field of the drawn board is a dart that can be entered,
// once.
func TestBoardFields(t *testing.T) {
	t.Parallel()
	if len(boardFields) != 82 {
		t.Fatalf("got %d fields, want 82 (20 numbers with 4 fields, bull and bullseye)", len(boardFields))
	}
	type field struct {
		number  uint8
		segment dartboard.Segment
	}
	seen := map[field]bool{}
	for _, f := range boardFields {
		key := field{f.Number, f.Segment}
		if seen[key] {
			t.Errorf("field %d %s appears twice", f.Number, f.Segment)
		}
		seen[key] = true
		if err := (throw.Dart{Number: f.Number, Segment: f.Segment}).Validate(); err != nil {
			t.Errorf("field %d %s isn't a valid dart: %v", f.Number, f.Segment, err)
		}
		if f.Path == "" {
			t.Errorf("field %d %s has no path", f.Number, f.Segment)
		}
	}
}

// TestMissFields checks that the ring around the playing area is a miss beside each number.
func TestMissFields(t *testing.T) {
	t.Parallel()
	if len(missFields) != len(dartboard.Segments) {
		t.Fatalf("got %d miss fields, want one per number", len(missFields))
	}
	for i, f := range missFields {
		d := throw.Dart{Number: f.Number, Segment: f.Segment}
		if f.Segment != dartboard.Miss || f.Number != dartboard.Segments[i] {
			t.Errorf("miss field %d is %d %s, want a miss beside %d", i, f.Number, f.Segment, dartboard.Segments[i])
		}
		if err := d.Validate(); err != nil {
			t.Errorf("miss field %d isn't a valid dart: %v", i, err)
		}
	}
}

func TestFieldVals(t *testing.T) {
	t.Parallel()
	f := boardField{Number: 20, Segment: dartboard.Inner}
	if got, want := fieldVals(f), `{"number":"20","segment":"inner"}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// The board of a game without a winner shows the heatmap of the player who is up, once
// they have a dart with a position; the board of another mode never does.
func TestBoardShowsTheHeatmapOfFreeThrow(t *testing.T) {
	t.Parallel()
	x, y := 2.0, 103.0
	positioned := throw.Dart{ID: 1, PlayerID: 1, Number: 20, Segment: dartboard.Triple, X: &x, Y: &y}
	byHand := throw.Dart{ID: 1, PlayerID: 1, Number: 20, Segment: dartboard.Triple}
	players := []int64{1, 2}
	render := func(v service.GameView) string {
		t.Helper()
		var b bytes.Buffer
		if err := dartboardView(v, progressOf(v), "").Render(context.Background(), &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	freeThrow := func(d throw.Dart) service.GameView {
		t.Helper()
		log := turn.Log{Entries: []throw.Dart{d}, PlayerIDs: players}
		st, err := freethrow.PlayLog(freethrow.Settings{}, players, log)
		if err != nil {
			t.Fatal(err)
		}
		return service.GameView{Game: game.Game{Settings: game.Settings{Mode: game.ModeFreeThrow}}, State: st, Darts: log.Entries}
	}
	const heat = `href="data:image/png;base64,`

	if !strings.Contains(render(freeThrow(positioned)), heat) {
		t.Error("free throw with a positioned dart: no heatmap on the board")
	}
	if strings.Contains(render(freeThrow(byHand)), heat) {
		t.Error("free throw with a dart entered by hand: a heatmap on the board")
	}

	log := turn.Log{Entries: []throw.Dart{positioned}, PlayerIDs: players}
	st, err := x01.PlayLog(x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}, players, log)
	if err != nil {
		t.Fatal(err)
	}
	v := service.GameView{Game: game.Game{Settings: game.Settings{Mode: game.ModeX01}}, State: st, Darts: log.Entries}
	if strings.Contains(render(v), heat) {
		t.Error("X01 with a positioned dart: a heatmap on the board")
	}
}

// A game without a winner that reached the round limit is over: the page says it ended,
// names no winner and shows the round with the limit.
func TestFreeThrowOverAtTheRoundLimit(t *testing.T) {
	t.Parallel()
	g := game.Game{
		Settings:     game.Settings{Mode: game.ModeFreeThrow, Legs: 1, Sets: 1, RoundLimit: game.MinRoundLimit, Rules: &freethrow.Settings{}},
		Participants: []game.Participant{{PlayerID: 1}},
	}
	var darts []throw.Dart
	for i := range game.MinRoundLimit * turn.DartsPerTurn {
		darts = append(darts, throw.Dart{ID: int64(i + 1), PlayerID: 1, Number: 20, Segment: dartboard.Triple})
	}
	st, err := g.Play(darts)
	if err != nil {
		t.Fatal(err)
	}
	v := service.GameView{Game: g, Started: true, State: st, Darts: darts}
	var b bytes.Buffer
	if err := Board(v, "").Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	en := textsOf(i18n.English)
	if page := b.String(); !st.Common().GameOver || !strings.Contains(page, en.GameEnded()) {
		t.Errorf("over %v; the page doesn't say %q", st.Common().GameOver, en.GameEnded())
	}
}
