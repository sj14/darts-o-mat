package service

import (
	"context"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
)

func TestTurnLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, carla := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "carla")
	befriend(t, s, anna, ben)
	befriend(t, s, anna, carla)
	offset := time.Duration(0)
	s.now = func() time.Time { return time.Now().Add(offset) }

	g := x01Game(anna.PlayerID)
	g.TurnSeconds = 60
	v, err := createGame(ctx, s, anna, g, []string{"ben", "carla"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	_, _ = acceptGame(ctx, s, ben, id, nil)
	if v, _ = s.Game(ctx, anna, id); v.Game.StartedAt != nil || s.timers[id] != nil {
		t.Fatalf("started with carla's invitation open: %v, timer %v", v.Game.StartedAt, s.timers[id])
	}
	_, _ = acceptGame(ctx, s, carla, id, nil)

	// The clock starts with the game, before the first dart.
	if v, _ = s.Game(ctx, anna, id); v.Game.StartedAt == nil || s.timers[id] == nil {
		t.Fatalf("after everyone accepted: started %v, timer %v; want both", v.Game.StartedAt, s.timers[id])
	}
	s.turnTimer(id) // still in time
	if v, _ = s.Game(ctx, anna, id); len(v.Darts) != 0 {
		t.Fatalf("a turn in time was ended: %d entries", len(v.Darts))
	}

	// Each turn that runs out is skipped; anna's third in a row makes her leave.
	// The skipped turns: anna, ben, carla, anna (2), ben, carla, anna (3).
	for i, want := range []int64{anna.PlayerID, ben.PlayerID, carla.PlayerID, anna.PlayerID, ben.PlayerID, carla.PlayerID} {
		offset += 2 * time.Minute
		s.turnTimer(id)
		v, _ = s.Game(ctx, anna, id)
		last := v.Darts[len(v.Darts)-1]
		if !last.Skip || last.PlayerID != want {
			t.Fatalf("turn %d: last entry %+v, want a skip of player %d", i+1, last, want)
		}
	}
	offset += 2 * time.Minute
	s.turnTimer(id)
	v, _ = s.Game(ctx, ben, id)
	if last := v.Darts[len(v.Darts)-1]; !last.Leave || last.PlayerID != anna.PlayerID || !v.Common().Records[anna.PlayerID].Left {
		t.Fatalf("after the third skip: last entry %+v, want anna leaving", last)
	}
	if cur := v.Common().CurrentPlayerID; cur == nil || *cur != ben.PlayerID {
		t.Fatalf("current player %v, want ben", cur)
	}

	// A dart starts the count again; with two players left the next one to run out ends the game.
	if _, err := s.AddDart(ctx, ben, id, t20); err != nil {
		t.Fatal(err)
	}
	for range 2 { // ben's rest of the turn, carla
		offset += 2 * time.Minute
		s.turnTimer(id)
	}
	for range 3 {
		offset += 2 * time.Minute
		s.turnTimer(id)
	}
	if v, _ = s.Game(ctx, ben, id); !v.Game.Aborted() {
		t.Errorf("game after carla ran out three times with ben: aborted %v, entries %d; want it aborted", v.Game.Aborted(), len(v.Darts))
	}
	if s.timers[id] != nil {
		t.Error("an aborted game still has a timer")
	}
}

// The time the server was down doesn't cost a turn: after a start every turn has its whole
// time again.
func TestTurnLimitAfterRestart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	offset := time.Duration(0)
	s.now = func() time.Time { return time.Now().Add(offset) }
	g := x01Game(anna.PlayerID)
	g.TurnSeconds = 60
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID

	// The server was down for five minutes and starts again.
	offset = 5 * time.Minute
	if err := s.ServerStarted(ctx); err != nil {
		t.Fatal(err)
	}
	started, err := s.store.Started(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ = s.Game(ctx, anna, id); v.TurnDeadline == nil || !v.TurnDeadline.Equal(started.Add(time.Minute)) {
		t.Fatalf("deadline after the start %v, want a minute after it (%v)", v.TurnDeadline, started.Add(time.Minute))
	}
	s.turnTimer(id)
	if v, _ = s.Game(ctx, anna, id); len(v.Darts) != 0 {
		t.Fatalf("the turn ended right after the start: %d entries", len(v.Darts))
	}
	offset += 2 * time.Minute
	s.turnTimer(id)
	if v, _ = s.Game(ctx, anna, id); len(v.Darts) != 1 || !v.Darts[0].Skip {
		t.Errorf("a minute after the start: %+v, want the turn skipped", v.Darts)
	}
}

func TestSkippedTurnsCantBeTakenBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	befriend(t, s, anna, ben)
	offset := time.Duration(0)
	s.now = func() time.Time { return time.Now().Add(offset) }
	g := x01Game(anna.PlayerID)
	g.TurnSeconds = 60
	v, _ := createGame(ctx, s, anna, g, []string{"ben"})
	id := v.Game.ID
	_, _ = acceptGame(ctx, s, ben, id, nil)
	_, _ = s.AddDart(ctx, anna, id, t20)
	offset += 2 * time.Minute
	s.turnTimer(id)
	if v, _ = s.Game(ctx, anna, id); v.MayUndo() || !v.Darts[1].Skip || v.Darts[1].IsDart() {
		t.Errorf("entry after the skipped turn: %+v, may undo %v; want a skip that is no dart and can't be undone", v.Darts[1], v.MayUndo())
	}
	// A client can't enter a skip as a dart.
	d := throw.Dart{Number: 5, Segment: dartboard.Single, Skip: true}
	if v, err := s.AddDart(ctx, ben, id, d); err != nil || !v.Darts[len(v.Darts)-1].IsDart() {
		t.Errorf("dart with the skip flag set: %v, want a normal dart", err)
	}
}

