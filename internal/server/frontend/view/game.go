package view

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
	"github.com/sj14/htmlements/svg"
)

func Game(user string, v service.GameView, errMsg string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		// The server pushes the board whenever the game changes (darts from the cameras or
		// other devices, answered invitations); the board element swaps itself on "board".
		// After a lost connection connection.js fetches the board again (data-refresh).
		return pageLayout(ctx, modeLabel(T(ctx), v.Game.Settings), user, h.Div{
			Data: h.Data{"refresh": "#board"},
			Ext: m.Attrs(
				htmx.Attrs{Ext: "sse"},
				htmx.SSE{Connect: gameURL(v.Game.ID, "/events")},
			),
		}.With(
			Board(v, errMsg),
		))
	})
}

// Board is the part of the game page that htmx replaces after every dart.
// Until the game starts, it shows the lobby instead.
func Board(v service.GameView, errMsg string) m.Component {
	if !v.Started && !v.Game.Aborted() {
		return lobby(v, errMsg)
	} else {
		return scores(v, errMsg, nil, false)
	}
}

// BoardEditing is the board with the keypad correcting an earlier dart.
func BoardEditing(v service.GameView, errMsg string, dart throw.Dart) m.Component {
	return scores(v, errMsg, &dart, false)
}

// BoardAdding is the board with the keypad to enter a dart the cameras missed.
func BoardAdding(v service.GameView, errMsg string) m.Component {
	return scores(v, errMsg, nil, true)
}

// gameTitle is the heading of the game with what belongs to it right now: the board, the
// way out, the round, set and leg, and with chooseInput the switch between the board and
// the keypad (keypad: the one shown). On the game page it is the head of the left column
// rather than a bar across the page: that column has room in height, while the board
// beside it takes all of the right side, from the top.
func gameTitle(v service.GameView, p *progress, chooseInput, keypad bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var trainingHint m.Component = m.Fragment()
		if rules, ok := v.Game.Rules.(*segmenttraining.Settings); ok && p == nil {
			trainingHint = h.P{Class: "mt-1 text-sm text-white/60", Text: trainingDetails(t, rules)}
		}
		var goalText m.Component = m.Fragment()
		if goal := modeGoal(t, v.Game.Settings); goal != "" {
			goalText = h.P{
				Class: "font-display text-xl font-semibold uppercase tracking-wider text-white/50 sm:text-2xl lg:text-xl",
				Text:  goal,
			}
		}
		// Who can still throw changes the board in a menu; for anyone else the board is
		// only shown while it is played on, not in a game that is over.
		var boardInfo m.Component = m.Fragment()
		if p != nil && p.running() && v.CanThrow && len(v.Boards) > 0 {
			boardInfo = boardMenu(t, v)
		} else if name := sharedBoardName(v); name != "" && (p == nil || p.running()) {
			boardInfo = h.Span{Class: "rounded-full bg-white/10 px-3 py-1"}.With(
				h.Text("📷 "),
				h.Text(name),
			)
		}
		var leave m.Component = m.Fragment()
		if p != nil && v.CanThrow && p.running() {
			leave = leaveButton(t, v)
		}
		var roundInfo m.Component = m.Fragment()
		if p != nil && p.BullingOff && p.running() {
			roundInfo = h.Span{
				Class: "rounded-full bg-board-red/25 px-3 py-1 font-display text-base font-semibold uppercase tracking-wider text-red-300",
				Text:  t.BullOff(),
			}
		} else if p != nil && p.running() {
			roundInfo = m.Fragment(
				h.Span{
					Class: "rounded-full bg-white/10 px-3 py-1 font-display text-base font-semibold uppercase tracking-wider",
					Text:  roundLabel(t, p.Round, gameRoundLimit(v.Game)),
				},
				m.If(v.Game.Sets > 1, h.Span{
					Class: "rounded-full bg-sky-400/20 px-3 py-1 font-display text-base font-semibold uppercase tracking-wider text-sky-300",
					Text:  t.SetN(p.Set),
				}),
				m.If(v.Game.Legs > 1, h.Span{
					Class: "rounded-full bg-amber-400/20 px-3 py-1 font-display text-base font-semibold uppercase tracking-wider text-amber-300",
					Text:  t.LegN(p.Leg),
				}),
			)
		}
		var tournamentLink m.Component = m.Fragment()
		if v.Game.TournamentID != nil {
			tournamentLink = h.A{
				Href:  tournamentURL(*v.Game.TournamentID, ""),
				Class: "rounded-full bg-amber-400/20 px-3 py-1 font-semibold text-amber-300 hover:bg-amber-400/30",
			}.With(
				h.Text("🏆 "),
				h.Text(t.ToTournament()),
			)
		}
		return h.Div{Class: "mb-3 flex flex-col gap-3"}.With(
			h.Div{}.With(
				h.H1{
					Class: "font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream sm:text-5xl lg:text-4xl xl:text-5xl",
					Text:  modeName(t, v.Game.Settings),
				},
				trainingHint,
				goalText,
			),
			h.Div{Class: "flex flex-wrap items-center gap-2 text-sm text-white/60"}.With(
				boardInfo,
				leave,
				roundInfo,
				tournamentLink,
				m.If(chooseInput, inputToggle(v, keypad)),
			),
		)
	})
}

// boardMenu is the board the viewer's players throw on, with a menu to change it or to take
// them off it, e.g. when it broke: then the keypad takes over, as if they had played
// without a board from the start. A <details> opens it without JavaScript; choosing swaps
// the page's board, which closes it.
func boardMenu(t Texts, v service.GameView) m.Component {
	current, name, on := myBoard(v)
	var summary m.Component
	if on {
		summary = m.Fragment(
			h.Text("📷 "),
			h.Text(name),
		)
	} else {
		summary = m.Fragment(
			h.Text("📷 "),
			h.Text(t.NoBoard()),
		)
	}
	var choices []m.Component
	for _, b := range v.Boards {
		var confirm string
		if b.InUse {
			confirm = t.BoardInUseConfirm()
		}
		selected := on && b.ID == current
		choices = append(choices, h.Button{
			Type:     h.ButtonButton,
			Class:    "flex flex-col rounded-lg px-3 py-2 text-left hover:bg-white/10 disabled:cursor-default disabled:opacity-60 disabled:hover:bg-transparent",
			Title:    t.PlayOnBoard(),
			Disabled: selected,
			Ext:      htmx.Attrs{Post: gameURL(v.Game.ID, "/board"), Vals: boardVals(b.ID), Target: "#board", Swap: htmx.OuterHTML, Confirm: confirm},
		}.With(
			h.Span{Class: "font-semibold"}.With(
				h.Text("📷 "),
				h.Text(b.Name),
				m.If(selected, h.Text("✓")),
			),
			m.If(b.InUse, h.Span{Class: "text-xs text-white/50", Text: t.BoardInUse()}),
		),
		)
	}
	return h.Details{Class: "relative"}.With(
		h.Summary{
			Class: "cursor-pointer list-none rounded-full border border-white/20 bg-white/10 px-3 py-1 hover:bg-white/15 [&::-webkit-details-marker]:hidden",
			Title: t.Board(),
		}.With(
			summary,
			h.Span{Class: "text-white/40", Text: "▾"},
		),
		h.Div{
			Class: "absolute left-0 z-20 mt-1 flex min-w-56 flex-col rounded-xl border border-white/15 bg-pub-900 p-1 shadow-xl shadow-black/40",
		}.With(
			m.Fragment(choices...),
			m.If(on, h.Button{
				Type:  h.ButtonButton,
				Class: "rounded-lg border-t border-white/10 px-3 py-2 text-left text-red-300 hover:bg-board-red/20",
				Ext: htmx.Attrs{
					Post:    gameURL(v.Game.ID, "/board"),
					Vals:    `{"board_id": ""}`,
					Target:  "#board",
					Swap:    htmx.OuterHTML,
					Confirm: t.RemoveBoardConfirm(),
				},
				Text: t.RemoveBoard(),
			}),
		),
	)
}

// QuickMatchCheck asks after the delay whether an older waiting quick match fits by now
// (POST /games/{id}/quick): the page goes there if the player was moved, else the answer
// is this again with the delay until the next one will fit, or nothing if none will.
func QuickMatchCheck(gameID int64, after time.Duration) m.Component {
	return h.Div{
		Ext: htmx.Attrs{
			Post:    gameURL(gameID, "/quick"),
			Trigger: "load delay:" + strconv.Itoa(int(after.Seconds())) + "s",
			Swap:    htmx.OuterHTML,
		},
	}
}

// lobby turns into the board once the game starts, pushed by the server.
func lobby(v service.GameView, errMsg string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var quickCheck m.Component = m.Fragment()
		if service.IsQuickMatch(v.Game) && v.CanThrow {
			quickCheck = m.Fragment(
				notice(t.QuickMatchWaiting()),
				QuickMatchCheck(v.Game.ID, 0),
			)
		}
		var leave m.Component = m.Fragment()
		if !v.Invited {
			leave = h.Div{Class: "mt-4"}.With(leaveButton(t, v))
		}
		return h.Div{
			ID:   "board",
			Data: h.Data{"sound": soundKind(v), "sound-id": soundID(v)},
			Ext: m.Attrs(
				htmx.Attrs{Swap: htmx.OuterHTML},
				htmx.SSE{Swap: "board"},
			),
		}.With(
			gameTitle(v, nil, false, false),
			errorAlert(errMsg),
			quickCheck,
			lobbyPanel(ctx, gameLobby(t, v)),
			leave,
		)
	})
}

