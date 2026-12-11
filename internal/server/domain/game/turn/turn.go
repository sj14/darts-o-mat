// Package turn contains the order of play shared by all game modes: the players
// throw three darts each, one after another.
//
// A game is played over legs. The player who finishes wins the leg at once; whoever
// first wins the agreed number of legs wins the game. Each leg is started by the next
// player in turn.
//
// Optionally the legs are grouped into sets: whoever first wins the agreed number of
// legs wins the set, whoever first wins the agreed number of sets the game. The first
// leg of each set is started by the next player in turn after the one who started the
// previous set; within the set the legs go round from there.
//
// A leg lasts at most a number of rounds (Log.RoundLimit): at the end of the last round
// the player who is ahead wins it (see the modes); while the leaders are level, the leg goes
// on round by round until one of them is ahead at the end of a round. A mode without a
// winner ends the game there.
//
// Optionally the players bull off first: each throws one dart at the bull, the closest
// starts the first leg. Players who are equally close throw again; a player whose time
// for the dart ran out is out of it.
//
// Games played on a board with cameras wait after each turn until the darts were
// pulled out (a takeout), so the next player doesn't start while the darts are
// still in the board.
package turn

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

const DartsPerTurn = 3

var (
	ErrGameOver = errors.New("game is already over")
	// ErrWaitingForTakeout means the turn is over, but the darts haven't been pulled out yet.
	ErrWaitingForTakeout = errors.New("pull out the darts first")
	// ErrWrongThrower means a dart is recorded for another player than the one who is up,
	// e.g. after a correction that changed whose turn it is.
	ErrWrongThrower = errors.New("the dart was thrown by another player than the one who is up")
	// ErrCantLeave means a player can't leave the game: they aren't in it (anymore), or
	// that would leave too few players (Log.MinPlayers).
	ErrCantLeave = errors.New("the player can't leave the game now")
	// ErrTooFewLeft means leaving would leave fewer players in the game than it needs
	// (Log.MinPlayers): it ends instead, which is up to the caller (the service aborts it).
	// It wraps ErrCantLeave.
	ErrTooFewLeft = fmt.Errorf("%w: it would leave too few players", ErrCantLeave)
)

// RoundLimit is how many rounds a leg lasts at most, unless its game sets fewer
// (Log.RoundLimit).
const RoundLimit = 100

// MinPlayers is how many players a game needs to go on after players left it, unless its
// Log says otherwise.
const MinPlayers = 2

// Log is what happened in a game, the input to replay it.
type Log struct {
	// Entries are the darts, takeouts (throw.Dart.Takeout), skipped turns
	// (throw.Dart.Skip) and players leaving (throw.Dart.Leave) in the order they happened.
	Entries []throw.Dart
	// PlayerIDs are the players in throwing order, to tell who a dart or a leaving
	// belongs to (throw.Dart.PlayerID); darts without a PlayerID aren't checked.
	PlayerIDs []int64
	// WaitForTakeout keeps a finished turn until the darts were pulled out.
	WaitForTakeout bool
	// Legs is how many legs win the game, or a set when playing sets; 0 counts as 1.
	Legs int
	// Sets is how many sets win the game; 0 or 1 is a game without sets.
	Sets int
	// BullOff lets the players bull off for who starts (with more than one player).
	BullOff bool
	// BullOffCloser is the index of the player the players found closer when bulling
	// off ended in a tie (e.g. both hit the bull, entered by hand), nil if they didn't
	// decide. It takes the place of throwing again.
	BullOffCloser *int
	// MinPlayers is how many players have to stay for the game to go on when others leave;
	// 0 counts as the package's MinPlayers. A game that anyone may play alone sets 1.
	MinPlayers int
	// RoundLimit is how many rounds a leg lasts at most; 0 counts as the package's
	// RoundLimit.
	RoundLimit int
}

// Turn returns the order of play for the log's settings.
func (l Log) Turn(players int) *Turn {
	t := &Turn{
		Round: 1, Set: 1, Leg: 1,
		Records: make([]Record, players), legDarts: make([]int, players), legs: max(l.Legs, 1), sets: max(l.Sets, 1), waitForTakeout: l.WaitForTakeout,
		minPlayers: cmp.Or(l.MinPlayers, MinPlayers), roundLimit: cmp.Or(l.RoundLimit, RoundLimit),
	}
	if l.BullOff && players > 1 {
		t.bull = newBullOff(players, l.BullOffCloser)
	}
	return t
}

