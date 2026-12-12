package controller

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/service"
)

// A new game while the account's player waits in a lobby offers to leave it and create the
// new game with the same settings; the offer's form does both.
func TestCreateGameLeavesFirst(t *testing.T) {
	t.Parallel()
	s := newBotSite(t) // anna waits in a lobby
	form := url.Values{"mode": {"x01"}, "start_score": {"301"}, "out_mode": {"double"}, "legs": {"2"}}

	w := s.do("POST", "/games", form)
	body := w.Body.String()
	leave := `name="leave_game" value="` + strconv.FormatInt(s.gameID, 10) + `"`
	if w.Code != http.StatusBadRequest || !strings.Contains(body, leave) || !strings.Contains(body, `name="start_score" value="301"`) {
		t.Fatalf("creating while in the lobby: %d, want 400 with the offer to leave it and the form's values", w.Code)
	}

	form.Set("leave_game", strconv.FormatInt(s.gameID, 10))
	if w := s.do("POST", "/games", form); w.Code != http.StatusSeeOther {
		t.Fatalf("leave and create: %d %s, want a redirect to the new game", w.Code, w.Body)
	}
	if _, err := s.svc.Game(context.Background(), s.acc, s.gameID); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("the old lobby: %v, want it gone after anna left it", err)
	}
	games, err := s.svc.ListGames(context.Background(), s.acc, 1)
	if err != nil || len(games) != 1 || games[0].Game.Legs != 2 {
		t.Errorf("the new game: %+v, %v; want it with the form's settings", games, err)
	}
}