// leaveButton lets the viewer leave the game with all their players, after asking. In a
// game of one account alone that is what ending it means, and it says so. It is a form of
// its own: afterwards the page shows the game, or the start page from the lobby.
func leaveButton(t Texts, v service.GameView) m.Component {
	label, confirm := leaveTexts(t, v)
	return h.Form{Method: h.MethodPost, Action: gameURL(v.Game.ID, "/leave"), Data: h.Data{"confirm": confirm}}.With(
		h.Button{
			Type:  h.ButtonSubmit,
			Class: "rounded-full border border-board-red/50 px-3 py-1 text-sm font-semibold text-red-300 transition hover:bg-board-red/20",
			Text:  label,
		},
	)
}

// afterGame links on from a finished game to its tournament, or to its rematch, or starts
// one (no "new game" button here; the logo in the header leads home). The links are big
// buttons with an icon, in the colors of the card they sit on.
func afterGame(t Texts, v service.GameView, colors string) m.Component {
	if v.Game.TournamentID != nil {
		return h.A{Href: tournamentURL(*v.Game.TournamentID, ""), Class: h.Classes(btnBase, btnLarge, "mt-4 shadow-lg", colors)}.With(
			buttonIcon(trophyIcon),
			h.Span{Text: t.ToTournament()},
		)
	} else if v.RematchID != 0 {
		return h.A{Href: gameURL(v.RematchID, ""), Class: h.Classes(btnBase, btnLarge, "mt-4 shadow-lg", colors)}.With(
			buttonIcon(rematchIcon),
			h.Span{Text: t.ToRematch()},
		)
	} else if v.CanRematch() {
		return h.Form{Method: h.MethodPost, Action: gameURL(v.Game.ID, "/rematch")}.With(
			h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnBase, btnLarge, "mt-4 shadow-lg", colors)}.With(
				buttonIcon(rematchIcon),
				h.Span{Text: t.Rematch()},
			),
		)
	}
	return m.Fragment()
}

// Outlines of the icons of the after-game buttons (24×24, stroked).
const (
	trophyIcon  = "M16.5 18.75h-9m9 0a3 3 0 0 1 3 3h-15a3 3 0 0 1 3-3m9 0v-3.375c0-.621-.503-1.125-1.125-1.125h-.871M7.5 18.75v-3.375c0-.621.504-1.125 1.125-1.125h.872m5.007 0H9.497m5.007 0a7.454 7.454 0 0 1-.982-3.172M9.497 14.25a7.454 7.454 0 0 0 .981-3.172M5.25 4.236c-.982.143-1.954.317-2.916.52A6.003 6.003 0 0 0 7.73 9.728M5.25 4.236V4.5c0 2.108.966 3.99 2.48 5.228M5.25 4.236V2.721C7.456 2.41 9.71 2.25 12 2.25c2.291 0 4.545.16 6.75.47v1.516M7.73 9.728a6.726 6.726 0 0 0 2.748 1.35m8.272-6.842V4.5c0 2.108-.966 3.99-2.48 5.228m2.48-5.492a46.32 46.32 0 0 1 2.916.52 6.003 6.003 0 0 1-5.395 4.972m0 0a6.726 6.726 0 0 1-2.749 1.35m0 0a6.772 6.772 0 0 1-3.044 0"
	rematchIcon = "M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0 3.181 3.183a8.25 8.25 0 0 0 13.803-3.7M4.031 9.865a8.25 8.25 0 0 1 13.803-3.7l3.181 3.182m0-4.991v4.99"
)

// buttonIcon draws an icon outline before a button's label, a bit larger than the text
// and in its color; it keeps its size when a long label fills the button.
func buttonIcon(path string) m.Component {
	return svg.SVG{
		Xmlns:          "http://www.w3.org/2000/svg",
		ViewBox:        "0 0 24 24",
		Class:          "size-[1.25em] shrink-0",
		Fill:           "none",
		Stroke:         "currentColor",
		StrokeWidth:    "2",
		StrokeLinecap:  "round",
		StrokeLinejoin: "round",
		Aria:           &h.Aria{Hidden: "true"},
	}.With(
		svg.Path{D: path},
	)
}

func scores(v service.GameView, errMsg string, editing *throw.Dart, adding bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		p := progressOf(v)
		keypad := keypadShown(ctx, v, p, editing, adding)
		// hx-sync drops a request from anything inside (keypad, board, undo, …) while another
		// one is running, so a double tap or a tap on a dart and on undo together don't both count.
		var warnings []m.Component
		if p.running() {
			for _, b := range v.CameraWarnings {
				for _, w := range b.Warnings {
					warnings = append(warnings, h.Div{
						Class: "mb-4 rounded-2xl border border-amber-400/40 bg-amber-950 px-4 py-3 text-amber-200",
						Role:  "alert",
						Text:  warningText(t, b.Name, w),
					})
				}
			}
		}
		var finished m.Component = m.Fragment()
		if p.GameOver {
			// A game without a winner (game.Mode.NoWinner) is over at the round limit.
			var outcome m.Component
			if p.WinnerID != nil {
				outcome = h.Text(t.WinsGame(playerName(ctx, v, *p.WinnerID)))
			} else {
				outcome = h.Text(t.GameEnded())
			}
			var duration m.Component = m.Fragment()
			if d := p.Times.Game.Duration(); d > 0 {
				duration = h.Div{Class: "mt-1 font-semibold tabular-nums", Text: t.Duration(clock(d))}
			}
			finished = h.Div{
				Class: "relative mb-6 overflow-hidden rounded-3xl bg-gradient-to-br from-amber-300 via-amber-400 to-orange-500 p-6 text-pub-950 shadow-2xl shadow-amber-500/30 animate-dart-in",
				Role:  "status",
			}.With(
				h.Div{Class: "font-display text-5xl font-extrabold uppercase sm:text-6xl"}.With(outcome),
				duration,
				afterGame(t, v, "bg-pub-950 text-amber-300 hover:bg-pub-800"),
			)
		}
		var aborted m.Component = m.Fragment()
		if p.Aborted {
			aborted = h.Div{Class: "mb-6 rounded-3xl border border-white/10 bg-pub-800 p-6", Role: "status"}.With(
				h.Div{Class: "font-display text-4xl font-extrabold uppercase text-white/80", Text: abortedText(t, v.Game)},
				afterGame(t, v, "bg-white/10 hover:bg-white/20"),
			)
		}
		var ratings m.Component = m.Fragment()
		if rateable := v.Rateable(); len(rateable) > 0 {
			ratings = ratePlayers(ctx, v, rateable)
		}
		// Desktop: the players (the current one with the darts of the visit, below them the
		// bull-off and a correction) beside the board or the keypad, so a turn needs no
		// scrolling; history and statistics follow below. Narrow screens stack them.
		var players []m.Component
		for i, l := range playerLines(t, v, p) {
			var card m.Component
			if i == 0 && (p.isCurrent(l.ID) || p.isWinner(l.ID)) {
				card = m.Fragment(
					playerCard(ctx, v, p, l, keypad),
					turnControls(ctx, v, p),
				)
			} else {
				card = playerRow(ctx, v, p, l, i == 1 && p.CurrentPlayerID != nil)
			}
			players = append(players, card)
		}
		var controls m.Component
		if keypad {
			controls = keypadPanel(v, p, editing, adding)
		} else {
			controls = dartboardView(v, p, boardAction(v, p, editing))
		}
		return h.Div{
			ID:   "board",
			Data: h.Data{"sound": soundKind(v), "sound-id": soundID(v)},
			Ext: m.Attrs(
				htmx.Attrs{Swap: htmx.OuterHTML, Sync: "this:drop"},
				htmx.SSE{Swap: "board"},
			),
		}.With(
			errorAlert(errMsg),
			m.If(v.HasLeft, h.Div{
				Class: "mb-4 rounded-2xl border border-white/15 bg-pub-800 px-4 py-3 text-white/70",
				Role:  "status",
				Text:  t.YouLeft(),
			}),
			m.Fragment(warnings...),
			finished,
			aborted,
			ratings,
			celebration(ctx, v, p),
			h.Div{Class: "grid items-start gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] lg:gap-6"}.With(
				h.Div{Class: "flex flex-col gap-2"}.With(
					gameTitle(v, &p, mayChooseInput(v, p, editing, adding), keypad),
					m.Fragment(players...),
					inputPanel(v, p, editing, keypad),
				),
				h.Div{Class: "relative"}.With(
					controls,
					visitScoreView(t, v, p),
				),
			),
			gameHistory(ctx, v),
			gameStats(ctx, v),
		)
	})
}

// inputPanel is what goes with entering darts below the players: the dart being corrected,
// or the bull-off. The keys are on the board or the keypad beside it (keypadPanel).
func inputPanel(v service.GameView, p progress, editing *throw.Dart, keypad bool) m.Component {
	if correcting(v, editing) {
		return editPanel(v, *editing)
	} else if p.BullingOff && p.running() {
		return bullOffPanel(v, p, keypad)
	}
	return m.Fragment()
}

// keypadPanel is the keypad in place of the board (keypadShown): to correct a dart, the
// buttons of the bull-off, or the input of the next dart.
func keypadPanel(v service.GameView, p progress, editing *throw.Dart, adding bool) m.Component {
	if correcting(v, editing) {
		return keypad(v, dartEditURL(v, *editing))
	} else {
		var keys m.Component
		if p.BullingOff {
			keys = bullOffKeys(v)
		} else {
			keys = dartInput(v, gameURL(v.Game.ID, "/darts"))
		}
		return m.Fragment(
			m.If(adding && !handEntry(v, p), hideKeypadButton(v)),
			botLock(v, p, keys),
		)
	}
}

// inputToggle switches between the board and the keypad on this device (a cookie, see
// controller.chooseInput), as a chip in the heading, so the board keeps all of the right
// side. It is a form of its own: the page loads again, so its live updates come with the
// new choice too.
func inputToggle(v service.GameView, keypad bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var toggle m.Component
		if keypad {
			toggle = h.Button{Type: h.ButtonSubmit, Name: "input", Value: new("board"), Class: inputToggleClass}.With(
				h.Text("◎ "),
				h.Text(t.ShowDartboard()),
			)
		} else {
			toggle = h.Button{Type: h.ButtonSubmit, Name: "input", Value: new("keypad"), Class: inputToggleClass}.With(
				h.Text("⌨ "),
				h.Text(t.ShowKeypad()),
			)
		}
		return h.Form{Method: h.MethodPost, Action: gameURL(v.Game.ID, "/input")}.With(toggle)
	})
}

