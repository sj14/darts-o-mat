package voices

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalPacks(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	initial := Load(filepath.Join(dir, "absent"))
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"test-club", "broken", "escape"} {
		if err := os.Mkdir(filepath.Join(dir, id), 0700); err != nil {
			t.Fatal(err)
		}
		write(id+"/voice.json", `{"name":"Club","language":"en"}`)
		for _, key := range []string{"leg", "set", "match", "bust"} {
			write(id+"/"+key+".mp3", key)
		}
		for score := 0; score < 180; score++ {
			write(fmt.Sprintf("%s/%d.mp3", id, score), fmt.Sprint(score))
		}
	}
	write("test-club/180.mp3", "maximum")
	write("test-club/other.mp3", "private")
	if err := os.Symlink("../test-club/180.mp3", filepath.Join(dir, "escape/180.mp3")); err != nil {
		t.Fatal(err)
	}
	lib := Load(dir)
	if len(lib.Voices) != len(initial.Voices)+1 || lib.Voices[len(initial.Voices)].ID != "test-club" {
		t.Fatalf("loaded %v", lib.Voices)
	}
	if err := lib.add("test-club", os.DirFS(filepath.Join(dir, "test-club"))); err == nil {
		t.Error("accepted a duplicate ID")
	}
	get := func(path, tag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/voices/"+path, nil)
		req.Header.Set("If-None-Match", tag)
		w := httptest.NewRecorder()
		http.StripPrefix("/voices/", lib).ServeHTTP(w, req)
		return w
	}
	for _, path := range []string{"escape/180.mp3", "broken/leg.mp3", "test-club/voice.json", "test-club/other.mp3"} {
		if w := get(path, ""); w.Code != http.StatusNotFound {
			t.Errorf("%s returned %d", path, w.Code)
		}
	}
	const path = "test-club/180.mp3"
	w := get(path, "")
	if w.Body.String() != "maximum" || w.Header().Get("Content-Type") != "audio/mpeg" {
		t.Fatal(w.Result())
	}
	tag := w.Header().Get("ETag")
	if get(path, tag).Code != http.StatusNotModified {
		t.Error("unchanged clip was not cached")
	}
	write(path, "replacement")
	lib = Load(dir)
	if get(path, tag).Body.String() != "replacement" {
		t.Error("stale clip after restart")
	}
}
