package view

import (
	"maps"
	"net/url"
	"slices"
	"strconv"
)

// Tailwind classes shared by the pages. They are written out in full here, so Tailwind
// finds them when scanning the Go files (see tailwind.css).
const (
	btnBase      = "inline-flex items-center justify-center gap-2 rounded-xl px-4 py-2.5 font-semibold transition active:scale-95 disabled:opacity-40"
	btnPrimary   = btnBase + " bg-board-green text-white shadow-lg shadow-board-green/25 hover:brightness-110"
	btnAccent    = btnBase + " bg-amber-400 text-pub-950 shadow-lg shadow-amber-400/20 hover:bg-amber-300"
	btnSecondary = btnBase + " border border-white/15 text-white/80 hover:bg-white/10"
	btnDanger    = btnBase + " border border-board-red/50 text-red-300 hover:bg-board-red/20"
	btnSmall     = "px-3 py-1.5 text-sm"
	btnLarge     = "px-6 py-3 font-display text-2xl uppercase"

	inputClass = "w-full rounded-xl border border-white/10 bg-pub-950/70 px-4 py-2.5 text-white placeholder-white/30 outline-none transition focus:border-board-green focus:ring-2 focus:ring-board-green/40"
	labelClass = "mb-2 block text-xs font-semibold uppercase tracking-widest text-white/50"
	hintClass  = "mt-1.5 text-sm text-white/50"
	linkClass  = "font-semibold text-emerald-300 underline-offset-4 hover:underline"
)

// Alert is an error message, with a link to the game or tournament it is about if there
// is one, and maybe the offer to leave it and send the form again (Retry).
type Alert struct {
	Text       string
	Game       int64
	Tournament int64
	Retry      *Retry
}

// Retry offers to leave the game or tournament of an Alert, where a player of the account
// has their seat (service.PlayerBusyError), and to send the form that failed again, with
// the values it sent; the form's handler leaves first (leave_game, leave_tournament).
type Retry struct {
	Action  string     // where the form went
	Form    url.Values // what it sent
	Confirm string     // the question before leaving, like that of the button to leave
}

// hiddenField is a hidden field of a form.
type hiddenField struct {
	name, value string
}

// retryFields are the hidden fields of the alert's Retry: the values the form sent, in a
// fixed order, and the game or tournament to leave first.
func (a Alert) retryFields() []hiddenField {
	var fields []hiddenField
	for _, name := range slices.Sorted(maps.Keys(a.Retry.Form)) {
		if name == "leave_game" || name == "leave_tournament" {
			continue
		}
		for _, value := range a.Retry.Form[name] {
			fields = append(fields, hiddenField{name, value})
		}
	}
	if a.Game != 0 {
		return append(fields, hiddenField{"leave_game", strconv.FormatInt(a.Game, 10)})
	}
	return append(fields, hiddenField{"leave_tournament", strconv.FormatInt(a.Tournament, 10)})
}