// Replay calls dart for every dart of the log in order, except those thrown to bull
// off, and handles the takeouts in between. A dart while the turn waits for the takeout
// implies it: the darts were pulled out without a takeout in the log, e.g. in a game that
// got a board after darts were typed in by hand (whether a game waits follows the boards
// it has now). A dart typed in while waiting is refused before it is stored
// (ErrWaitingForTakeout). Afterwards t.Throwers tells who threw each entry, and t.Times
// when the game and its finished legs and sets were played.
func (l Log) Replay(t *Turn, dart func(i int, d throw.Dart) error) error {
	t.Throwers = make([]int, len(l.Entries))
	legFrom, setFrom := -1, -1 // the first dart of the current leg and set
	span := func(from, to int) Span {
		return Span{Start: l.Entries[from].CreatedAt, End: l.Entries[to].CreatedAt}
	}
	// endLeg notes the times of the leg (set, leg) that entry i ended, and of its set if
	// that is over too.
	endLeg := func(i, set, leg int) {
		t.Times.Legs = append(t.Times.Legs, LegTime{Set: set, Leg: leg, Span: span(legFrom, i)})
		legFrom = -1
		if t.setWinner != nil || t.over {
			t.Times.Sets = append(t.Times.Sets, span(setFrom, i))
			setFrom = -1
		}
	}
	for i, d := range l.Entries {
		if d.IsDart() {
			if t.Times.Game.Start.IsZero() {
				t.Times.Game.Start = d.CreatedAt
			}
			t.Times.Game.End = d.CreatedAt
		}
		if d.IsDart() && t.Waiting() {
			t.Takeout()
		}
		t.Throwers[i] = t.Player
		switch {
		case d.Leave:
			t.Throwers[i] = -1
			set, leg, legs := t.Set, t.Leg, t.legsWon()
			if err := t.Leave(slices.Index(l.PlayerIDs, d.PlayerID)); err != nil {
				return fmt.Errorf("entry %d: %w", i+1, err)
			}
			if t.legsWon() > legs { // leaving decided the leg, see OnLeave
				endLeg(i, set, leg)
			}
			continue
		case d.Skip:
			t.Throwers[i] = -1
			if len(l.PlayerIDs) > 0 && d.PlayerID != l.PlayerIDs[t.Player] {
				return fmt.Errorf("entry %d: %w", i+1, ErrWrongThrower)
			}
			t.Skip()
			continue
		case d.Takeout:
			// Bull-off darts are pulled out whenever the players like.
			t.Throwers[i] = -1
			if !t.BullingOff() {
				t.Takeout()
			}
			continue
		case t.Over():
			return fmt.Errorf("dart %d: %w", i+1, ErrGameOver)
		case len(l.PlayerIDs) > 0 && d.PlayerID != 0 && d.PlayerID != l.PlayerIDs[t.Player]:
			return fmt.Errorf("dart %d: %w", i+1, ErrWrongThrower)
		case t.BullingOff():
			if err := d.Validate(); err != nil {
				return fmt.Errorf("dart %d: %w", i+1, err)
			}
			t.bullOffNext(t.bull.throw(i, t.Player, d))
			continue
		}
		t.legWinner, t.setWinner = nil, nil
		set, leg := t.Set, t.Leg // the dart may start the next leg
		if legFrom < 0 {
			legFrom = i
		}
		if setFrom < 0 {
			setFrom = i
		}
		if err := dart(i, d); err != nil {
			return err
		}
		if t.legWinner != nil || t.over {
			endLeg(i, set, leg)
		}
	}
	return nil
}

// afterTakeout is what happens when the darts of a finished turn are pulled out.
type afterTakeout uint8

const (
	nothing    afterTakeout = iota // not waiting
	nextPlayer                     // the next player throws
	nextLeg                        // the turn won a leg, the next leg starts
	nextSet                        // the turn won a set, the next set starts
)

type Turn struct {
	Player int // index of the player whose turn it is; the winner once the game is over
	Round  int // of the current leg, starts at 1
	Dart   int // darts already thrown in this turn
	Set    int // starts at 1; always 1 without sets
	Leg    int // in the current set, starts at 1
	// Records are what each player has won so far; the modes embed them in their players.
	Records []Record
	// OnLegStart is called when the next leg starts, so the game mode resets the scores.
	OnLegStart func()
	// OnLeave is called after a player left the game (not while bulling off, nor while a
	// won leg waits for the takeout) and returns the player who wins the leg now, -1 for
	// nobody. Only a mode in which the others' points decide the leg needs it (cricket);
	// in the others nobody wins without a dart of their own.
	OnLeave func() int
	// OnRoundLimit is called at the end of a round once the leg has lasted Log.RoundLimit
	// rounds, and returns the player who wins the leg: the one ahead (see Leader). While the
	// leaders are level it returns -1, and the leg goes on for another round. A mode without
	// a winner leaves it nil: the game is over then, without a winner.
	OnRoundLimit func() int
	// Throwers is the index of the player who threw each log entry, -1 for the others.
	Throwers []int
	// Times is when the game and its finished legs and sets were played (see Replay).
	Times Times

	legs           int   // to win a set (the game without sets)
	sets           int   // to win the game
	legDarts       []int // per player, in the current leg
	starter        int   // the player who began the current leg
	setStarter     int   // the player who began the current set
	waitForTakeout bool
	minPlayers     int // players who have to stay when others leave, see Log.MinPlayers
	roundLimit     int // rounds a leg lasts at most, see Log.RoundLimit
	waiting        afterTakeout
	over           bool
	noWinner       bool     // the game is over without a winner, see OnRoundLimit
	legWinner      *int     // who won a leg with the last dart, while the game goes on
	setWinner      *int     // who won a set with the last dart, while the game goes on
	bull           *bullOff // nil without bulling off
}

