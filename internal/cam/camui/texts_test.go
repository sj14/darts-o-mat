package camui

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/i18n"
)

// sameAsEnglish lists texts intentionally identical to English in each language.
var sameAsEnglish = map[i18n.Lang][]string{
	i18n.German: {"Server", "PositionMM", "Board", "Boards"},
	i18n.French: {"PositionMM", "Zoom"},
}

// complete are the languages that must have every text translated; for the others the
// test only lists what is missing (and falls back to English).
var complete = []i18n.Lang{i18n.German, i18n.French}

// TestTranslations checks completeness like view.TestTranslations.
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

// TestLanguage checks that the pages follow the browser's language.
func TestLanguage(t *testing.T) {
	t.Parallel()
	_, srv := newUI(t)
	for lang, want := range map[string]string{
		"":               "Detection is waiting for a calibrated camera.",
		"de-DE,de;q=0.9": "Erkennung wartet auf eine kalibrierte Kamera.",
		"fr-FR,fr;q=0.9": "La détection attend une caméra calibrée.",
		"es-ES":          "Detection is waiting for a calibrated camera.",
	} {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/", nil)
		req.Header.Set("Accept-Language", lang)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(body), want) {
			t.Errorf("Accept-Language %q: %q missing", lang, want)
		}
	}
}

func TestFrenchFormatting(t *testing.T) {
	t.Parallel()
	texts := textsOf(i18n.French)
	for _, tc := range []struct{ got, want string }{
		{texts.Number(12.5, 2), "12,50"},
		{texts.NCameras(0), "(0 caméra)"},
		{texts.NCameras(1), "(1 caméra)"},
		{texts.NCameras(2), "(2 caméras)"},
		{texts.PointsSet(1, 4), "1 point placé, au moins 4 nécessaires."},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
}
