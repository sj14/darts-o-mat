# A spoken darts caller for X01

**Goal** — Announce each finished visit in a tournament voice, from a
matter-of-fact “Forty-five” to a drawn-out “One hundred and eighty!”
Generate the clips once and ship them with darts-o-mat. Playing on a local
network needs no internet connection, speech service or installed voices.

## 1. Choose the voices by ear

Start with one English and one German voice. Before generating either full
set, check that the voice and generator terms allow redistribution of the
audio in the public repository, binaries and forks, including commercial use.
Record the source, terms, required credits, model version and generation
settings alongside the clips.

Make a short listening sample in each language: zero, 45, 60, 100, 140,
180, a bust and a match win. Play it alongside the existing effects at
normal game pace. Choose the voices and delivery before producing the rest.

| Visit score | Delivery |
| --- | --- |
| 0–59 | Calm and clear |
| 60–99 | Appreciative |
| 100–139 | Excited |
| 140–179 | Strong emphasis |
| 180 | Full celebration, stretching the final syllable |

## 2. Produce and package the clips

Keep **one recording per score per voice**. The delivery is part of the
recording, so five levels of excitement cost the same as one. Use “No score”
for zero and separate clips for a bust and for winning a leg, set or match.
Keep a script mapping each clip key to its spoken text in both languages.

Trim silence, match perceived loudness and try mono MP3 at 48 kbit/s.
At 1.5 seconds on average, 181 score clips would take about 1.63 MB per
voice, or 3.26 MB for both, before special calls and file overhead. Measure
the actual packs and the server binary before and after embedding them.

Commit the compressed clips and embed them under `internal/server/frontend`
so darts-o-cam does not carry them. Serve cacheable files from the game’s
own origin. Ordinary builds need only the finished files.

## 3. Let operators add local voices

Always offer the bundled voices. Look for additional voice packs in the
server’s `voices/` directory, relative to its working directory by default.
Allow an explicit path via `-voices-dir` or `DARTS_O_MAT_VOICES_DIR`.
The default directory is optional. Log the resolved path at startup so
operators know where to put packs.

Use the same file layout and clip keys for bundled and local packs:

```text
voices/
  club-en/
    voice.json       {"name": "Club caller", "language": "en"}
    0.mp3
    1.mp3
    ...
    180.mp3
    bust.mp3
    leg.mp3
    set.mp3
    match.mp3
```

The folder name is the stable voice ID. Reserve the bundled IDs and accept
only simple IDs made of lowercase ASCII letters, digits and hyphens. Scan
once at startup. Skip invalid or incomplete packs with a log message naming
the problem. This keeps one voice throughout a match and avoids a file
watcher. A restart picks up additions and changes.

Serve only known clips of registered packs. Keep file access confined to
the pack directory, including through symlinks. Revalidate cached local
clips so replacing a recording under the same name works after restart.
For multiple replicas mount identical packs at the same path on each.

## 4. Connect calls to the game

Use the same completed visit and win information as the score overlay and
banners. Render a language-independent clip key on `#board`. Choose only
one call, in order: match, set, leg, bust, visit score. A checkout for 40
that wins the match announces the match alone. Keep bull-offs, unfinished
visits and other game modes silent.

In `sounds.js`, reuse the [sound event handling](../../internal/server/AGENTS.md#sounds)
and audio unlock. Identify a call by the visit’s final dart ID, even when
the camera fills in missing darts and reports takeout in the same update.
Announce once across the form response, live stream and takeout. Loading,
correcting and undoing must not announce an old result.

Fetch clips on demand only for the selected voice. Play through the existing
Web Audio context with separate gain controls for speech and effects.
Cancel stale requests and playback on undo, mute or a newer call. A missing
or undecodable clip must never delay play or disable effects.

## 5. Add controls and verify playback

- Offer **Off** (default), both bundled voices and all valid local voices
  by name and language beside the game’s sound controls, independent of the
  interface language. Add a preview and separate volume sliders. Remember
  the voice ID and levels per device in `localStorage`. If a saved voice
  disappears, show Off until the player selects another.
- Check startup with no directory, a valid pack alongside a broken one,
  a reserved ID and a symlink outside the pack. Verify that only registered
  clips can be downloaded and the bundled voices remain available.
- Check every call key has audio in both languages. Cover early busts,
  zero, 180 and win precedence in the view tests.
- Try manual, camera and bot visits in desktop and mobile browsers. Check
  duplicate updates, rapid undo, blocked autoplay and speech with effects
  muted. Verify that disabling the caller stops all clip requests.
- Document the controls and pack installation in the server README: locate
  the directory, copy a complete pack, restart, select it and play a preview.
  Include path and read-only mount examples for packaged and container
  installations. Document playback in the server’s sound documentation.

## Follow-up

Try “You require …” at the start of a finishable visit using the existing
checkout rules. Listen to the prefix with the score clips first: an excited
“140!” may sound wrong for a remaining score. Price a neutral set separately
before adding it or more bundled voices. Player names would require dynamic speech
and fall outside the fixed recording set.
