package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

// Tournament shows a tournament: who plays, the bracket or table with the results, the
// games to start next and the statistics of its finished games.
func Tournament(user string, v service.TournamentView, failed Alert) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		// The server pushes the tournament whenever it or one of its games changes; the
		// element swaps itself on "tournament". After a lost connection connection.js fetches
		// it again (data-refresh).
		return pageLayout(ctx, tournamentLabel(T(ctx), v.Tournament), user, h.Div{
			Data: h.Data{"refresh": "#tournament"},
			Ext: m.Attrs(
				htmx.Attrs{Ext: "sse"},
				htmx.SSE{Connect: tournamentURL(v.Tournament.ID, "/events")},
			),
		}.With(
			TournamentBody(v, failed),
		))
	})
}

// TournamentBody is the part of the tournament page that the server replaces on changes.
func TournamentBody(v service.TournamentView, failed Alert) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var lobbyView m.Component = m.Fragment()
		if !v.Started && !v.Tournament.Aborted() {
			lobbyView = h.Div{Class: "mb-6"}.With(lobbyPanel(ctx, tournamentLobby(t, v)))
		}
		var winner m.Component = m.Fragment()
		if v.State.Over {
			var duration m.Component = m.Fragment()
			if d := v.Time.Duration(); d > 0 {
				duration = h.Div{Class: "mt-1 font-semibold tabular-nums", Text: t.Duration(clock(d))}
			}
			winner = h.Div{
				Class: "mb-6 rounded-3xl bg-gradient-to-r from-amber-300 to-amber-500 px-5 py-4 text-center text-pub-950 shadow-lg shadow-amber-500/30",
			}.With(
				h.Div{
					Class: "font-display text-4xl font-extrabold uppercase",
					Text:  t.WinsTournament(tournamentPlayerName(ctx, v, *v.State.WinnerID)),
				},
				duration,
			)
		}
		var results m.Component = m.Fragment()
		if v.Started {
			var schedule m.Component
			if v.Tournament.Format == tournament.Knockout {
				schedule = bracket(ctx, v)
			} else {
				schedule = m.Fragment(
					standings(ctx, v),
					roundRobinMatches(ctx, v),
				)
			}
			results = m.Fragment(
				schedule,
				tournamentStats(ctx, v),
			)
		}
		var leave m.Component = m.Fragment()
		if !v.Invited && !v.HasLeft && !v.State.Over && !v.Tournament.Aborted() {
			leave = h.Form{
				Method: h.MethodPost,
				Action: tournamentURL(v.Tournament.ID, "/leave"),
				Data:   h.Data{"confirm": t.LeaveTournamentConfirm()},
			}.With(
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnDanger, btnSmall), Text: t.LeaveTournament()},
			)
		}
		return h.Div{
			ID: "tournament",
			Ext: m.Attrs(
				htmx.Attrs{Swap: htmx.OuterHTML},
				htmx.SSE{Swap: "tournament"},
			),
		}.With(
			h.Div{Class: "mb-5 flex flex-wrap items-end justify-between gap-2"}.With(
				h.Div{}.With(
					h.H1{
						Class: "font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream sm:text-5xl",
						Text:  formatName(t, v.Tournament.Format),
					},
					h.P{Class: "mt-1 text-white/60"}.With(
						h.Text(modeLabel(t, v.Tournament.Settings)),
						h.Text(" "),
						h.Text("· "),
						h.Text(t.PlayerCount(len(v.Players))),
					),
				),
				tournamentBadge(t, v),
			),
			alert(failed),
			m.If(v.HasLeft, h.Div{
				Class: "mb-4 rounded-2xl border border-white/15 bg-pub-800 px-4 py-3 text-white/70",
				Role:  "status",
				Text:  t.YouLeftTournament(),
			}),
			lobbyView,
			winner,
			h.Div{Class: "flex flex-col gap-6"}.With(
				results,
				leave,
			),
		)
	})
}

func tournamentBadge(t Texts, v service.TournamentView) m.Component {
	switch {
	case v.Tournament.Aborted():
		return statusBadge(t.StatusAborted(), "bg-white/10 text-white/50")
	case !v.Started:
		return statusBadge(t.StatusWaiting(), "bg-amber-400/20 text-amber-300")
	case v.State.Over:
		return statusBadge(t.StatusOver(), "bg-board-cream/15 text-board-cream")
	default:
		return statusBadge(t.StatusRunning(), "bg-board-green/25 text-emerald-300")
	}
}