// Advance counts a dart thrown; the turn is over after the third dart.
func (t *Turn) Advance() {
	t.count()
	if t.Dart == DartsPerTurn {
		t.endTurn(true)
	}
}

// End counts a dart that ends the turn early, e.g. a bust.
func (t *Turn) End() {
	t.count()
	t.endTurn(true)
}

// Finish counts the dart the current player finished with: they win the leg, see win.
func (t *Turn) Finish() {
	t.FinishFor(t.Player)
}

// FinishFor counts a dart of the current player with which player i wins the leg, see
// win: in cricket's cut-throat the points a dart gives to one opponent can make another
// one the winner.
func (t *Turn) FinishFor(i int) {
	t.count()
	t.win(i, true)
}

// Leader returns the player ahead of all others still in the game, -1 if several are
// level at the top. compare compares two players by their index like cmp.Compare:
// negative when a is ahead of b.
func (t *Turn) Leader(compare func(a, b int) int) int {
	leader, level := -1, false
	for i, r := range t.Records {
		if r.Left {
			continue
		}
		switch {
		case leader < 0:
			leader = i
		case compare(i, leader) < 0:
			leader, level = i, false
		case compare(i, leader) == 0:
			level = true
		}
	}
	if level {
		return -1
	}
	return leader
}

// endTurn ends the turn of the player who is up. After the last turn of a round at the
// round limit or beyond, the player ahead wins the leg (OnRoundLimit), or the game is over
// in a mode without a winner; while the leaders are level the next round is played.
// Otherwise the next player throws: on a board after the takeout (wait), else at once.
func (t *Turn) endTurn(wait bool) {
	if t.Round >= t.roundLimit && t.lastOfRound() {
		if t.OnRoundLimit == nil {
			t.over, t.noWinner = true, true
			return
		}
		if leader := t.OnRoundLimit(); leader >= 0 {
			t.win(leader, false)
			return
		}
	}
	if wait {
		t.pass(nextPlayer)
	} else {
		t.do(nextPlayer)
	}
}

// lastOfRound reports whether the player who is up throws the last turn of the round: the
// next one in turn starts the leg.
func (t *Turn) lastOfRound() bool {
	return t.reaches(t.Player, t.nextActive(t.Player), t.starter)
}

// win lets player i win the leg, the set once they have won enough legs, and the game
// once they have won enough sets. A leg finished with darts counts for the winner's best
// leg (bestLeg), one decided at the round limit doesn't.
func (t *Turn) win(i int, bestLeg bool) {
	r := &t.Records[i]
	if bestLeg && (r.BestLeg == 0 || t.legDarts[i] < r.BestLeg) {
		r.BestLeg = t.legDarts[i]
	}
	r.Legs++
	r.SetLegs++
	winner := i
	t.legWinner, t.setWinner = &winner, nil
	if r.SetLegs < t.legs {
		t.pass(nextLeg)
		return
	}
	r.Sets++
	if r.Sets >= t.sets {
		t.Player = i // the winner, once the game is over
		t.legWinner, t.over = nil, true
		return
	}
	t.setWinner = &winner
	t.pass(nextSet)
}

// legsWon is how many legs the players have won so far, together.
func (t *Turn) legsWon() int {
	n := 0
	for _, r := range t.Records {
		n += r.Legs
	}
	return n
}

// count counts a dart of the current player.
func (t *Turn) count() {
	t.Dart++
	t.legDarts[t.Player]++
}

// pass ends the turn: then comes the next player or leg, or, when waiting for takeouts,
// after the darts were pulled out.
func (t *Turn) pass(next afterTakeout) {
	if t.waitForTakeout {
		t.waiting = next
		return
	}
	t.do(next)
}

