package store

import (
	"context"
	"strings"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/skudra-go/ant"
)

// AddResults stores the results of a completed game. A result that is stored already stays
// as it is, so storing a game twice (two requests at once) is harmless.
func (store *Store) AddResults(ctx context.Context, results []stats.Result) error {
	f := resultCols
	return insertOnce(ctx, &store.db.Results, results, ant.OnConflict(&f.GameID).And(ant.F(&f.PlayerID)))
}

// ListResults returns the stored results of the players.
func (store *Store) ListResults(ctx context.Context, playerIDs []int64) ([]stats.Result, error) {
	q := store.db.Results.Where(ant.In(&resultCols.PlayerID, playerIDs...)).OrderBy(&resultCols.GameID)
	return readResults(ctx, q)
}

// ListRecentResults returns the stored results of the players in games of the mode and
// discipline, the most recent limit of them per player.
func (store *Store) ListRecentResults(ctx context.Context, playerIDs []int64, mode game.Mode, discipline game.Discipline, limit int) ([]stats.Result, error) {
	if len(playerIDs) == 0 {
		return []stats.Result{}, nil
	}
	// FromRaw takes one argument per placeholder, unlike ant.Raw's slice expansion.
	ids := strings.Repeat("?, ", len(playerIDs)-1) + "?"
	args := make([]any, 0, len(playerIDs)+3)
	for _, id := range playerIDs {
		args = append(args, id)
	}
	args = append(args, mode, discipline, limit)
	q := ant.FromRaw[stats.Result](store.db, `SELECT * FROM (
		SELECT *, ROW_NUMBER() OVER (PARTITION BY player_id ORDER BY game_id DESC) AS n
		FROM game_stats WHERE player_id IN (`+ids+`) AND mode = ? AND discipline = ?
		) ranked WHERE n <= ?`, args...)
	return readResults(ctx, q)
}

// Ant projections read NULL counters as zero. Older games have NULL for
// statistics added after they were played or for times that were never recorded.
func readResults(ctx context.Context, q *ant.Query[stats.Result]) ([]stats.Result, error) {
	f := resultCols
	return ant.Project[stats.Result](q,
		ant.Into(&f.GameID, &f.GameID),
		ant.Into(&f.PlayerID, &f.PlayerID),
		ant.Into(&f.Mode, &f.Mode),
		ant.Into(&f.Discipline, &f.Discipline),
		ant.Into(&f.Won, &f.Won),
		ant.Into(&f.Bots, &f.Bots),
		ant.Into(&f.Legs, &f.Legs),
		ant.Into(&f.Sets, &f.Sets),
		ant.Into(&f.BestLeg, &f.BestLeg),
		ant.Into(&f.GameTime, &f.GameTime),
		ant.Into(&f.LegTime, &f.LegTime),
		ant.Into(&f.TimedLegs, &f.TimedLegs),
		ant.Into(&f.Darts, &f.Darts),
		ant.Into(&f.Points, &f.Points),
		ant.Into(&f.HighestTurn, &f.HighestTurn),
		ant.Into(&f.Checkout, &f.Checkout),
		ant.Into(&f.Turns60, &f.Turns60),
		ant.Into(&f.Turns100, &f.Turns100),
		ant.Into(&f.Turns140, &f.Turns140),
		ant.Into(&f.Turns170, &f.Turns170),
		ant.Into(&f.Turns180, &f.Turns180),
		ant.Into(&f.Hits, &f.Hits),
		ant.Into(&f.Marks, &f.Marks),
	).All(ctx)
}

// ListPositions returns where the cameras saw the player's most recent darts, at most
// limit of them, of games of the discipline; with a mode only those of games of that mode
// (with all modes the discipline is the standard one of each). It finds them through the
// player's games (indexes game_players_player_id and darts_game_id), so it doesn't read
// all darts ever thrown, nor needs an index of its own on the largest table.
func (store *Store) ListPositions(ctx context.Context, playerID int64, mode game.Mode, discipline game.Discipline, limit int64) ([]dartboard.Point, error) {
	query := `SELECT d.x,d.y FROM darts d WHERE d.game_id IN (
		SELECT p.game_id FROM game_players p JOIN games g ON g.id=p.game_id
		WHERE p.player_id = ? AND g.discipline = ?`
	args := []any{playerID, discipline}
	if mode != "" {
		query += " AND g.mode = ?"
		args = append(args, mode)
	}
	query += `) AND d.player_id = ? AND d.x IS NOT NULL AND d.y IS NOT NULL ORDER BY d.id DESC LIMIT ?`
	return ant.Raw[dartboard.Point](store.db, query, append(args, playerID, limit)...).All(ctx)
}

// AddTournamentResults stores the results of a tournament that is over; stored ones stay.
func (store *Store) AddTournamentResults(ctx context.Context, results []stats.TournamentResult) error {
	f := tournamentResultCols
	return insertOnce(ctx, &store.db.TournamentResults, results, ant.OnConflict(&f.TournamentID).And(ant.F(&f.PlayerID)))
}

// ListTournamentResults returns the stored tournament results of the players.
func (store *Store) ListTournamentResults(ctx context.Context, playerIDs []int64) ([]stats.TournamentResult, error) {
	return list(ctx, store.db.TournamentResults.Where(ant.In(&tournamentResultCols.PlayerID, playerIDs...)))
}

// AddQuits stores the games or tournaments players left; one that is stored already stays.
func (store *Store) AddQuits(ctx context.Context, quits []stats.Quit) error {
	f := quitCols
	return insertOnce(ctx, &store.db.Quits, quits, ant.OnConflict(&f.PlayerID).And(ant.F(&f.Tournament)).And(ant.F(&f.TargetID)))
}

// ListQuits returns the games and tournaments the players left.
func (store *Store) ListQuits(ctx context.Context, playerIDs []int64) ([]stats.Quit, error) {
	return list(ctx, store.db.Quits.Where(ant.In(&quitCols.PlayerID, playerIDs...)))
}

func insertOnce[T any](ctx context.Context, table *ant.Table[T], rows []T, conflict *ant.Conflict) error {
	if len(rows) == 0 {
		return nil
	}
	batch := make([]*T, len(rows))
	for i := range rows {
		batch[i] = &rows[i]
	}
	_, err := table.InsertMany(ctx, batch, ant.WithConflict(conflict.DoNothing()))
	return err
}