// bracket shows the knockout bracket, one column per round.
func bracket(ctx context.Context, v service.TournamentView) m.Component {
	t := T(ctx)
	var rounds []m.Component
	for r := 1; r <= v.State.Rounds; r++ {
		var matches []m.Component
		for _, match := range v.State.Matches {
			if match.Round != r {
				continue
			}
			matches = append(matches, matchCard(ctx, v, match))
		}
		rounds = append(rounds, h.Div{Class: "flex w-60 flex-col"}.With(
			h.Div{Class: labelClass, Text: t.RoundName(v.State.Rounds, r)},
			h.Div{Class: "flex flex-1 flex-col justify-around gap-3"}.With(matches...),
		),
		)
	}
	return panelSection("").With(
		sectionTitle(t.Bracket()),
		h.Div{Class: "-mx-2 overflow-x-auto px-2 pb-2"}.With(
			h.Div{Class: "flex min-w-max gap-4"}.With(rounds...),
		),
	)
}

// matchCard shows a match with its players, the score and what can be done with it.
func matchCard(ctx context.Context, v service.TournamentView, match tournament.Match) m.Component {
	t := T(ctx)
	var players []m.Component
	for j, id := range match.PlayerIDs {
		var name m.Component
		if id != 0 {
			name = m.Fragment(
				h.Text(tournamentPlayerName(ctx, v, id)),
				leftTag(t, v, id),
			)
		} else if match.Bye {
			name = h.Text(t.Bye())
		} else {
			name = h.Text(t.Open())
		}
		var score m.Component = m.Fragment()
		if match.Result != nil && !match.Result.Walkover {
			score = h.Span{Class: "font-display text-xl tabular-nums", Text: strconv.Itoa(match.Result.Score[j])}
		}
		players = append(players, h.Div{
			Class: h.Classes(
				"flex items-center justify-between gap-2 rounded-lg px-2 py-1",
				h.ClassIf(id != 0 && match.Winner() == id, "bg-amber-400/15 font-bold text-amber-200"),
			),
		}.With(
			h.Span{Class: h.Classes("truncate", h.ClassIf(id == 0, "text-white/30 italic"))}.With(name),
			score,
		),
		)
	}
	return h.Div{
		Class: h.Classes(
			"rounded-2xl border bg-pub-800 p-2",
			h.ClassIf(v.MayStart(match), "border-board-green/60"),
			h.ClassIf(!v.MayStart(match), "border-white/10"),
		),
	}.With(
		m.Fragment(players...),
		matchAction(t, v, match),
	)
}

// leftTag marks a player who left the tournament.
func leftTag(t Texts, v service.TournamentView, playerID int64) m.Component {
	return m.If(leftTournament(v, playerID), h.Span{Class: "ml-1 text-xs font-semibold uppercase tracking-widest text-white/40", Text: t.PlayerLeft()})
}

// matchAction starts the game of a match or links to it; a match decided without a game
// (walkover) says so.
func matchAction(t Texts, v service.TournamentView, match tournament.Match) m.Component {
	switch {
	case v.MayStart(match):
		return h.Form{
			Method: h.MethodPost,
			Action: tournamentURL(v.Tournament.ID, "/matches/"+strconv.Itoa(match.Index)),
			Class:  "mt-1",
		}.With(
			h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnPrimary, btnSmall, "w-full"), Text: t.StartGame()},
		)
	case match.Result != nil && match.Result.Walkover:
		return h.Div{Class: "mt-1 text-center text-sm text-white/50", Text: t.Walkover()}
	case match.Result != nil && !match.Result.Over:
		return h.A{
			Href:  gameURL(match.Result.GameID, ""),
			Class: h.Classes("mt-1 block text-center text-sm", linkClass),
			Text:  t.RunningToGame(),
		}
	case match.Result != nil:
		return h.A{
			Href:  gameURL(match.Result.GameID, ""),
			Class: "mt-1 block text-center text-sm text-white/50 hover:text-white/80",
			Text:  t.ToGame(),
		}
	}
	return m.Fragment()
}