func TestResumeTurnLimits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	befriend(t, s, anna, ben)
	g := x01Game(anna.PlayerID)
	g.TurnSeconds = 60
	v, _ := createGame(ctx, s, anna, g, []string{"ben"})
	id := v.Game.ID
	_, _ = acceptGame(ctx, s, ben, id, nil)
	_, _ = s.AddDart(ctx, anna, id, t20)

	s.timersMu.Lock()
	clear(s.timers) // the server was restarted
	s.timersMu.Unlock()
	if err := s.ResumeTurnLimits(ctx); err != nil {
		t.Fatal(err)
	}
	if s.timers[id] == nil {
		t.Error("no timer after resuming")
	}
}

func TestTurnLimitValidation(t *testing.T) {
	t.Parallel()
	for seconds, ok := range map[int]bool{0: true, game.MinTurnSeconds: true, game.MaxTurnSeconds: true, -1: false, 5: false, game.MaxTurnSeconds + 1: false} {
		s := x01Game(1).Settings.WithDefaults()
		s.TurnSeconds = seconds
		if err := s.Validate(); (err == nil) != ok {
			t.Errorf("%d seconds per turn: got %v, want valid %v", seconds, err, ok)
		}
	}
}

// A game starts when it is ready, however that came about.
func TestGameStart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, cara := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "cara")
	befriend(t, s, cara, ben)
	// A player plays one game at a time: each game is of other players.
	guest, _ := s.CreateGuest(ctx, anna, "Gast")

	alone, _ := createGame(ctx, s, anna, x01Game(guest.ID), nil)
	if alone.Game.StartedAt == nil {
		t.Error("a game of one account isn't started when created")
	}
	open := x01Game(anna.PlayerID)
	open.Seats = 2
	open.Settings.TurnSeconds = 60
	v, _ := createGame(ctx, s, anna, open, nil)
	if v.Game.StartedAt != nil {
		t.Fatal("an open game started with a free seat")
	}
	if v, _ = joinGame(ctx, s, ben, v.Game.ID, nil); v.Game.StartedAt == nil {
		t.Error("an open game didn't start with its last seat")
	}
	// The last invitation open is declined: a player may start it now, it doesn't start by
	// itself.
	v, _ = createGame(ctx, s, cara, x01Game(cara.PlayerID), []string{"ben"})
	if v.Game.StartedAt != nil || v.CanStart {
		t.Fatal("startable with an invitation open")
	}
	if err := s.Decline(ctx, ben, GameLobby(v.Game.ID)); err != nil {
		t.Fatal(err)
	}
	if v, _ = s.Game(ctx, cara, v.Game.ID); v.Game.StartedAt != nil || !v.CanStart {
		t.Errorf("after the invitation was declined: started %v, can start %v; want it waiting for cara to start", v.Game.StartedAt, v.CanStart)
	}
	if err := s.Start(ctx, cara, GameLobby(v.Game.ID)); err != nil {
		t.Fatal(err)
	}
	if v, _ = s.Game(ctx, cara, v.Game.ID); v.Game.StartedAt == nil {
		t.Error("the game didn't start when cara started it")
	}
}

