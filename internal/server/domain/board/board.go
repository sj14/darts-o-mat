package board

import (
	"database/sql/driver"
	"fmt"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/warning"

	"github.com/skudra-go/ant"
)

// Board is a physical dartboard of an account.
type Board struct {
	ID        int64     `json:"id"`
	AccountID int64     `json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `ant:"default=current_timestamp" json:"created_at"`
	// LastUsedAt is when a game was last started on the board, nil if never.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// Warnings are the problems darts-o-cam last reported about the board, as JSON.
	Warnings Warnings `json:"warnings,omitempty"`
}

func (Board) Configure(b *ant.ModelBuilder[Board]) {
	b.Table("boards")
	b.Column(&ant.Fields[Board]().Warnings).Type("VARCHAR").Nullable()
}

// Token lets the board's cameras (darts-o-cam) report darts without a user login.
// Only the SHA-256 hash of the token is stored; a board has at most one.
type Token struct {
	BoardID   int64     `json:"board_id"`
	TokenHash string    `ant:"unique" json:"-"`
	CreatedAt time.Time `ant:"default=current_timestamp" json:"created_at"`
}

func (Token) Configure(b *ant.ModelBuilder[Token]) {
	b.Table("board_tokens")
	b.Key(&ant.Fields[Token]().BoardID).NotGenerated()
}

// Warnings stores the camera's JSON in a nullable text column.
type Warnings warning.List

func (w Warnings) MarshalJSON() ([]byte, error)     { return warning.List(w).MarshalJSON() }
func (w *Warnings) UnmarshalJSON(data []byte) error { return (*warning.List)(w).UnmarshalJSON(data) }

func (w Warnings) Value() (driver.Value, error) {
	if len(w) == 0 {
		return nil, nil
	}
	data, err := w.MarshalJSON()
	return string(data), err
}

func (w *Warnings) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*w = nil
		return nil
	case string:
		return w.UnmarshalJSON([]byte(v))
	case []byte:
		return w.UnmarshalJSON(v)
	default:
		return fmt.Errorf("unexpected board warnings type %T", src)
	}
}