// botLock shows the input of darts locked while a bot is up, so the page keeps its layout
// (see handEntry) but nobody enters the bot's darts: the server throws them.
func botLock(v service.GameView, p progress, content m.Component) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		if botUp(v, p) {
			return h.Fieldset{Disabled: true, Class: "opacity-40", Title: t.BotThrows()}.With(
				h.Legend{Class: "sr-only", Text: t.BotThrows()},
				content,
			)
		} else {
			return content
		}
	})
}

// dartTiles shows the three darts of the visit, with the way to finish where darts are
// still to come. The next free place is a button for a dart the cameras missed.
func dartTiles(v service.GameView, p progress, keypad bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		thrown, suggestion := turnDarts(v, p), checkoutSuggestion(v, p)
		addable := mayAddDart(v, p) && !keypad && !p.WaitingForTakeout
		waiting := p.running() && !p.WaitingForTakeout && p.CurrentPlayerID != nil
		var tiles []m.Component
		for i := range turn.DartsPerTurn {
			next := waiting && i == len(thrown)
			var tile m.Component
			if i < len(thrown) {
				tile = dartTile(t, v, thrown[i])
			} else if j := i - len(thrown); j < len(suggestion) {
				// The way to finish, like Autodarts shows it.
				tile = freeSlot(t, v, addable && j == 0, next, freeSlotClasses(next, true), t.CheckoutSuggestion(), m.Fragment(
					fitText(dartLabel(t, suggestion[j]), "1.75rem"),
					m.If(j == 0, h.Span{Class: "text-[0.6rem] font-semibold uppercase tracking-widest text-amber-300/60", Text: t.Checkout()}),
				))
			} else {
				tile = freeSlot(t, v, addable && j == 0, next, freeSlotClasses(next, false), "", h.Text(strconv.Itoa(i+1)))
			}
			tiles = append(tiles, tile)
		}
		return h.Div{Class: "grid grid-cols-3 gap-2"}.With(tiles...)
	})
}

// turnControls are below the current player's card: what to do when the darts are to be
// pulled out.
func turnControls(ctx context.Context, v service.GameView, p progress) m.Component {
	t := T(ctx)
	var takeout m.Component = m.Fragment()
	if p.WaitingForTakeout {
		var label m.Component
		if p.SetOver {
			label = h.Span{Class: "block text-white/70", Text: t.ThenSet(p.Set + 1)}
		} else if p.LegOver {
			label = h.Span{Class: "block text-white/70", Text: t.ThenLeg(p.Leg + 1)}
		} else {
			label = h.Span{Class: "block text-white/70", Text: t.ThenPlayer(nextPlayerName(ctx, v, p))}
		}
		takeout = h.Div{
			Class: "flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-amber-400/50 bg-amber-400/10 px-4 py-3 [--glow-color:var(--color-amber-400)] animate-glow",
			Role:  "status",
		}.With(
			h.Span{}.With(
				h.Span{Class: "font-display text-2xl font-extrabold uppercase text-amber-300", Text: t.PullDarts()},
				label,
				m.If(v.HasBoard(), h.Span{Class: "block text-sm text-white/50", Text: t.CameraSeesTakeout()}),
			),
			m.If(v.CanThrow, h.Button{
				Type:  h.ButtonButton,
				Class: "rounded-xl bg-amber-400 px-5 py-3 font-display text-xl font-extrabold uppercase text-pub-950 transition hover:bg-amber-300 active:scale-95",
				Ext:   htmx.Attrs{Post: gameURL(v.Game.ID, "/takeout"), Target: "#board", Swap: htmx.OuterHTML},
				Text:  t.DartsPulled(),
			}),
		)
	}
	elapsed, total, timed := turnClock(v, p)
	var timer m.Component = m.Fragment()
	if timed {
		timer = h.Div{
			Class: "h-1.5 overflow-hidden rounded-full bg-white/10",
			Role:  "timer",
			Aria:  &h.Aria{Label: t.TurnTimeLeft()},
		}.With(
			h.Div{Class: "h-full origin-left rounded-full bg-amber-400 animate-turn", Style: turnClockStyle(elapsed, total)},
		)
	}
	return m.Fragment(
		takeout,
		timer,
	)
}

// undoButton takes the last dart back, as a small button next to the darts of the visit.
func undoButton(t Texts, v service.GameView) m.Component {
	if !v.CanThrow {
		return m.Fragment()
	}
	return h.Button{
		Type:     h.ButtonButton,
		Class:    "flex h-14 w-12 shrink-0 items-center justify-center rounded-xl border border-white/15 text-2xl text-white/70 transition hover:bg-white/10 active:scale-95 disabled:opacity-30 sm:h-16",
		Title:    t.UndoLastDart(),
		Disabled: !v.MayUndo(),
		Aria:     &h.Aria{Label: t.UndoLastDart()},
		Ext:      htmx.Attrs{Post: gameURL(v.Game.ID, "/undo"), Target: "#board", Swap: htmx.OuterHTML},
		Text:     "↶",
	}
}

// celebration shows the banners of a decided bull-off and of a won leg or set; the visit's
// score, also a bust or a 180, shows over the board (visitScoreView).
func celebration(ctx context.Context, v service.GameView, p progress) m.Component {
	t := T(ctx)
	var bullOff m.Component = m.Fragment()
	if player, decided := bullOffDecided(v, p); decided {
		bullOff = h.Div{
			Class: "mb-4 animate-dart-in rounded-2xl bg-gradient-to-r from-board-red to-board-green px-4 py-3 text-center font-display text-3xl font-extrabold uppercase text-board-cream shadow-lg",
			Text:  t.Starts(playerName(ctx, v, player)),
		}
	}
	var winner m.Component = m.Fragment()
	if p.SetWinner != nil {
		winner = h.Div{
			Class: "mb-4 animate-dart-in rounded-2xl bg-gradient-to-r from-sky-300 to-sky-500 px-4 py-3 text-center font-display text-3xl font-extrabold uppercase text-pub-950 shadow-lg shadow-sky-500/30",
			Text:  t.SetTo(playerName(ctx, v, *p.SetWinner)),
		}
	} else if p.LegWinner != nil {
		winner = h.Div{
			Class: "mb-4 animate-dart-in rounded-2xl bg-gradient-to-r from-amber-300 to-amber-500 px-4 py-3 text-center font-display text-3xl font-extrabold uppercase text-pub-950 shadow-lg shadow-amber-500/30",
			Text:  t.LegTo(playerName(ctx, v, *p.LegWinner)),
		}
	}
	return m.Fragment(
		bullOff,
		winner,
	)
}

// targetMarks highlights the fields to hit: the next one in around the clock or segment training, the open
// numbers in cricket. A colored layer on a field hardly showed on the cream fields
// (user, 2026-10-13), so the rest of the board is dimmed instead: the fields keep their
// own colors, with a bright outline. A single target's outline pulses; several pulsing
// at once would make the board restless.
func targetMarks(targets []boardGoal) m.Component {
	var highlight m.Component = m.Fragment()
	if len(targets) == 1 {
		var bullRing m.Component = m.Fragment()
		if targets[0].Number == dartboard.BullNumber {
			// The bull is small on the board: a ring around it makes it easy to spot. Only
			// as the single target: beside others (cricket) the ring would cut through the
			// inner singles of every number.
			bullRing = svg.Circle{CX: "228", CY: "228", R: "26", Fill: "none", Stroke: boardTarget, StrokeWidth: "4", PointerEvents: "none"}
		}
		// A wide soft edge that lights up and fades.
		var bullGlow m.Component = m.Fragment()
		if targets[0].Number == dartboard.BullNumber {
			bullGlow = svg.Circle{CX: "228", CY: "228", R: "26", Fill: "none", Stroke: boardTarget, StrokeWidth: "12", StrokeOpacity: "0.5"}
		}
		highlight = m.Fragment(
			bullRing,
			svg.G{Class: "animate-target", PointerEvents: "none"}.With(
				svg.Path{
					D:              targetPath(targets[0]),
					Fill:           "none",
					Stroke:         boardTarget,
					StrokeWidth:    "12",
					StrokeOpacity:  "0.5",
					StrokeLinejoin: "round",
				},
				bullGlow,
			),
		)
	}
	return m.Fragment(
		svg.Path{D: dimPath(targets), Fill: "#000", FillOpacity: "0.6", FillRule: "evenodd", PointerEvents: "none"},
		m.For(targets, func(target boardGoal) svg.Path {
			return svg.Path{D: targetPath(target), Fill: "none", Stroke: boardTarget, StrokeWidth: "4", StrokeLinejoin: "round", PointerEvents: "none"}
		}),
		highlight,
	)
}

// visitScoreView shows the score of the visit that just finished large over the board: it
// fades in and slowly out (visitScoreClasses), only when the board comes in with that dart
// new (effect-transient, see sounds.js). It sits in the board's column, which is relative,
// and takes no clicks. A dark outline around the letters (text-outline) keeps it legible on
// the cream fields; the label shrinks to the board's width (fitText).
func visitScoreView(t Texts, v service.GameView, p progress) m.Component {
	if score, ok := visitScore(t, v, p); ok {
		return h.Div{
			Class: "effect-transient @container pointer-events-none absolute inset-0 z-10 flex items-center justify-center px-4",
			Role:  "status",
		}.With(
			h.Div{
				Class: h.Classes("text-outline font-number font-extrabold uppercase leading-none", visitScoreClasses(score)),
			}.With(
				fitText(score.Value, "14rem"),
			),
		)
	}
	return m.Fragment()
}

