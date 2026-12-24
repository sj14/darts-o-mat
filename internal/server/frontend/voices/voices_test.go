package voices

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestLocalPacks(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if len(Load(filepath.Join(dir, "absent")).Voices) != 0 {
		t.Fatal("voices without a directory")
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"test-club", "broken", "escape", "partial"} {
		if err := os.Mkdir(filepath.Join(dir, id), 0700); err != nil {
			t.Fatal(err)
		}
		write(id+"/voice.json", `{"name":"Club","language":"en"}`)
		write(id+"/checkout.mp3", "ID3prefix")
	}
	write("partial/40.mp3", "ID3forty")
	write("partial/mark.mp3", "ID3mark")
	write("partial/marks.mp3", "ID3marks")
	write("escape/leg.mp3", "ID3leg")
	write("test-club/180.mp3", "ID3maximum")
	write("test-club/other.mp3", "private")
	if err := os.Symlink("../test-club/180.mp3", filepath.Join(dir, "escape/180.mp3")); err != nil {
		t.Fatal(err)
	}
	lib := Load(dir)
	if len(lib.Voices) != 2 || lib.Voices[0].ID != "partial" || lib.Voices[1].ID != "test-club" {
		t.Fatalf("loaded %v", lib.Voices)
	}
	if got := fmt.Sprint(lib.Voices[0].Keys); got != "[40 checkout mark marks]" {
		t.Errorf("preview and available clips: %s", got)
	}
	get := func(path, tag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/voices/"+path, nil)
		req.Header.Set("If-None-Match", tag)
		w := httptest.NewRecorder()
		http.StripPrefix("/voices/", lib).ServeHTTP(w, req)
		return w
	}
	for _, path := range []string{"escape/180", "broken/checkout", "partial/180", "test-club/voice.json", "test-club/other"} {
		if w := get(path, ""); w.Code != http.StatusNotFound {
			t.Errorf("%s returned %d", path, w.Code)
		}
	}
	if get("partial/40", "").Body.String() != "ID3forty" || get("partial/checkout", "").Body.String() != "ID3prefix" {
		t.Fatal("partial pack missing checkout clips")
	}
	const path = "test-club/180"
	w := get(path, "")
	if w.Body.String() != "ID3maximum" || w.Header().Get("Content-Type") != "audio/mpeg" {
		t.Fatal(w.Result())
	}
	tag := w.Header().Get("ETag")
	if get(path, tag).Code != http.StatusNotModified {
		t.Error("unchanged clip was not cached")
	}
	write(path+".mp3", "ID3replacement")
	lib = Load(dir)
	if get(path, tag).Body.String() != "ID3replacement" {
		t.Error("stale clip after restart")
	}
}

func TestPackFormats(t *testing.T) {
	t.Parallel()
	ogg := func(signature string) string {
		header := make([]byte, 28)
		copy(header, "OggS")
		header[26], header[27] = 1, byte(len(signature))
		return string(header) + signature
	}
	opus, vorbis := ogg("OpusHead"), ogg("\x01vorbis")
	for _, tc := range []struct{ ext, header, lastExt, lastHeader, want string }{
		{".mp3", "\xff\xfb\x90\x00", ".mp3", "ID3", "audio/mpeg"},
		{".ogg", vorbis, ".ogg", vorbis, "audio/ogg; codecs=vorbis"},
		{".ogg", opus, ".ogg", opus, "audio/ogg; codecs=opus"},
		{".opus", opus, ".opus", opus, "audio/ogg; codecs=opus"},
		{".ogg", opus, ".ogg", vorbis, ""},
		{".ogg", opus, ".mp3", "ID3", ""},
		{".opus", vorbis, ".opus", vorbis, ""},
		{".ogg", opus, ".ogg", "OggS", ""},
	} {
		files := fstest.MapFS{"voice.json": {Data: []byte(`{"name":"Club","language":"en"}`)}}
		for _, key := range []string{"leg", "set", "match", "bust"} {
			files[key+tc.ext] = &fstest.MapFile{Data: []byte(tc.header)}
		}
		for i := 0; i < 180; i++ {
			files[fmt.Sprint(i)+tc.ext] = &fstest.MapFile{Data: []byte(tc.header)}
		}
		files["180"+tc.lastExt] = &fstest.MapFile{Data: []byte(tc.lastHeader)}
		lib := Library{clips: make(map[string]clip)}
		err := lib.add("club", files)
		if tc.want == "" {
			if err == nil || len(lib.clips) != 0 || len(lib.Voices) != 0 {
				t.Errorf("published invalid pack: %q", tc)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		http.StripPrefix("/voices/", lib).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/voices/club/180", nil))
		if got := w.Header().Get("Content-Type"); got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}