// The time runs out while bulling off and while the darts wait to be pulled out as well:
// nobody who went away holds the game up.
func TestTurnLimitBullOffAndTakeout(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	befriend(t, s, anna, ben)
	offset := time.Duration(0)
	s.now = func() time.Time { return time.Now().Add(offset) }
	keller, err := s.CreateBoard(ctx, anna, "Keller")
	if err != nil {
		t.Fatal(err)
	}

	g := withBoard(x01Game(anna.PlayerID), keller.ID)
	g.TurnSeconds, g.BullOff = 60, true
	v, err := createGame(ctx, s, anna, g, []string{"ben"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	if _, err := acceptGame(ctx, s, ben, id, &keller.ID); err != nil {
		t.Fatal(err)
	}

	// anna doesn't throw her bull-off dart: she is out of it, and ben starts.
	offset += 2 * time.Minute
	s.turnTimer(id)
	v, _ = s.Game(ctx, ben, id)
	if c := v.Common(); c.BullingOff || c.CurrentPlayerID == nil || *c.CurrentPlayerID != ben.PlayerID {
		t.Fatalf("after anna's time ran out while bulling off: bulling off %v, current player %v; want ben to start", c.BullingOff, c.CurrentPlayerID)
	}

	// Nobody pulls ben's darts out: the server does, and anna is up.
	for range 3 {
		if _, err := s.AddDart(ctx, ben, id, t20); err != nil {
			t.Fatal(err)
		}
	}
	if v, _ = s.Game(ctx, ben, id); !v.Common().WaitingForTakeout || v.TurnDeadline == nil {
		t.Fatalf("after ben's turn: waiting %v, deadline %v; want waiting with a deadline", v.Common().WaitingForTakeout, v.TurnDeadline)
	}
	offset += 2 * time.Minute
	s.turnTimer(id)
	v, _ = s.Game(ctx, ben, id)
	if c, last := v.Common(), v.Darts[len(v.Darts)-1]; c.WaitingForTakeout || !last.Takeout || c.CurrentPlayerID == nil || *c.CurrentPlayerID != anna.PlayerID {
		t.Errorf("after the time for the takeout ran out: waiting %v, last entry %+v, current player %v; want a takeout and anna up", c.WaitingForTakeout, last, c.CurrentPlayerID)
	}
}

// A failed turn timer is tried again, at most maxRetries times until the game changes.
func TestRetryTurn(t *testing.T) {
	t.Parallel()
	s := newService(t)
	const gameID = 999 // no game: a timer that fires only logs that
	for i := range maxRetries {
		s.retryTurn(gameID)
		if s.timers[gameID] == nil {
			t.Fatalf("try %d: no timer", i+1)
		}
	}
	s.retryTurn(gameID)
	if s.timers[gameID] != nil {
		t.Errorf("a timer after %d tries, want none", maxRetries)
	}
}

// Who misses their turns in a tournament's match leaves the tournament: the opponent wins
// the match without its game, and the others play on.
func TestTurnLimitInTournament(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, carla := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "carla")
	befriend(t, s, anna, ben)
	befriend(t, s, anna, carla)
	offset := time.Duration(0)
	s.now = func() time.Time { return time.Now().Add(offset) }

	tr := quickTournament(tournament.RoundRobin, anna.PlayerID)
	tr.TurnSeconds = 60
	v, err := createTournament(ctx, s, anna, tr, []string{"ben", "carla"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Tournament.ID
	_, _ = acceptTournament(ctx, s, ben, id, nil)
	v, _ = acceptTournament(ctx, s, carla, id, nil)
	m := v.State.Matches[0]
	acc := map[int64]account.Account{anna.PlayerID: anna, ben.PlayerID: ben, carla.PlayerID: carla}[m.PlayerIDs[0]]
	g, err := s.StartMatch(ctx, acc, id, m.Index)
	if err != nil {
		t.Fatal(err)
	}
	// Both miss their turns; the first player misses the third in a row first.
	for range 2*game.MaxSkips - 1 {
		offset += 2 * time.Minute
		s.turnTimer(g.Game.ID)
	}
	v, _ = s.Tournament(ctx, anna, id)
	if r := v.State.Matches[m.Index].Result; v.Tournament.Aborted() || r == nil || !r.Walkover || r.WinnerID != m.PlayerIDs[1] {
		t.Fatalf("after %d missed turns: aborted %v, match %+v; want the second player to win without the game", game.MaxSkips, v.Tournament.Aborted(), r)
	}
	if !v.Tournament.Left()[m.PlayerIDs[0]] {
		t.Error("the player who missed their turns is still in the tournament")
	}
	if got, _ := s.Stats(ctx, acc, stats.Filter{}); got[0].X01.TournamentsLeft != 0 {
		t.Errorf("missing turns counted as leaving %d tournaments, want 0", got[0].X01.TournamentsLeft)
	}
}
