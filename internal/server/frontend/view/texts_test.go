package view

import (
	"slices"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/i18n"
)

// sameAsEnglish lists texts intentionally identical to English in each language.
var sameAsEnglish = map[i18n.Lang][]string{
	i18n.German: {
		"NavBoards", "AroundTheClock", "Cricket", "CricketStandard", "CricketCutThroat", "CricketFifteenToTwenty", "CricketTenToTwenty", "FormMPR", "MPR", "Marks", "SetN", "LegN", "Checkout", "Single", "Triple", "Bull", "Bullseye", "Darts",
		"Board", "ColorName", "Difference", "Finish", "Legs", "Name", "Server", "Sets", "ProjectPage", "AdminTitle", "AdminsTitle", "AccountsTitle", "AdminBadge",
		"PresenceOnline", "PresenceOffline", "DisciplineStandard", "Bot", "Shanghai", "Live",
	},
	i18n.French: {
		"AdminTitle", "Bull", "Bullseye", "ColorName", "Cricket", "CricketCutThroat", "CricketFifteenToTwenty", "CricketStandard", "CricketTenToTwenty", "Difference", "DisciplineStandard", "Disciplines", "Double", "FormMPR", "GameFormat", "Incognito", "Invitations", "MPR", "Points", "ProjectPageURL", "SetN", "Sets", "Shanghai", "Triple",
	},
}

// complete are the languages that must have every text translated; for the others the
// test only lists what is missing (and falls back to English).
var complete = []i18n.Lang{i18n.German, i18n.French}

// TestTranslations calls every text in every language and compares it with English: a
// text that comes out the same isn't translated yet.
func TestTranslations(t *testing.T) {
	t.Parallel()
	en := textsOf(i18n.English)
	if empty := i18n.Empty(en); len(empty) > 0 {
		t.Errorf("English texts are empty: %v", empty)
	}
	for _, lang := range i18n.Supported[1:] {
		missing := i18n.Untranslated(en, textsOf(lang), sameAsEnglish[lang])
		switch {
		case len(missing) > 0 && slices.Contains(complete, lang):
			t.Errorf("%s: not translated: %v", lang, missing)
		case len(missing) > 0:
			t.Logf("%s: not translated yet (English instead): %v", lang, missing)
		}
	}
}

func TestFrenchFormatting(t *testing.T) {
	t.Parallel()
	texts := textsOf(i18n.French)
	for _, tc := range []struct{ got, want string }{
		{texts.Decimal(12.5), "12,5"},
		{texts.Percent(0.125), "13 %"},
		{texts.Date(time.Date(2026, time.December, 23, 12, 0, 0, 0, time.Local)), "23/12/2026"},
		{texts.NDarts(0), "0 fléchette"},
		{texts.NDarts(1), "1 fléchette"},
		{texts.NDarts(2), "2 fléchettes"},
		{texts.BotMPR(1.5), "≈ 1,5 MPR"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
}