// dartboardView draws the board with the darts of the current turn and the fields to
// hit (around the clock, segment training, cricket), or in a game without a winner with the heatmap of the
// player who is up (boardHeat). With an action (boardAction) a click on a field posts
// the dart there like the keypad does, a click on the black ring around them a miss
// beside the number; the layers above the fields don't take clicks. The board is for
// mouse and touch: keyboard and screen readers use the keypad.
func dartboardView(v service.GameView, p progress, action string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		targets := boardTargetsOf(v, p)
		// Beside the players the board fits the window's height, so a click needs no scrolling.
		var swap m.Attributes
		if action != "" {
			swap = htmx.Attrs{Target: "#board", Swap: htmx.OuterHTML}
		}
		var misses m.Component = m.Fragment()
		if action != "" {
			misses = m.For(missFields, func(f boardField) svg.Path {
				return svg.Path{
					D:     f.Path,
					Fill:  "transparent",
					Class: "cursor-pointer hover:fill-board-red/40",
					Ext:   htmx.Attrs{Post: action, Vals: fieldVals(f)},
				}
			})
		}
		var overlay m.Component = m.Fragment()
		if heat, ok := boardHeat(v, p); ok {
			// The playing area fades so the heatmap reads well; the darts of the visit stay on top.
			overlay = m.Fragment(
				svg.Path{D: dimPath(nil), Fill: "#000", FillOpacity: "0.6", PointerEvents: "none"},
				heatLayer(heat),
			)
		}
		return h.Div{
			Class: "mx-auto aspect-square w-full max-w-2xl rounded-full shadow-[0_1rem_2rem_rgba(0,0,0,0.6)] lg:max-w-[min(42rem,calc(100dvh-7rem))]",
		}.With(
			svg.SVG{ViewBox: boardViewBox, Class: "h-full w-full", Role: "img", Ext: swap, Aria: &h.Aria{Label: T(ctx).Dartboard()}}.With(
				svg.Circle{CX: "228", CY: "228", R: "226", Fill: "#0b0c0f", Stroke: "#2b2e35", StrokeWidth: "3"},
				misses,
				m.For(boardFields, func(f boardField) m.Component {
					var field m.Component
					if action != "" {
						// The hover color fills the field rather than outlining it: the fields
						// drawn later and the dim layer would cover part of an outline.
						field = svg.Path{
							D:           f.Path,
							Fill:        f.Fill,
							Stroke:      boardWire,
							StrokeWidth: "0.8",
							Class:       "cursor-pointer hover:fill-amber-400",
							Ext:         htmx.Attrs{Post: action, Vals: fieldVals(f)},
						}
					} else {
						field = svg.Path{D: f.Path, Fill: f.Fill, Stroke: boardWire, StrokeWidth: "0.8"}
					}
					return field
				}),
				m.If(len(targets) > 0, targetMarks(targets)),
				overlay,
				m.For(boardNumbers, func(n boardNumber) m.Component {
					var number m.Component
					if isBoardTarget(targets, n.Text) {
						number = svg.Text{
							X:                n.X,
							Y:                n.Y,
							Fill:             boardTarget,
							FontSize:         "32",
							FontFamily:       "ui-sans-serif, system-ui, sans-serif",
							FontWeight:       "800",
							TextAnchor:       "middle",
							DominantBaseline: "central",
							PointerEvents:    "none",
							Text:             n.Text,
						}
					} else {
						number = svg.Text{
							X:                n.X,
							Y:                n.Y,
							Fill:             "#e9dcc0",
							FontSize:         "24",
							FontFamily:       "ui-sans-serif, system-ui, sans-serif",
							FontWeight:       "800",
							TextAnchor:       "middle",
							DominantBaseline: "central",
							PointerEvents:    "none",
							Text:             n.Text,
						}
					}
					return number
				}),
				m.For(boardDarts(v, p), func(d boardDart) svg.G {
					return svg.G{Class: h.ClassIf(d.Faded, "opacity-40"), PointerEvents: "none"}.With(
						m.If(d.Latest, svg.Circle{CX: d.X, CY: d.Y, R: "9", Fill: d.Fill, Class: "svg-center animate-ping"}),
						svg.Circle{
							CX:          d.X,
							CY:          d.Y,
							R:           "9",
							Fill:        d.Fill,
							Stroke:      "#0b0c0f",
							StrokeWidth: "2.5",
							Class:       h.Classes("svg-center", h.ClassIf(d.Latest, "animate-dart-in")),
						},
						svg.Text{
							X:                d.X,
							Y:                d.Y,
							Fill:             "#0b0c0f",
							FontSize:         "13",
							FontWeight:       "800",
							TextAnchor:       "middle",
							DominantBaseline: "central",
							Text:             d.Label,
						},
					)
				}),
			),
		)
	})
}

// gameStats shows the statistics of all players in this game.
func gameStats(ctx context.Context, v service.GameView) m.Component {
	if !hasTurns(v) {
		return m.Fragment()
	}
	t := T(ctx)
	var rows m.Component = m.Fragment()
	switch st := v.State.(type) {
	case x01.State:
		var headings []m.Component
		for i := range x01.TurnScores {
			headings = append(headings, h.Th{Class: "py-2 text-right font-semibold", Text: turnLabel(i)})
		}
		var x01Rows []m.Component
		for _, ps := range st.Players {
			var scores []m.Component
			for _, n := range ps.Stats.Turns {
				scores = append(scores, h.Td{Class: "py-2 text-right", Text: strconv.Itoa(n)})
			}
			x01Rows = append(x01Rows, h.Tr{}.With(
				h.Td{Class: "py-2 font-semibold", Text: playerName(ctx, v, ps.PlayerID)},
				h.Td{Class: "py-2 text-right", Text: t.Decimal(ps.Stats.Average)},
				h.Td{Class: "py-2 text-right", Text: strconv.Itoa(ps.Stats.Darts)},
				h.Td{Class: "py-2 text-right", Text: strconv.FormatUint(ps.Stats.HighestTurn, 10)},
				m.Fragment(scores...),
			),
			)
		}
		rows = m.Fragment(
			h.Thead{Class: "text-left text-xs uppercase tracking-wider text-white/50"}.With(
				h.Tr{}.With(
					h.Th{Class: "py-2 font-semibold", Text: t.Player()},
					h.Th{Class: "py-2 text-right font-semibold", Title: t.AverageHint(), Text: "Ø"},
					h.Th{Class: "py-2 text-right font-semibold", Text: t.Darts()},
					h.Th{Class: "py-2 text-right font-semibold", Text: t.Highest()},
					m.Fragment(headings...),
				),
			),
			h.Tbody{Class: "divide-y divide-white/5"}.With(x01Rows...),
		)
	case targetGame:
		var targetRows []m.Component
		for i := 0; i < st.PlayerCount(); i++ {
			id, _, stats := st.TargetPlayer(i)
			targetRows = append(targetRows, hitStatsRow(ctx, v, id, stats.Darts, stats.Hits, stats.HitRate))
		}
		rows = m.Fragment(
			hitStatsHeader(t),
			h.Tbody{Class: "divide-y divide-white/5"}.With(targetRows...),
		)
	case cricket.State:
		var cricketRows []m.Component
		for _, ps := range st.Players {
			cricketRows = append(cricketRows, h.Tr{}.With(
				h.Td{Class: "py-2 font-semibold", Text: playerName(ctx, v, ps.PlayerID)},
				h.Td{Class: "py-2 text-right"}.With(
					h.Text(strconv.Itoa(ps.Stats.Darts)),
					h.Text(" "),
					h.Text("/ "),
					h.Text(strconv.Itoa(ps.Stats.Marks)),
				),
				h.Td{Class: "py-2 text-right", Text: t.Decimal(ps.Stats.MPR)},
			),
			)
		}
		rows = m.Fragment(
			h.Thead{Class: "text-left text-xs uppercase tracking-wider text-white/50"}.With(
				h.Tr{}.With(
					h.Th{Class: "py-2 font-semibold", Text: t.Player()},
					h.Th{Class: "py-2 text-right font-semibold", Text: t.DartsMarks()},
					h.Th{Class: "py-2 text-right font-semibold", Text: t.MPR()},
				),
			),
			h.Tbody{Class: "divide-y divide-white/5"}.With(cricketRows...),
		)
	case freethrow.State:
		var freeRows []m.Component
		for _, ps := range st.Players {
			freeRows = append(freeRows, h.Tr{}.With(
				h.Td{Class: "py-2 font-semibold", Text: playerName(ctx, v, ps.PlayerID)},
				h.Td{Class: "py-2 text-right", Text: strconv.Itoa(ps.Stats.Darts)},
			),
			)
		}
		rows = m.Fragment(
			h.Thead{Class: "text-left text-xs uppercase tracking-wider text-white/50"}.With(
				h.Tr{}.With(
					h.Th{Class: "py-2 font-semibold", Text: t.Player()},
					h.Th{Class: "py-2 text-right font-semibold", Text: t.Darts()},
				),
			),
			h.Tbody{Class: "divide-y divide-white/5"}.With(freeRows...),
		)
	}
	var heatmaps []m.Component
	for _, id := range v.Game.PlayerIDs() {
		if heat := gameHeat(v, id); heat.Darts > 0 {
			heatmaps = append(heatmaps, h.Div{Class: "mt-6"}.With(
				h.H3{Class: "font-display text-xl font-semibold uppercase tracking-wide", Text: playerName(ctx, v, id)},
				heatmap(t, heat),
			))
		}
	}
	return panelSection("mt-6").With(
		h.H2{
			Class: "mb-3 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream",
			Text:  t.Statistics(),
		},
		h.Div{Class: "overflow-x-auto"}.With(h.Table{Class: "w-full text-sm tabular-nums"}.With(rows)),
		m.Fragment(heatmaps...),
	)
}

