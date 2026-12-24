// Package voices loads X01 caller packs once at server startup.
package voices

import (
	"bytes"
	"crypto/sha256"
	"embed"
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

//go:embed bundled
var bundled embed.FS

var validID = regexp.MustCompile(`^[a-z0-9-]+$`)

type Voice struct {
	ID       string `json:"-"`
	Name     string `json:"name"`
	Language string `json:"language"`
}

type Library struct {
	Voices []Voice
	clips  map[string][]byte
}

func Load(dir string) Library {
	lib := Library{clips: make(map[string][]byte)}
	packs, err := fs.ReadDir(bundled, "bundled")
	if err != nil {
		log.Printf("bundled voices: %v", err)
	}
	for _, pack := range packs {
		if pack.IsDir() {
			files, err := fs.Sub(bundled, "bundled/"+pack.Name())
			if err != nil {
				log.Printf("bundled voice %s: %v", pack.Name(), err)
				continue
			}
			lib.register(pack.Name(), files)
		}
	}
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
		lib.register(entry.Name(), root.FS())
		root.Close()
	}
	return lib
}

func (lib *Library) register(id string, files fs.FS) {
	if err := lib.add(id, files); err != nil {
		log.Printf("skipping voice %q: %v", id, err)
	}
}

func (lib *Library) add(id string, files fs.FS) error {
	if !validID.MatchString(id) {
		return errors.New("expected lowercase letters, digits or hyphens")
	}
	if _, exists := lib.clips[id+"/0.mp3"]; exists {
		return errors.New("duplicate voice ID")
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
	names := []string{"bust.mp3", "leg.mp3", "set.mp3", "match.mp3"}
	for score := 0; score <= 180; score++ {
		names = append(names, fmt.Sprintf("%d.mp3", score))
	}
	// Publish only complete packs. Keep a snapshot so a replacement on disk
	// cannot change what is served halfway through a game.
	clips := make(map[string][]byte)
	for _, name := range names {
		info, err := fs.Stat(files, name)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("%s must be a non-empty regular file", name)
		}
		clip, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		clips[id+"/"+name] = clip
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
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(clip)))
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, r.URL.Path, time.Time{}, bytes.NewReader(clip))
}