// standings shows the table of a round-robin tournament.
func standings(ctx context.Context, v service.TournamentView) m.Component {
	t := T(ctx)
	var rows []m.Component
	for i, s := range v.State.Standings {
		rows = append(rows, h.Tr{Class: h.ClassIf(v.State.WinnerID != nil && *v.State.WinnerID == s.PlayerID, "font-bold text-amber-200")}.With(
			h.Td{Class: "py-2 tabular-nums text-white/50", Text: strconv.Itoa(i + 1)},
			h.Td{Class: "py-2"}.With(
				h.Text(tournamentPlayerName(ctx, v, s.PlayerID)),
				leftTag(t, v, s.PlayerID),
			),
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Played)},
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Won)},
			h.Td{Class: "py-2 text-right tabular-nums"}.With(
				h.Text(strconv.Itoa(s.For)),
				h.Text(":"),
				h.Text(strconv.Itoa(s.Against)),
			),
			h.Td{Class: "py-2 text-right tabular-nums", Text: signed(s.For - s.Against)},
		),
		)
	}
	return panelSection("").With(
		sectionTitle(t.Table()),
		h.Div{Class: "overflow-x-auto"}.With(
			h.Table{Class: "w-full text-left"}.With(
				h.Thead{Class: "text-xs uppercase tracking-widest text-white/50"}.With(
					h.Tr{}.With(
						h.Th{Class: "py-2 font-semibold", Text: "#"},
						h.Th{Class: "py-2 font-semibold", Text: t.Player()},
						h.Th{Class: "py-2 text-right font-semibold", Text: t.Games()},
						h.Th{Class: "py-2 text-right font-semibold", Text: t.Wins()},
						h.Th{Class: "py-2 text-right font-semibold", Text: scoreUnit(t, v.Tournament.Settings)},
						h.Th{Class: "py-2 text-right font-semibold", Text: t.Difference()},
					),
				),
				h.Tbody{Class: "divide-y divide-white/5"}.With(rows...),
			),
		),
		h.P{Class: hintClass, Text: t.TieBreakHint(scoreUnit(t, v.Tournament.Settings))},
	)
}

// roundRobinMatches lists the matches of a round-robin tournament by round.
func roundRobinMatches(ctx context.Context, v service.TournamentView) m.Component {
	t := T(ctx)
	var rounds []m.Component
	for r := 1; r <= v.State.Rounds; r++ {
		var matches []m.Component
		for _, match := range v.State.Matches {
			if match.Round != r {
				continue
			}
			matches = append(matches, matchCard(ctx, v, match))
		}
		rounds = append(rounds, h.Div{Class: "flex flex-col gap-2"}.With(
			h.Div{Class: labelClass, Text: t.RoundN(r)},
			m.Fragment(matches...),
		),
		)
	}
	return panelSection("").With(
		sectionTitle(t.Games()),
		h.Div{Class: "grid gap-4 sm:grid-cols-2 lg:grid-cols-3"}.With(rounds...),
	)
}

// tournamentStats shows each player's statistics over the finished games of the tournament.
func tournamentStats(ctx context.Context, v service.TournamentView) m.Component {
	t := T(ctx)
	var headings m.Component
	switch v.Tournament.Settings.Mode {
	case game.ModeX01:
		headings = m.Fragment(
			h.Th{Class: "py-2 text-right font-semibold", Text: t.Average3()},
			h.Th{Class: "py-2 text-right font-semibold", Text: t.Highest()},
			h.Th{Class: "py-2 text-right font-semibold", Text: "180"},
			h.Th{Class: "py-2 text-right font-semibold", Text: t.Finish()},
		)
	case game.ModeCricket:
		headings = h.Th{Class: "py-2 text-right font-semibold", Text: t.MPR()}
	default:
		headings = h.Th{Class: "py-2 text-right font-semibold", Text: t.HitRate()}
	}
	return panelSection("").With(
		sectionTitle(t.Statistics()),
		h.Div{Class: "overflow-x-auto"}.With(
			h.Table{Class: "w-full text-left"}.With(
				h.Thead{Class: "text-xs uppercase tracking-widest text-white/50"}.With(
					h.Tr{}.With(
						h.Th{Class: "py-2 font-semibold", Text: t.Player()},
						h.Th{Class: "py-2 text-right font-semibold", Text: t.Games()},
						h.Th{Class: "py-2 text-right font-semibold", Text: t.Wins()},
						h.Th{Class: "py-2 text-right font-semibold", Text: t.Legs()},
						m.If(v.Tournament.Settings.Sets > 1, h.Th{Class: "py-2 text-right font-semibold", Text: t.Sets()}),
						headings,
						h.Th{Class: "py-2 text-right font-semibold", Text: t.BestLeg()},
					),
				),
				h.Tbody{Class: "divide-y divide-white/5"}.With(
					m.For(v.Stats, func(s stats.Summary) m.Component {
						return tournamentStatsRow(ctx, v, s)
					}),
				),
			),
		),
		h.P{Class: hintClass, Text: t.TournamentStatsHint()},
	)
}