// playerCard shows the player whose turn it is (or the winner) in large: the main value
// (rest, target) and a second key figure next to it. With more than one leg or set to
// win, it shows those won as dots.
func playerCard(ctx context.Context, v service.GameView, p progress, l playerLine, keypad bool) m.Component {
	t := T(ctx)
	winner := p.isWinner(l.ID)
	accent := playerAccent(v, l.ID)
	var badge m.Component
	if winner {
		badge = h.Span{
			Class: "rounded-full bg-amber-400 px-3 py-0.5 font-display text-lg font-extrabold uppercase text-pub-950",
			Text:  t.Win(),
		}
	} else {
		badge = h.Span{
			Class: h.Classes(
				"rounded-full px-3 py-0.5 font-display text-lg font-extrabold uppercase text-board-cream",
				accent.Badge,
			),
			Text: t.ToThrow(),
		}
	}
	var stat m.Component = m.Fragment()
	if l.Stat != "" {
		stat = h.Div{Class: "text-right"}.With(
			h.Div{Class: "font-number text-3xl leading-none font-semibold tabular-nums text-white/90", Text: l.Stat},
			h.Div{Class: "mt-1 text-xs uppercase tracking-widest text-white/50", Text: l.StatCaption},
		)
	}
	var marks m.Component = m.Fragment()
	if st, ok := v.State.(cricket.State); ok {
		marks = cricketMarks(t, st, l.ID, false)
	}
	tiles := p.running() && !p.BullingOff && !winner
	var controls m.Component = m.Fragment()
	if tiles || v.CanThrow {
		// The darts of the visit, with the way to take the last dart back next to them.
		controls = h.Div{Class: "mt-4 flex items-center gap-2"}.With(
			h.Div{Class: "min-w-0 flex-1"}.With(m.If(tiles, dartTiles(v, p, keypad))),
			undoButton(t, v),
		)
	}
	return h.Div{
		Class: h.Classes(
			"relative rounded-3xl border p-5 transition-colors duration-300",
			h.ClassIf(!winner, "bg-gradient-to-br to-pub-900 animate-glow "+accent.Card),
			h.ClassIf(winner, "border-amber-400/80 bg-gradient-to-br from-amber-400/25 to-pub-900 [--glow-color:var(--color-amber-400)] animate-glow"),
		),
	}.With(
		h.Div{Class: "flex items-center justify-between gap-2"}.With(
			h.Span{Class: "truncate font-display text-2xl font-semibold uppercase tracking-wide", Text: playerName(ctx, v, l.ID)},
			playerBoardTag(v, l.ID),
			legDots(t, v, l),
			badge,
		),
		h.Div{Class: "mt-2 flex items-end justify-between gap-3"}.With(
			h.Div{}.With(
				h.Div{Class: "font-number text-6xl leading-none font-extrabold tabular-nums sm:text-7xl", Text: l.Value},
				h.Div{Class: "mt-1 text-xs uppercase tracking-widest text-white/50", Text: l.Caption},
			),
			stat,
		),
		marks,
		controls,
	)
}

// playerBoardTag shows the board a player throws on, in games where the players have
// boards of their own.
func playerBoardTag(v service.GameView, id int64) m.Component {
	if name := playerBoardName(v, id); name != "" {
		return h.Span{Class: "shrink-0 rounded-full bg-white/10 px-2 py-0.5 text-xs text-white/60"}.With(
			h.Text("📷 "),
			h.Text(name),
		)
	}
	return m.Fragment()
}

// playerRow shows a player who waits, in one compact line; next marks who throws next.
func playerRow(ctx context.Context, v service.GameView, p progress, l playerLine, next bool) m.Component {
	texts := T(ctx)
	var badge m.Component = m.Fragment()
	if l.Left {
		badge = h.Div{Class: "text-xs font-semibold uppercase tracking-widest text-white/40", Text: texts.PlayerLeft()}
	} else if next {
		badge = h.Div{Class: "text-xs font-semibold uppercase tracking-widest text-emerald-300/80", Text: texts.Next()}
	}
	var marks m.Component = m.Fragment()
	if st, ok := v.State.(cricket.State); ok {
		marks = cricketMarks(texts, st, l.ID, true)
	}
	// The player's last turn, as part of their tile.
	var lastVisit m.Component = m.Fragment()
	if t, ok := lastTurnOf(texts, v, l.ID); ok {
		lastVisit = h.Div{Class: "mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm"}.With(
			turnDartsList(texts, v, t.Darts, true),
			m.If(t.Value != "", h.Span{
				Class: h.Classes(
					"text-white/60",
					h.ClassIf(t.Bust, "rounded-full bg-board-red/25 px-2 py-0.5 text-xs font-semibold text-red-300"),
					h.ClassIf(t.Strong, "font-number text-lg font-extrabold text-amber-300"),
				),
				Text: t.Value,
			}),
		)
	}
	var stat m.Component = m.Fragment()
	if l.Stat != "" {
		stat = h.Div{Class: "text-right lg:max-xl:hidden"}.With(
			h.Div{Class: "font-number text-xl leading-none font-semibold tabular-nums text-white/70", Text: l.Stat},
			h.Div{Class: "text-[0.65rem] uppercase tracking-widest text-white/40", Text: l.StatCaption},
		)
	}
	return h.Div{
		Class: h.Classes(
			"flex items-center gap-3 rounded-2xl border border-white/10 bg-pub-900/70 px-4 py-2",
			h.ClassIf(!next && p.running() && !l.Left, "opacity-60"),
			h.ClassIf(l.Left, "opacity-40"),
		),
	}.With(
		h.Div{Class: "min-w-0 flex-1"}.With(
			h.Div{Class: "flex items-center gap-2"}.With(
				h.Span{Class: "truncate font-display text-xl font-semibold uppercase tracking-wide", Text: playerName(ctx, v, l.ID)},
				playerBoardTag(v, l.ID),
				legDots(texts, v, l),
			),
			badge,
			marks,
			lastVisit,
		),
		stat,
		h.Div{Class: "w-20 text-right"}.With(
			h.Div{Class: "font-number text-4xl leading-none font-extrabold tabular-nums", Text: l.Value},
			h.Div{Class: "text-[0.65rem] uppercase tracking-widest text-white/40", Text: l.Caption},
		),
	)
}

// legDots shows the sets a player won (sky squares) and the legs of the current set
// (amber dots), each with more than one to win.
func legDots(t Texts, v service.GameView, l playerLine) m.Component {
	var sets m.Component = m.Fragment()
	if v.Game.Sets > 1 {
		var setDots []m.Component
		for i := range v.Game.Sets {
			setDots = append(setDots, h.Span{
				Class: h.Classes(
					"size-3 rounded-sm",
					h.ClassIf(i < l.Sets, "bg-sky-400 shadow shadow-sky-400/60"),
					h.ClassIf(i >= l.Sets, "bg-white/15"),
				),
			})
		}
		sets = h.Span{Class: "flex gap-1", Title: t.SetsWon(l.Sets)}.With(setDots...)
	}
	var legs m.Component = m.Fragment()
	if v.Game.Legs > 1 {
		var legDots []m.Component
		for i := range v.Game.Legs {
			legDots = append(legDots, h.Span{
				Class: h.Classes(
					"size-3 rounded-full",
					h.ClassIf(i < l.Legs, "bg-amber-400 shadow shadow-amber-400/60"),
					h.ClassIf(i >= l.Legs, "bg-white/15"),
				),
			})
		}
		legs = h.Span{Class: "flex gap-1", Title: t.LegsWon(l.Legs)}.With(legDots...)
	}
	return m.Fragment(
		sets,
		legs,
	)
}

// keypad enters a dart (posted to action): choose single, double or triple, then tap the
// number. The keys follow the chosen multiplier with CSS only: D1…D20 and Bullseye for
// double, T1…T20 for triple, where the bull is greyed out (there is no triple bull).
func keypad(v service.GameView, action string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		target := currentTarget(v).Number
		var singles m.Component
		if v.Game.Mode == game.ModeSegmentTraining {
			singles = m.Fragment(
				segmentButton(dartboard.Inner, t.Inner(), true),
				segmentButton(dartboard.Outer, t.Outer(), false),
			)
		} else {
			singles = segmentButton(dartboard.Single, t.Single(), true)
		}
		var numbers []m.Component
		for n := 1; n <= 20; n++ {
			numbers = append(numbers, h.Button{
				Type:  h.ButtonSubmit,
				Name:  "number",
				Value: new(strconv.Itoa(n)),
				Class: h.Classes(
					"h-14 rounded-xl font-number text-3xl font-semibold transition active:scale-90 sm:h-16 lg:h-12",
					h.ClassIf(uint8(n) == target, "bg-board-green text-board-cream shadow-lg shadow-board-green/40 hover:brightness-110"),
					h.ClassIf(uint8(n) != target, "bg-pub-700 text-board-cream hover:bg-pub-700/70"),
				),
			}.With(
				h.Span{Class: "hidden text-xl group-has-[[value='double']:checked]/keypad:inline", Text: "D"},
				h.Span{Class: "hidden text-xl group-has-[[value='triple']:checked]/keypad:inline", Text: "T"},
				h.Text(strconv.Itoa(n)),
			),
			)
		}
		return h.Form{Class: "group/keypad flex flex-col gap-3", Ext: htmx.Attrs{Post: action, Target: "#board", Swap: htmx.OuterHTML}}.With(
			h.Div{
				Class: h.Classes(
					"grid gap-1 rounded-2xl bg-pub-800 p-1",
					h.ClassIf(v.Game.Mode == game.ModeSegmentTraining, "grid-cols-4"),
					h.ClassIf(v.Game.Mode != game.ModeSegmentTraining, "grid-cols-3"),
				),
				Role: "group",
				Aria: &h.Aria{Label: t.Multiplier()},
			}.With(
				singles,
				segmentButton(dartboard.Double, t.Double(), false),
				segmentButton(dartboard.Triple, t.Triple(), false),
			),
			h.Div{Class: "grid grid-cols-5 gap-2"}.With(
				m.Fragment(numbers...),
				h.Button{
					Type:  h.ButtonSubmit,
					Name:  "number",
					Value: new("25"),
					Class: h.Classes(
						"@container col-span-2 h-14 rounded-xl px-2 font-number font-extrabold uppercase text-board-cream transition active:scale-95 sm:h-16 lg:h-12",
						h.ClassIf(target == dartboard.BullNumber, "bg-board-green shadow-lg shadow-board-green/40 ring-2 ring-white"),
						h.ClassIf(target != dartboard.BullNumber, "bg-board-green/80 hover:bg-board-green"),
						"group-has-[[value='triple']:checked]/keypad:pointer-events-none group-has-[[value='triple']:checked]/keypad:opacity-30",
					),
				}.With(
					h.Span{Class: "group-has-[[value='double']:checked]/keypad:hidden"}.With(
						fitText(t.Bull(), "1.875rem"),
					),
					h.Span{Class: "hidden group-has-[[value='double']:checked]/keypad:inline"}.With(
						fitText(t.Bullseye(), "1.875rem"),
					),
				),
				h.Button{
					Type:  h.ButtonSubmit,
					Name:  "miss",
					Value: new("true"),
					Class: "@container col-span-3 h-14 rounded-xl bg-board-red/85 px-2 font-number font-extrabold uppercase text-board-cream transition hover:bg-board-red active:scale-95 sm:h-16 lg:h-12",
				}.With(
					fitText(t.Miss(), "1.875rem"),
				),
			),
		)
	})
}

