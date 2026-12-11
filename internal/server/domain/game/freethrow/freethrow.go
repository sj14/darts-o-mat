// Package freethrow is the game mode without a score: the players take turns of three
// darts and nobody wins; it goes on until they leave or the round limit ends it (see package
// turn). It exists for the darts' positions
// (the heatmap of each player), see game.Mode.NoWinner.
package freethrow

import (
	"fmt"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// MinPlayers is how many players have to stay: one may go on alone after the others left.
const MinPlayers = 1

// Settings are the rules of free throw: there are none.
type Settings struct{}

func (s Settings) Validate() error {
	return nil
}

type PlayerState struct {
	PlayerID int64 `json:"player_id"`
	turn.Record
	Stats Stats `json:"stats"`
}

// Stats of a player in one game.
type Stats struct {
	Darts int `json:"darts"`
}

type State struct {
	turn.State
	Players []PlayerState `json:"players"`
	// Turns lists every turn in the order they were thrown; the last one may still be in
	// progress.
	Turns []Turn `json:"turns"`
}

// Turn is one player's turn of up to three darts.
type Turn struct {
	PlayerID int64        `json:"player_id"`
	Round    int          `json:"round"`
	Darts    []throw.Dart `json:"darts"`
	Complete bool         `json:"complete"` // false while the player still throws
}

// Player returns the state of a player of the game.
func (s State) Player(id int64) (PlayerState, bool) {
	for _, p := range s.Players {
		if p.PlayerID == id {
			return p, true
		}
	}
	return PlayerState{}, false
}

// PlayLog replays a game's log of darts and takeouts. Nothing is counted but the darts, and
// nobody wins: at the round limit the game is over without a winner (turn.Turn.OnRoundLimit
// stays nil).
func PlayLog(s Settings, playerIDs []int64, log turn.Log) (State, error) {
	st := State{Turns: []Turn{}}
	for _, id := range playerIDs {
		st.Players = append(st.Players, PlayerState{PlayerID: id})
	}

	log.MinPlayers = MinPlayers
	t := log.Turn(len(st.Players))
	var cur *Turn // the turn being thrown

	err := log.Replay(t, func(i int, d throw.Dart) error {
		if err := d.Validate(); err != nil {
			return fmt.Errorf("dart %d: %w", i+1, err)
		}

		p := &st.Players[t.Player]
		if t.Dart == 0 {
			st.Turns = append(st.Turns, Turn{PlayerID: p.PlayerID, Round: t.Round})
			cur = &st.Turns[len(st.Turns)-1]
		}
		p.Stats.Darts++
		cur.Darts = append(cur.Darts, d)
		t.Advance()
		return nil
	})
	if err != nil {
		return State{}, err
	}

	// Only the turn still being thrown is open, also after a turn was cut short by a
	// skip, by its player leaving or by a takeout.
	for i := range st.Turns {
		st.Turns[i].Complete = i < len(st.Turns)-1 || !t.Throwing()
	}

	for i := range st.Players {
		st.Players[i].Record = t.Records[i]
	}
	st.State = t.State(playerIDs)
	return st, nil
}