func (t *Turn) do(next afterTakeout) {
	switch next {
	case nextPlayer:
		t.Dart = 0
		from := t.Player
		t.Player = t.nextActive(from)
		if t.reaches(from, t.Player, t.starter) {
			t.Round++
		}
	case nextLeg:
		t.Leg++
		t.starter = t.nextActive(t.starter)
		t.startLeg()
	case nextSet:
		t.Set, t.Leg = t.Set+1, 1
		for i := range t.Records {
			t.Records[i].SetLegs = 0
		}
		t.setStarter = t.nextActive(t.setStarter)
		t.starter = t.setStarter
		t.startLeg()
	}
}

// reaches reports whether moving from player from to player to arrives at or passes
// player at, going round: the round is over when the starter is reached. A starter who
// left is passed all the same.
func (t *Turn) reaches(from, to, at int) bool {
	n := len(t.Records)
	for k := (from + 1) % n; ; k = (k + 1) % n {
		if k == at {
			return true
		}
		if k == to {
			return false
		}
	}
}

// nextActive returns the player who throws after player i, skipping those who left.
func (t *Turn) nextActive(i int) int {
	n := len(t.Records)
	for j := 1; j < n; j++ {
		if k := (i + j) % n; !t.Records[k].Left {
			return k
		}
	}
	return i
}

// Leave lets player i leave the game: the others play on without them, and the legs and
// sets they won stay theirs; a starter who left still counts for the order in which the
// legs and sets are started (the next one after them starts). If they were up, their turn is over (the darts they threw
// count); while the turn waits for the takeout, the next step moves on from them; while
// bulling off they are out of it (see bullOff.out). If that makes another player the
// winner of the leg (OnLeave), they win it. It is refused after the game is over
// and when fewer than Log.MinPlayers would be left (ErrTooFewLeft: the game ends then, which
// is up to the caller). This is the one place of the rule: the service tries the leaving
// and aborts the game on ErrTooFewLeft.
func (t *Turn) Leave(i int) error {
	staying := -1 // without i
	for _, r := range t.Records {
		if !r.Left {
			staying++
		}
	}
	switch {
	case i < 0 || i >= len(t.Records) || t.Records[i].Left:
		return fmt.Errorf("%w: not a player of the game", ErrCantLeave)
	case t.over:
		return ErrGameOver
	case staying < t.minPlayers:
		return ErrTooFewLeft
	}
	t.Records[i].Left = true
	if t.BullingOff() {
		t.bullOffNext(t.bull.out(i, t.Player))
		return nil
	}
	if t.OnLeave != nil && !t.legOver() {
		if winner := t.OnLeave(); winner >= 0 {
			t.win(winner, true)
			return nil
		}
	}
	if t.Player == i && !t.Waiting() {
		t.endTurn(false)
	}
	return nil
}

// Skip ends the turn of the player who is up, who took too long: the darts they threw
// count and the next player is up. While bulling off they are out of it (see
// bullOff.out). Nothing happens while the turn waits for the takeout (a takeout ends
// that) and after the game is over.
func (t *Turn) Skip() {
	switch {
	case t.over, t.Waiting():
	case t.BullingOff():
		t.bullOffNext(t.bull.out(t.Player, t.Player))
	default:
		t.endTurn(false)
	}
}

// bullOffNext moves on after a dart or a player out while bulling off: next throws, or starts
// the first leg once it is decided.
func (t *Turn) bullOffNext(next int, decided bool) {
	t.Player = next
	if decided {
		t.starter, t.setStarter = next, next
	}
}

// startLeg starts a leg with t.starter.
func (t *Turn) startLeg() {
	t.Round, t.Dart = 1, 0
	clear(t.legDarts)
	t.Player = t.starter
	if t.OnLegStart != nil {
		t.OnLegStart()
	}
}

// Takeout handles the darts being pulled out: a turn waiting for it, or one with fewer
// than three darts (the others bounced off), passes on.
func (t *Turn) Takeout() {
	switch {
	case t.waiting != nothing:
		next := t.waiting
		t.waiting = nothing
		t.do(next)
	case t.Dart > 0 && !t.over:
		t.endTurn(false)
	}
}

// Waiting reports whether the turn is over but the darts weren't pulled out yet.
func (t *Turn) Waiting() bool {
	return t.waiting != nothing
}

// Throwing reports whether the player who is up is in the middle of their turn: they
// threw darts of it and may throw more. Every other turn is over, also one cut short by a
// skip, by its player leaving or by a takeout after darts bounced off.
func (t *Turn) Throwing() bool {
	return t.Dart > 0 && !t.Waiting() && !t.over
}

// legOver reports whether a won leg waits for the takeout before the next one starts.
func (t *Turn) legOver() bool {
	return t.waiting == nextLeg || t.waiting == nextSet
}

func (t *Turn) Over() bool {
	return t.over
}