// dartInput enters the next dart. In segment training only hitting the target or not
// matters, so there are buttons for that; the full keypad is folded away for the rare
// case someone wants to enter the exact number.
func dartInput(v service.GameView, action string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		goal := currentTarget(v)
		target := goal.Number
		if target == 0 {
			return keypad(v, action)
		} else {
			multipliers := multiplierButtons(v.Game.Rules, goal)
			hitLabel := t.Hit()
			if isShanghai(v.Game.Rules) {
				hitLabel = "S" + targetLabel(t, target)
			}
			var multiplierKeys m.Component = m.Fragment()
			if multipliers {
				multiplierKeys = m.Fragment(
					quickDart(action, target, dartboard.Double, "D"+targetLabel(t, target), false, "1.875rem", "h-16 bg-board-green/75 shadow-board-green/30"),
					quickDart(action, target, dartboard.Triple, "T"+targetLabel(t, target), false, "1.875rem", "h-16 bg-board-green/75 shadow-board-green/30"),
				)
			}
			var missLabel m.Component
			if multipliers {
				missLabel = fitText(t.Miss(), "1.875rem")
			} else {
				missLabel = fitText(t.Miss(), "3rem")
			}
			var hint m.Component = m.Fragment()
			if rules, ok := v.Game.Rules.(*segmenttraining.Settings); ok && rules.MultiplierSkips {
				var message m.Component = m.Fragment()
				if rules.FinishSequence && rules.Bull {
					message = m.Fragment(
						h.Text(" "),
						h.Text(t.TrainingBullFinish()),
					)
				}
				hint = h.P{Class: hintClass}.With(
					h.Text(t.TrainingSkips()),
					message,
				)
			}
			return h.Div{Class: "flex flex-col gap-3"}.With(
				h.Div{
					Class: h.Classes("grid gap-2", h.ClassIf(!multipliers, "grid-cols-2"), h.ClassIf(multipliers, "grid-cols-3")),
				}.With(
					quickDart(action, target, goal.Aim().Segment, hitLabel, multipliers, "3rem", "h-24 bg-board-green shadow-board-green/40"),
					multiplierKeys,
					h.Form{Ext: htmx.Attrs{Post: action, Target: "#board", Swap: htmx.OuterHTML}}.With(
						h.Button{
							Type:  h.ButtonSubmit,
							Name:  "miss",
							Value: new("true"),
							Class: h.Classes(
								"@container w-full rounded-2xl bg-board-red/85 px-2 font-number font-extrabold uppercase text-board-cream shadow-lg shadow-board-red/30 transition hover:bg-board-red active:scale-95",
								h.ClassIf(!multipliers, "h-24"),
								h.ClassIf(multipliers, "h-16"),
							),
						}.With(
							missLabel,
						),
					),
				),
				hint,
				h.Details{Class: "group"}.With(
					h.Summary{Class: "cursor-pointer list-none text-sm font-semibold text-white/50 hover:text-white/80"}.With(
						h.Span{Class: "group-open:hidden"}.With(
							h.Text("▸ "),
							h.Text(t.OtherNumber()),
						),
						h.Span{Class: "hidden group-open:inline"}.With(
							h.Text("▾ "),
							h.Text(t.OtherNumber()),
						),
					),
					h.Div{Class: "mt-3"}.With(keypad(v, action)),
				),
			)
		}
	})
}

// quickDart is a button that enters a given field; wide spans the whole row, size is the
// label's largest size (see fitText).
func quickDart(action string, number uint8, segment dartboard.Segment, label string, wide bool, size, classes string) m.Component {
	return h.Form{Class: h.ClassIf(wide, "col-span-3"), Ext: htmx.Attrs{Post: action, Target: "#board", Swap: htmx.OuterHTML}}.With(
		h.Input{Type: h.InputHidden, Name: "number", Value: new(strconv.Itoa(int(number)))},
		h.Input{Type: h.InputHidden, Name: "segment", Value: new(segment.String())},
		h.Button{
			Type: h.ButtonSubmit,
			Class: h.Classes(
				"@container w-full rounded-2xl px-2 font-number font-extrabold uppercase text-board-cream shadow-lg transition hover:brightness-110 active:scale-95",
				classes,
			),
		}.With(
			fitText(label, size),
		),
	)
}

// fitText is a label that shrinks to fit the width of its container (an element with
// @container): the largest size is size, long labels like DANEBEN or BULLSEYE get
// smaller, whatever the font and the screen.
func fitText(label, size string) m.Component {
	return h.Span{Class: "text-fit", Style: fitStyle(label, size), Text: label}
}

// segmentButton is one option of the single/double/triple control. On the bull key,
// single is the bull and double the bullseye (see controller.dartFromForm).
func segmentButton(segment dartboard.Segment, label string, checked bool) m.Component {
	return h.Label{Class: "cursor-pointer"}.With(
		h.Input{Type: h.InputRadio, Name: "segment", Value: new(segment.String()), Checked: checked, Class: "peer sr-only"},
		h.Span{
			Class: "block rounded-xl py-2 text-center font-display text-xl font-semibold uppercase tracking-wide text-white/60 transition peer-checked:bg-board-cream peer-checked:text-pub-950 peer-checked:shadow peer-focus-visible:ring-2 peer-focus-visible:ring-amber-400",
			Text:  label,
		},
	)
}

// gameHistory lists visits newest first. Only the score columns vary by mode.
func gameHistory(ctx context.Context, v service.GameView) m.Component {
	texts := T(ctx)
	var rows []m.Component
	var scores []string
	var lastSet, lastLeg int
	showLegs := v.Game.Mode != game.ModeFreeThrow && (v.Game.Legs > 1 || v.Game.Sets > 1)
	addVisit := func(visit turn.Visit, cells ...m.Component) {
		if showLegs && (len(rows) == 0 || visit.Set != lastSet || visit.Leg != lastLeg) {
			rows = append(rows, legSeparator(texts, v, visit.Set, visit.Leg, 3+len(cells)))
		}
		lastSet, lastLeg = visit.Set, visit.Leg
		columns := make([]m.Component, 0, 3+len(cells))
		columns = append(columns,
			h.Td{Class: "py-2 text-white/50", Text: strconv.Itoa(visit.Round)},
			h.Td{Class: "py-2 font-semibold", Text: playerName(ctx, v, visit.PlayerID)},
			h.Td{Class: "py-2"}.With(turnDartsList(texts, v, visit.Darts, visit.Complete)),
		)
		columns = append(columns, cells...)
		rows = append(rows, h.Tr{}.With(columns...))
	}
	switch st := v.State.(type) {
	case x01.State:
		scores = []string{texts.Points(), texts.Remaining()}
		rows = make([]m.Component, 0, len(st.Turns))
		for _, tr := range slices.Backward(st.Turns) {
			points, rest := x01HistoryScore(texts, tr)
			addVisit(tr.Visit,
				h.Td{Class: "py-2 text-right"}.With(points),
				h.Td{Class: "py-2 text-right"}.With(rest),
			)
		}
	case targetGame:
		shanghai := isShanghai(v.Game.Rules)
		heading := texts.Hits()
		if shanghai {
			heading = texts.Points()
		}
		scores = []string{heading, texts.Target()}
		rows = make([]m.Component, 0, st.TurnCount())
		for i := st.TurnCount() - 1; i >= 0; i-- {
			tr := st.TargetTurn(i)
			addVisit(tr.Visit,
				h.Td{Class: "py-2 text-right", Text: strconv.Itoa(targetVisitScore(tr, shanghai))},
				h.Td{Class: "py-2 text-right"}.With(historyTarget(texts, tr, v.Game.Mode == game.ModeSegmentTraining)),
			)
		}
	case cricket.State:
		// Cut-throat points went to the opponents, so don't highlight them.
		cutThroat := st.Variant == cricket.VariantCutThroat
		heading := texts.Points()
		if cutThroat {
			heading = texts.PointsGiven()
		}
		scores = []string{texts.Marks(), heading}
		rows = make([]m.Component, 0, len(st.Turns))
		for _, tr := range slices.Backward(st.Turns) {
			addVisit(tr.Visit,
				h.Td{Class: "py-2 text-right", Text: strconv.Itoa(sum(tr.Marks))},
				h.Td{Class: "py-2 text-right"}.With(h.Span{
					Class: h.ClassIf(tr.Points > 0 && !cutThroat, "font-number text-lg font-extrabold text-amber-300"),
					Text:  strconv.Itoa(tr.Points),
				}),
			)
		}
	case freethrow.State:
		rows = make([]m.Component, 0, len(st.Turns))
		for _, tr := range slices.Backward(st.Turns) {
			addVisit(tr.Visit)
		}
	}
	if len(rows) == 0 {
		return m.Fragment()
	}
	return historyPanel(texts, rows, scores...)
}