func tournamentStatsRow(ctx context.Context, v service.TournamentView, s stats.Summary) m.Component {
	t := T(ctx)
	var cells m.Component = m.Fragment()
	switch v.Tournament.Settings.Mode {
	case game.ModeX01:
		cells = m.Fragment(
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.X01.Games)},
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.X01.Wins)},
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.X01.Legs)},
			m.If(v.Tournament.Settings.Sets > 1, h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.X01.Sets)}),
			h.Td{Class: "py-2 text-right tabular-nums", Text: orDash(s.X01.Darts > 0, t.Decimal(s.X01.Average))},
			h.Td{
				Class: "py-2 text-right tabular-nums",
				Text:  orDash(s.X01.Darts > 0, strconv.FormatUint(s.X01.HighestTurn, 10)),
			},
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.X01.Turns.Of180())},
			h.Td{
				Class: "py-2 text-right tabular-nums",
				Text:  orDash(s.X01.HighestCheckout > 0, strconv.FormatUint(s.X01.HighestCheckout, 10)),
			},
			h.Td{Class: "py-2 text-right tabular-nums", Text: orDash(s.X01.BestLeg > 0, strconv.Itoa(s.X01.BestLeg))},
		)
	case game.ModeCricket:
		cells = m.Fragment(
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Cricket.Games)},
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Cricket.Wins)},
			h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Cricket.Legs)},
			m.If(v.Tournament.Settings.Sets > 1, h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Cricket.Sets)}),
			h.Td{Class: "py-2 text-right tabular-nums", Text: orDash(s.Cricket.Darts > 0, t.Decimal(s.Cricket.MPR))},
			h.Td{Class: "py-2 text-right tabular-nums", Text: orDash(s.Cricket.BestLeg > 0, strconv.Itoa(s.Cricket.BestLeg))},
		)
	case game.ModeSegmentTraining:
		cells = targetTournamentStats(t, s.SegmentTraining, v.Tournament.Settings.Sets > 1)
	}
	return h.Tr{}.With(
		h.Td{Class: "py-2", Text: displayName(ctx, s.Player)},
		cells,
	)
}

// tournamentList lists tournaments, e.g. the recent ones on the start page.
func tournamentList(t Texts, views []service.TournamentView) m.Component {
	return h.Ul{Class: "-mx-2 flex flex-col gap-1"}.With(
		m.For(views, func(v service.TournamentView) h.Li {
			return h.Li{}.With(
				h.A{Href: tournamentURL(v.Tournament.ID, ""), Class: "block rounded-2xl px-3 py-2.5 transition hover:bg-white/5"}.With(
					h.Div{Class: "flex items-center justify-between gap-2"}.With(
						h.Span{Class: "font-display text-xl font-semibold uppercase"}.With(
							h.Text("🏆 "),
							h.Text(formatName(t, v.Tournament.Format)),
						),
						tournamentBadge(t, v),
					),
					h.Div{Class: "text-sm text-white/50"}.With(
						h.Text(modeLabel(t, v.Tournament.Settings)),
						h.Text(" "),
						h.Text("· "),
						h.Text(t.PlayerCount(len(v.Players))),
					),
				),
			)
		}),
	)
}

func targetTournamentStats(t Texts, s stats.TargetStats, sets bool) m.Component {
	return m.Fragment(
		h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Games)},
		h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Wins)},
		h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Legs)},
		m.If(sets, h.Td{Class: "py-2 text-right tabular-nums", Text: strconv.Itoa(s.Sets)}),
		h.Td{Class: "py-2 text-right tabular-nums", Text: orDash(s.Darts > 0, t.Percent(s.HitRate))},
		h.Td{Class: "py-2 text-right tabular-nums", Text: orDash(s.BestLeg > 0, strconv.Itoa(s.BestLeg))},
	)
}
