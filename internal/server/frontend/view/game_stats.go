package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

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
			))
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
				h.Td{Class: "py-2 text-right", Text: strconv.Itoa(ps.Stats.Darts) + " / " + strconv.Itoa(ps.Stats.Marks)},
				h.Td{Class: "py-2 text-right", Text: t.Decimal(ps.Stats.MPR)},
			))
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
			))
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
	title, label := t.ThumbDown(), "👎"
	if up {
		title, label = t.ThumbUp(), "👍"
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
		Text: label,
	}
}