func historyPanel(t Texts, rows []m.Component, scores ...string) m.Component {
	headings := []m.Component{
		h.Th{Class: "py-2 font-semibold", Text: t.Round()},
		h.Th{Class: "py-2 font-semibold", Text: t.Player()},
		h.Th{Class: "py-2 font-semibold", Text: t.Darts()},
	}
	for _, score := range scores {
		headings = append(headings, h.Th{Class: "py-2 text-right font-semibold", Text: score})
	}
	return panelSection("mt-6").With(
		h.H2{Class: "mb-3 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream", Text: t.History()},
		h.Div{Class: "overflow-x-auto"}.With(h.Table{Class: "w-full text-sm tabular-nums"}.With(
			h.Thead{Class: "text-left text-xs uppercase tracking-wider text-white/50"}.With(h.Tr{}.With(headings...)),
			h.Tbody{Class: "divide-y divide-white/5"}.With(rows...),
		)),
	)
}

func x01HistoryScore(texts Texts, t x01.Turn) (m.Component, m.Component) {
	var score m.Component
	if t.Bust {
		score = h.Span{Class: "rounded-full bg-board-red/25 px-2 py-0.5 text-xs font-semibold text-red-300", Text: texts.Busted()}
	} else {
		score = h.Span{
			Class: h.ClassIf(t.Points >= 100, "font-number text-lg font-extrabold text-amber-300"),
			Text:  strconv.FormatUint(t.Points, 10),
		}
	}
	var rest m.Component
	if t.Checkout {
		rest = h.Span{Class: "rounded-full bg-amber-400 px-2 py-0.5 text-xs font-bold text-pub-950", Text: "✓ " + texts.Checkout()}
	} else {
		rest = h.Text(strconv.FormatUint(t.Remaining, 10))
	}
	return score, rest
}

// turnDartsList lists the darts of a turn in the history, with "…" while the player still
// throws it; an aborted game has no such turn.
func turnDartsList(t Texts, v service.GameView, darts []throw.Dart, complete bool) h.Span {
	links := make([]m.Component, 0, len(darts)+1)
	for _, d := range darts {
		links = append(links, dartLink(t, v, d))
	}
	if !complete && !v.Game.Aborted() {
		links = append(links, h.Span{Class: "text-white/40", Text: "…"})
	}
	return h.Span{Class: "inline-flex flex-wrap items-center gap-1.5"}.With(links...)
}

// dartTile shows a dart of the current turn in large; players who may enter darts can tap it to correct it.
// The dart just thrown flies in.
func dartTile(t Texts, v service.GameView, d throw.Dart) m.Component {
	if mayEditDart(v, d) {
		return h.Button{
			Type:  h.ButtonButton,
			Class: h.Classes(dartTileClasses(v, d), "hover:brightness-110 active:scale-95"),
			Title: t.Correct(),
			Ext:   htmx.Attrs{Get: dartEditURL(v, d), Target: "#board", Swap: htmx.OuterHTML},
		}.With(
			fitText(gameDartLabel(t, v, d), "2.25rem"),
		)
	} else {
		return h.Span{Class: dartTileClasses(v, d)}.With(fitText(gameDartLabel(t, v, d), "2.25rem"))
	}
}

// dartLink shows a dart in the history; the player it belongs to can click it to correct it.
// Misses are red, darts that hit the target are green.
func dartLink(t Texts, v service.GameView, d throw.Dart) m.Component {
	if mayEditDart(v, d) {
		return h.A{
			Href:  "#",
			Title: t.Correct(),
			Class: h.Classes(
				"rounded-md px-1.5 py-0.5 font-semibold transition hover:ring-1 hover:ring-white/40",
				dartChipColors(v, d),
			),
			Ext:  htmx.Attrs{Get: dartEditURL(v, d), Target: "#board", Swap: htmx.OuterHTML},
			Text: gameDartLabel(t, v, d),
		}
	}
	return h.Span{
		Class: h.Classes("rounded-md px-1.5 py-0.5 font-semibold", dartChipColors(v, d)),
		Text:  gameDartLabel(t, v, d),
	}
}

// freeSlot is a place of the visit that has no dart yet; with add it is the button that
// shows the keypad for a dart the cameras missed.
func freeSlot(t Texts, v service.GameView, add, next bool, classes, title string, content m.Component) m.Component {
	if add {
		return h.Button{
			Type:  h.ButtonButton,
			Class: h.Classes(classes, "cursor-pointer transition hover:border-white/50 hover:text-white/50"),
			Title: t.EnterDart(),
			Ext:   htmx.Attrs{Get: gameURL(v.Game.ID, "/keypad"), Target: "#board", Swap: htmx.OuterHTML},
		}.With(
			content,
			nextDartBorder(next),
		)
	} else {
		return h.Span{Class: classes, Title: title}.With(
			content,
			nextDartBorder(next),
		)
	}
}

func nextDartBorder(next bool) m.Component {
	if next {
		return svg.SVG{
			Class: "dart-border pointer-events-none absolute inset-0 size-full overflow-visible",
			Aria:  &h.Aria{Hidden: "true"},
		}.With(
			svg.Rect{Width: "100%", Height: "100%", RX: "10", Fill: "none", Stroke: "currentColor", StrokeWidth: "2", StrokeDasharray: "6 6"},
		)
	}
	return m.Fragment()
}

// addDartButton shows the keypad for a dart the cameras missed, where there is no free
// place to click.
func addDartButton(v service.GameView) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		return h.Button{
			Type:  h.ButtonButton,
			Class: h.Classes(btnSecondary, btnSmall),
			Ext:   htmx.Attrs{Get: gameURL(v.Game.ID, "/keypad"), Target: "#board", Swap: htmx.OuterHTML},
			Text:  T(ctx).EnterDart(),
		}
	})
}

// hideKeypadButton closes the keypad that was opened for a dart the cameras missed.
func hideKeypadButton(v service.GameView) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		return h.Button{
			Type:  h.ButtonButton,
			Class: h.Classes(btnSecondary, btnSmall),
			Ext:   htmx.Attrs{Get: gameURL(v.Game.ID, "/board"), Target: "#board", Swap: htmx.OuterHTML},
			Text:  T(ctx).HideKeypad(),
		}
	})
}

// editPanel shows the dart being corrected, with the board or the keypad beside it.
func editPanel(v service.GameView, d throw.Dart) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return h.Div{
			Class: "flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-sky-400/50 bg-sky-400/10 px-4 py-3",
		}.With(
			h.Span{}.With(
				h.Span{Class: "font-display text-xl font-extrabold uppercase text-sky-300", Text: t.CorrectDart()},
				h.Text(" "),
				h.Text(t.DartBy(gameDartLabel(t, v, d), dartThrower(ctx, v, d.ID))),
				h.Span{Class: "block text-sm text-white/60", Text: t.CorrectHint()},
			),
			h.Button{
				Type:  h.ButtonButton,
				Class: "rounded-xl border border-white/20 px-4 py-2 text-sm font-semibold hover:bg-white/10",
				Ext:   htmx.Attrs{Get: gameURL(v.Game.ID, "/board"), Target: "#board", Swap: htmx.OuterHTML},
				Text:  t.Cancel(),
			},
		)
	})
}

func historyTarget(texts Texts, t targets.Turn, training bool) m.Component {
	if t.Shanghai {
		return h.Span{Class: "rounded-full bg-amber-400 px-2 py-0.5 text-xs font-bold text-pub-950", Text: texts.Shanghai() + "!"}
	}
	if t.Target.Number == 0 {
		return h.Span{Class: "rounded-full bg-amber-400 px-2 py-0.5 text-xs font-bold text-pub-950", Text: texts.Finished()}
	}
	if t.From.Number != 0 && t.Target != t.From {
		return m.Fragment(
			h.Span{Class: "text-white/40", Text: targetName(texts, t.From, training) + " →"},
			h.Text(" "),
			h.Span{Class: "font-number text-lg font-extrabold text-emerald-300", Text: targetName(texts, t.Target, training)},
		)
	}
	return h.Text(targetName(texts, t.Target, training))
}

// cricketMarks is a player's row of the scoreboard: the marks on each number as the usual
// symbols. A number every player has closed is dead and greyed out; compact is for the
// tiles of the waiting players.
func cricketMarks(t Texts, st cricket.State, id int64, compact bool) m.Component {
	ps, _ := st.Player(id)
	var marksByNumber []m.Component
	for k, n := range st.Targets {
		closed := ps.Marks[k] >= cricket.MarksToClose
		marksByNumber = append(marksByNumber, h.Div{
			Class: h.Classes(
				"rounded-lg",
				h.ClassIf(!compact, "py-1"),
				h.ClassIf(st.Dead(k), "opacity-30"),
				h.ClassIf(closed, "bg-board-green/25 text-emerald-300"),
				h.ClassIf(!closed, "bg-white/5"),
			),
		}.With(
			h.Div{
				Class: h.Classes(
					"truncate font-semibold uppercase tracking-wider text-white/50",
					h.ClassIf(!compact, "text-xs"),
					h.ClassIf(compact, "text-[0.6rem]"),
				),
				Text: targetLabel(t, n),
			},
			h.Div{
				Role:  "img",
				Class: h.Classes("flex items-center justify-center", h.ClassIf(!compact, "h-8"), h.ClassIf(compact, "h-6")),
				Aria:  &h.Aria{Label: t.NMarks(ps.Marks[k])},
			}.With(
				h.Span{Class: h.Classes(h.ClassIf(!compact, "size-8"), h.ClassIf(compact, "size-6"))}.With(
					cricketMark(ps.Marks[k]),
				),
			),
		),
		)
	}
	return h.Div{
		Class: h.Classes(
			"grid gap-1 text-center",
			h.ClassIf(len(st.Targets) == 7, "grid-cols-7"),
			h.ClassIf(len(st.Targets) != 7, "grid-cols-6"),
			h.ClassIf(!compact, "mt-3"),
			h.ClassIf(compact, "mt-1"),
		),
	}.With(
		m.Fragment(marksByNumber...),
	)
}

