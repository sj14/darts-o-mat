package store

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/skudra-go/ant"
)

func (store *Store) CreateBoard(ctx context.Context, b *board.Board) error {
	return store.db.Boards.Insert(ctx, b)
}

func (store *Store) ListBoards(ctx context.Context, accountID int64) ([]board.Board, error) {
	return list(ctx, store.db.Boards.Where(ant.Eq(&boardCols.AccountID, accountID)).OrderBy(&boardCols.ID))
}

func (store *Store) GetBoard(ctx context.Context, id int64) (board.Board, error) {
	return one(store.db.Boards.Where(ant.Eq(&boardCols.ID, id)).First(ctx))
}

// DeleteBoard deletes a board of the account, ErrNotFound if the account has no such board.
func (store *Store) DeleteBoard(ctx context.Context, accountID, id int64) error {
	n, err := store.db.Boards.Where(ant.Eq(&boardCols.ID, id),
		ant.Eq(&boardCols.AccountID, accountID)).Delete(ctx)
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrNotFound
	}
	_, err = store.db.BoardTokens.Where(ant.Eq(&boardTokenCols.BoardID, id)).Delete(ctx)
	return err
}

// SetBoardWarnings stores the warnings of the board.
func (store *Store) SetBoardWarnings(ctx context.Context, b board.Board) error {
	_, err := store.db.Boards.Where(ant.Eq(&boardCols.ID, b.ID)).Update(ctx, ant.Set(&boardCols.Warnings, b.Warnings))
	return err
}

// SetBoardToken stores the hash of a board's token, replacing an older one.
func (store *Store) SetBoardToken(ctx context.Context, boardID int64, tokenHash string) error {
	return store.db.Tx(ctx, func(tx *database) error {
		if _, err := tx.BoardTokens.Where(ant.Eq(&boardTokenCols.BoardID, boardID)).Delete(ctx); err != nil {
			return err
		}
		return tx.BoardTokens.Insert(ctx, &board.Token{BoardID: boardID, TokenHash: tokenHash})
	})
}

// HasBoardToken reports whether a token was created for the board.
func (store *Store) HasBoardToken(ctx context.Context, boardID int64) (bool, error) {
	return store.db.BoardTokens.Where(ant.Eq(&boardTokenCols.BoardID, boardID)).Exists(ctx)
}

// GetBoardByToken returns the board a token hash belongs to.
func (store *Store) GetBoardByToken(ctx context.Context, tokenHash string) (board.Board, error) {
	t, err := store.db.BoardTokens.Where(ant.Eq(&boardTokenCols.TokenHash, tokenHash)).First(ctx)
	if err != nil {
		return board.Board{}, notFound(err)
	}
	return store.GetBoard(ctx, t.BoardID)
}
