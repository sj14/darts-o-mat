package controller

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestFrenchLanguageChoice(t *testing.T) {
	t.Parallel()
	site := newBotSite(t)
	// The browser chooses French until the account has an explicit preference.
	check := func(browser, lang, label string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Language", browser)
		req.AddCookie(site.cookie)
		resp := httptest.NewRecorder()
		site.h.ServeHTTP(resp, req)
		for _, want := range []string{`lang="` + lang + `"`, label, `value="fr"`, "Français", "🇫🇷"} {
			if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), want) {
				t.Errorf("Accept-Language %q: status %d, missing %q", browser, resp.Code, want)
			}
		}
	}
	check("fr-CA,fr;q=0.9", "fr", "Nouvelle partie")
	for _, language := range []string{"de", "fr"} {
		resp := site.do(http.MethodPost, "/language", url.Values{"language": {language}})
		if resp.Code != http.StatusSeeOther {
			t.Fatalf("setting language %q: status %d", language, resp.Code)
		}
	}
	// A later request reads the saved French preference despite a German browser.
	check("de-DE", "fr", "Nouvelle partie")
}
