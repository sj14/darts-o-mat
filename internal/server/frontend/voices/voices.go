// Package voices loads caller packs once at server startup.
package voices

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var validID = regexp.MustCompile(`^[a-z0-9-]+$`)

type Voice struct {
	ID       string   `json:"-"`
	Keys     []string `json:"-"`
	Name     string   `json:"name"`
	Language string   `json:"language"`
}

type Library struct {
	Voices []Voice
	clips  map[string]clip
}

type clip struct {
	data        []byte
	contentType string
}

func Load(dir string) Library {
	lib := Library{clips: make(map[string]clip)}
	if abs, err := filepath.Abs(dir); err == nil {
		log.Printf("Local voices: %s", abs)
	}
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("local voices: %v", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		root, err := os.OpenRoot(filepath.Join(dir, entry.Name()))
		if err != nil {
			log.Printf("voice %s: %v", entry.Name(), err)
			continue
		}
		if err := lib.add(entry.Name(), root.FS()); err != nil {
			log.Printf("skipping voice %q: %v", entry.Name(), err)
		}
		root.Close()
	}
	return lib
}

// Ogg's first packet follows the page header and its segment table.
// Check the identification signature; decoding is left to the browser.
func audioType(ext string, data []byte) string {
	if ext == ".mp3" {
		if bytes.HasPrefix(data, []byte("ID3")) || len(data) >= 4 && data[0] == 0xff && data[1]&0xe6 == 0xe2 {
			return "audio/mpeg"
		}
		return ""
	}
	if len(data) < 28 || !bytes.HasPrefix(data, []byte("OggS")) {
		return ""
	}
	start := 27 + int(data[26])
	if start >= len(data) {
		return ""
	}
	packet := data[start:]
	if bytes.HasPrefix(packet, []byte("OpusHead")) {
		return "audio/ogg; codecs=opus"
	}
	if ext == ".ogg" && bytes.HasPrefix(packet, []byte("\x01vorbis")) {
		return "audio/ogg; codecs=vorbis"
	}
	return ""
}

func (lib *Library) add(id string, files fs.FS) error {
	if !validID.MatchString(id) {
		return errors.New("expected lowercase letters, digits or hyphens")
	}
	data, err := fs.ReadFile(files, "voice.json")
	if err != nil {
		return err
	}
	voice := Voice{ID: id}
	if err := json.Unmarshal(data, &voice); err != nil {
		return fmt.Errorf("voice.json: %w", err)
	}
	if strings.TrimSpace(voice.Name) == "" || strings.TrimSpace(voice.Language) == "" {
		return errors.New("voice.json needs a name and language")
	}
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return err
	}
	var ext string
	for _, entry := range entries {
		suffix := filepath.Ext(entry.Name())
		if suffix != ".mp3" && suffix != ".ogg" && suffix != ".opus" {
			continue
		}
		if ext != "" && ext != suffix {
			return fmt.Errorf("mixed file extensions: %s and %s", ext, suffix)
		}
		ext = suffix
	}
	if ext == "" {
		return errors.New("expected .mp3, .ogg or .opus clips")
	}
	// Prefer a high score for the preview, falling back to any standalone call.
	var keys []string
	for score := 180; score >= 0; score-- {
		keys = append(keys, fmt.Sprint(score))
	}
	keys = append(keys, "bust", "leg", "set", "match", "checkout", "mark", "marks")
	clips := make(map[string]clip)
	var format string
	for _, key := range keys {
		name := key + ext
		info, err := fs.Stat(files, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("%s must be a non-empty regular file", name)
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		kind := audioType(ext, data)
		if kind == "" {
			return fmt.Errorf("%s: unsupported audio header", name)
		}
		if format != "" && format != kind {
			return fmt.Errorf("%s: got %s, expected %s", name, kind, format)
		}
		format = kind
		voice.Keys = append(voice.Keys, key)
		clips[id+"/"+key] = clip{data, kind}
	}
	if len(voice.Keys) == 0 {
		return errors.New("no caller clips found")
	}
	switch voice.Keys[0] {
	case "checkout", "mark", "marks":
		return errors.New("expected at least one score, bust or win clip")
	}
	lib.Voices = append(lib.Voices, voice)
	maps.Copy(lib.clips, clips)
	return nil
}

func (lib Library) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	clip, ok := lib.clips[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", clip.contentType)
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(clip.data)))
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, r.URL.Path, time.Time{}, bytes.NewReader(clip.data))
}