// cricketMark draws the marks on a cricket number as lines of exact angles: a slash at
// 45 degrees for one mark, an X (the strokes at 90 degrees to each other) for two, and
// the X in a circle for a closed number. It fills its parent and takes the text's color.
func cricketMark(marks int) m.Component {
	if marks > 0 {
		return svg.SVG{
			ViewBox:       "0 0 24 24",
			Class:         "size-full",
			Fill:          "none",
			Stroke:        "currentColor",
			StrokeWidth:   "2.5",
			StrokeLinecap: "round",
			Aria:          &h.Aria{Hidden: "true"},
		}.With(
			svg.Line{X1: "7", Y1: "17", X2: "17", Y2: "7"},
			m.If(marks >= 2, svg.Line{X1: "7", Y1: "7", X2: "17", Y2: "17"}),
			m.If(marks >= cricket.MarksToClose, svg.Circle{CX: "12", CY: "12", R: "10"}),
		)
	}
	return m.Fragment()
}

// legSeparator heads the visits of a leg in the history.
func legSeparator(t Texts, v service.GameView, set, leg, columns int) h.Tr {
	st := v.Common()
	var value m.Component = m.Fragment()
	if v.Game.Sets > 1 {
		value = m.Fragment(
			h.Span{Class: "text-sky-300"}.With(
				h.Text(t.SetN(set)),
				durationTag(t, setDuration(st, set, leg)),
			),
			h.Text(" "),
			h.Text("·"),
		)
	}
	return h.Tr{}.With(
		h.Td{
			ColSpan: new(uint(columns)),
			Class:   "pt-4 pb-1 font-display text-lg font-extrabold uppercase tracking-wider text-amber-300",
		}.With(
			value,
			h.Text(t.LegN(leg)),
			durationTag(t, st.Times.Leg(set, leg).Duration()),
		),
	)
}

// durationTag shows how long a finished leg or set took, nothing while it goes on.
func durationTag(t Texts, d time.Duration) m.Component {
	if d > 0 {
		return h.Span{
			Class: "ml-1 font-number text-sm font-semibold normal-case tracking-normal text-white/50 tabular-nums",
			Title: t.Duration(clock(d)),
		}.With(
			h.Text("⏱ "),
			h.Text(clock(d)),
		)
	}
	return m.Fragment()
}

// bullOffPanel shows the bull-off: who throws, the darts so far and, for entering them by
// hand, what counts (the bullseye beats the bull, which beats the rest). The cameras
// enter the darts with their position, so the closest wins.
func bullOffPanel(v service.GameView, p progress, keypad bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var history m.Component = m.Fragment()
		if darts := p.BullOff; len(darts) > 0 {
			var entries []m.Component
			for i, b := range darts {
				if b.Round > 0 && (i == 0 || darts[i-1].Round != b.Round) {
					entries = append(entries, h.Li{Class: "pt-1 text-xs font-semibold uppercase tracking-widest text-white/50", Text: t.BullOffAgain()})
				}
				entries = append(entries,
					h.Li{Class: "flex items-center justify-between gap-2"}.With(
						h.Span{Class: "font-semibold", Text: playerName(ctx, v, b.PlayerID)},
						h.Span{Class: "flex items-center gap-2"}.With(
							h.Span{Class: "text-sm text-white/50", Text: bullOffDistance(t, v.Darts[b.Entry])},
							dartLink(t, v, v.Darts[b.Entry]),
						),
					),
				)
			}
			history = h.Ul{Class: "mt-3 flex flex-col gap-1"}.With(entries...)
		}
		var decision m.Component = m.Fragment()
		if tie := p.BullOffTie; len(tie) > 0 && v.CanThrow {
			var buttons []m.Component
			for _, id := range tie {
				buttons = append(buttons, h.Button{
					Type:  h.ButtonButton,
					Class: btnAccent,
					Ext:   htmx.Attrs{Post: gameURL(v.Game.ID, "/bull-off/"+strconv.FormatInt(id, 10)), Target: "#board", Swap: htmx.OuterHTML},
					Text:  t.WasCloser(playerName(ctx, v, id)),
				},
				)
			}
			decision = h.Div{Class: "rounded-2xl border border-amber-400/50 bg-amber-400/10 px-4 py-3"}.With(
				h.Div{Class: "font-semibold text-amber-200", Text: t.BullOffTie()},
				h.Div{Class: "mt-2 flex flex-wrap gap-2"}.With(buttons...),
			)
		}
		return m.Fragment(
			h.Div{Class: "rounded-2xl border border-board-red/50 bg-board-red/10 px-4 py-3"}.With(
				h.Div{Class: "font-display text-2xl font-extrabold uppercase text-red-300", Text: t.BullOff()},
				h.Div{Class: "text-white/70", Text: t.BullOffRule(playerName(ctx, v, *p.CurrentPlayerID))},
				history,
			),
			decision,
			m.If(mayAddDart(v, p) && !keypad, addDartButton(v)),
		)
	})
}

// bullOffKeys are the keypad of the bull-off: only the bullseye, the bull and a miss
// matter there. On the board every field can be clicked; all but these two count alike.
func bullOffKeys(v service.GameView) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		action := gameURL(v.Game.ID, "/darts")
		return h.Div{Class: "grid grid-cols-3 gap-2"}.With(
			quickDart(action, dartboard.BullNumber, dartboard.Bullseye, t.Bullseye(), false, "1.875rem", "h-20 bg-board-red shadow-board-red/40"),
			quickDart(action, dartboard.BullNumber, dartboard.Bull, t.Bull(), false, "1.875rem", "h-20 bg-board-green shadow-board-green/40"),
			h.Form{Ext: htmx.Attrs{Post: action, Target: "#board", Swap: htmx.OuterHTML}}.With(
				h.Button{
					Type:  h.ButtonSubmit,
					Name:  "miss",
					Value: new("true"),
					Class: "@container h-20 w-full rounded-2xl bg-pub-700 px-2 font-number font-extrabold uppercase text-white/80 shadow-lg transition hover:bg-pub-700/70 active:scale-95",
				}.With(
					fitText(t.Miss(), "1.875rem"),
				),
			),
		)
	})
}

// ratePlayers lets the viewer give the other players of a finished game a thumb; the one
// chosen is highlighted, choosing the other replaces it.
func ratePlayers(ctx context.Context, v service.GameView, players []player.Player) m.Component {
	t := T(ctx)
	return panelSection("mb-6").With(
		h.H3{Class: labelClass, Text: t.RatePlayers()},
		h.Ul{Class: "divide-y divide-white/5"}.With(
			m.For(players, func(p player.Player) h.Li {
				up, rated := v.Ratings[p.ID]
				return h.Li{Class: "flex items-center justify-between gap-3 py-2"}.With(
					h.Span{Class: "font-semibold", Text: displayName(ctx, p)},
					h.Span{Class: "flex gap-2"}.With(
						thumbButton(t, v.Game.ID, p.ID, true, rated && up),
						thumbButton(t, v.Game.ID, p.ID, false, rated && !up),
					),
				)
			}),
		),
		h.P{Class: hintClass, Text: t.RatePlayersHint()},
	)
}

func thumbButton(t Texts, gameID, playerID int64, up, chosen bool) m.Component {
	title := t.ThumbDown()
	if up {
		title = t.ThumbUp()
	}
	var label m.Component
	if up {
		label = h.Text("👍")
	} else {
		label = h.Text("👎")
	}
	return h.Button{
		Type: h.ButtonButton,
		Class: h.Classes(
			"rounded-xl border px-3 py-1.5 text-xl transition active:scale-95",
			h.ClassIf(chosen, "border-board-cream bg-board-cream/20"),
			h.ClassIf(!chosen, "border-white/10 bg-pub-800 hover:border-white/30"),
		),
		Title: title,
		Aria:  &h.Aria{Pressed: strconv.FormatBool(chosen), Label: title},
		Ext: htmx.Attrs{
			Post:   gameURL(gameID, "/ratings/"+strconv.FormatInt(playerID, 10)),
			Vals:   thumbValue(up),
			Target: "#board",
			Swap:   htmx.OuterHTML,
		},
	}.With(
		label,
	)
}

func hitStatsHeader(t Texts) m.Component {
	return h.Thead{Class: "text-left text-xs uppercase tracking-wider text-white/50"}.With(
		h.Tr{}.With(
			h.Th{Class: "py-2 font-semibold", Text: t.Player()},
			h.Th{Class: "py-2 text-right font-semibold", Text: t.Darts()},
			h.Th{Class: "py-2 text-right font-semibold", Text: t.Hits()},
			h.Th{Class: "py-2 text-right font-semibold", Text: t.HitRate()},
		),
	)
}

func hitStatsRow(ctx context.Context, v service.GameView, id int64, darts, hits int, rate float64) m.Component {
	return h.Tr{}.With(
		h.Td{Class: "py-2 font-semibold", Text: playerName(ctx, v, id)},
		h.Td{Class: "py-2 text-right", Text: strconv.Itoa(darts)},
		h.Td{Class: "py-2 text-right", Text: strconv.Itoa(hits)},
		h.Td{Class: "py-2 text-right", Text: T(ctx).Percent(rate)},
	)
}
