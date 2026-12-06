package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Suggestion is a preset that fits a file, with how well (0 to 100) and why
type Suggestion struct {
	Preset string
	Score  float64
	Why    []string
}

func (s *Suggestion) add(score float64, why string) {
	s.Score += score
	s.Why = append(s.Why, why)
}

// share of the energy of two bands of the spectrum, in dB under the whole
func addDB(a, b float64) float64 { return 10 * math.Log10(math.Pow(10, a/10)+math.Pow(10, b/10)) }

// Voice says whether the file looks like a voice, the weak guess it is (a file cannot be heard): one or two channels the same, the energy in the range of the voice (120 to 900 Hz) and
// very little above 5 kHz or under 40 Hz, and pauses in it
func (f Features) Voice() bool {
	top := addDB(f.Spectrum[5], f.Spectrum[6])
	return f.Seconds >= 3 && f.Correlation >= 0.98 && f.Spectrum[2] >= -4 && top <= -20 && f.Spectrum[0] <= -30 && f.Pauses >= 0.08 && !f.Loop
}

// Suggest ranks the presets that fit where a file will be heard (the first list, best first) and names what the file needs in its sound (the second)
func Suggest(f Features) (purpose, character []Suggestion) {
	st := f.Stats
	byName := map[string]*Suggestion{}
	get := func(name string) *Suggestion {
		if byName[name] == nil {
			byName[name] = &Suggestion{Preset: name}
		}
		return byName[name]
	}
	loudest := st.Short
	_ = loudest
	over := st.TruePeak > -0.1

	switch {
	case f.Seconds < 3 && !f.Loop:
		get("game-sfx").add(95, fmt.Sprintf("a short sound (%.1f s): the loudest 300 ms is what the ear takes for its level", f.Seconds))
	case f.Seconds < 10 && !f.Loop && f.Decays:
		get("game-sfx").add(80, fmt.Sprintf("a single sound that dies away (%.1f s): a hit, a chime, an effect", f.Seconds))
	case f.Seconds < 10 && !f.Loop && st.Range < 1:
		get("game-sfx").add(55, fmt.Sprintf("short (%.1f s) and even in level, it may be a sound effect", f.Seconds))
	}
	if f.Loop {
		if st.Integrated < -23 || f.Crest > 22 {
			get("game-ambience").add(85, "it loops and it is quiet or has a wide crest: ambience, nothing that stands out")
			get("game-music").add(55, "it loops")
		} else {
			get("game-music").add(85, "it loops (a loop in its smpl chunk): game music, mastered as a ring so the seam stays whole")
			get("game-ambience").add(40, "it loops")
		}
		if d := math.Abs(st.Integrated - -21); d < 1 {
			get("game-music").add(10, fmt.Sprintf("it is at %.1f LUFS already, the loudness of game-music", st.Integrated))
		}
	}
	if f.Voice() {
		get("podcast").add(80, "it looks like a voice (one image, the energy in the voice's range, little above 5 kHz, pauses): speech for a podcast or a video")
		get("voice").add(78, "it looks like a voice: dialogue for a game or a film")
	}
	long := f.Seconds >= 10
	if f.Seconds >= 3 && !long && !f.Loop && !f.Voice() && !f.Decays {
		get("streaming").add(45, "a short piece of music: the loudness the streaming services play at")
	}
	if long && !f.Loop && !f.Voice() {
		get("streaming").add(70, "a piece of music of some length: the loudness the streaming services play at")
		get("streaming-quiet").add(40, "the same for the services that go for -16")
		get("game-music").add(35, "or the music of a game")
	}
	if !f.Voice() && (st.Range >= 12 || (f.Crest >= 22 && long)) {
		get("dynamic").add(80, fmt.Sprintf("a wide range (%.0f LU, a crest of %.0f dB): only the peaks caught, the range stays", st.Range, f.Crest))
		get("streaming").add(-10, "")
	} else if st.Range >= 8 && !f.Loop && !f.Voice() {
		get("dynamic").add(55, fmt.Sprintf("a range of %.0f LU", st.Range))
	}
	if st.Integrated >= -11 && f.Crest <= 12 {
		get("safe").add(80, fmt.Sprintf("already loud (%.1f LUFS, a crest of %.0f dB): only the limiter, or a master that brings it down", st.Integrated, f.Crest))
		get("streaming").add(15, "it comes down to -14 for the services, which is the better for a master this loud")
	}
	if over {
		get("safe").add(30, fmt.Sprintf("the true peak is over 0 dB (%.1f dBTP): it clips", st.TruePeak))
	}
	if f.Seconds >= 20 && !f.Loop && !f.Voice() && st.Integrated > -18 {
		get("loud").add(25, "if it is meant to be dense and loud")
	}
	if st.Integrated < -20 && !f.Loop && long {
		get("loud").add(15, fmt.Sprintf("there is room in it (%.1f LUFS, the true peak at %.1f dB)", st.Integrated, st.TruePeak))
		get("cd").add(25, "for a CD or a 16 bit file")
	}
	if f.Channels == 1 || f.Width <= -30 {
		get("mono").add(30, "it is mono or nearly: the mono preset keeps one channel")
	}
	for _, s := range byName {
		s.Score = math.Max(0, math.Min(100, s.Score))
		var why []string
		for _, w := range s.Why {
			if w != "" {
				why = append(why, w)
			}
		}
		s.Why = why
		if s.Score > 0 {
			purpose = append(purpose, *s)
		}
	}
	slices.SortFunc(purpose, func(a, b Suggestion) int { return int(b.Score-a.Score)*1000 + strings.Compare(a.Preset, b.Preset) })
	if len(purpose) == 0 {
		purpose = []Suggestion{{Preset: "streaming", Score: 30, Why: []string{"no more to go by: the loudness most things are heard at"}}}
	}

	// what the sound needs: each is a preset that does something about it, and a measure
	if f.Seconds < 3 && !f.Loop { // a short sound has no balance to mend
		return purpose, nil
	}
	low := addDB(f.Spectrum[0], f.Spectrum[1])
	top := addDB(f.Spectrum[5], f.Spectrum[6])
	need := func(preset string, score float64, why string) {
		character = append(character, Suggestion{Preset: preset, Score: score, Why: []string{why}})
	}
	if f.Spectrum[0] >= -12 {
		need("tight-bass", 70, fmt.Sprintf("a lot of energy under 40 Hz (%.0f%% of the whole): rumble or sub, the high pass of tight-bass and its compressed lows take it in hand", 100*math.Pow(10, f.Spectrum[0]/10)))
	} else if low >= -4 {
		need("tight-bass", 60, fmt.Sprintf("heavy in the low end (%.0f%% of the energy under 120 Hz)", 100*math.Pow(10, low/10)))
	}
	if f.Channels == 2 && f.LowWidth >= -6 && f.Seconds >= 5 {
		need("tight-bass", 45, fmt.Sprintf("the lows are not in the middle (the side is %.0f dB under the mid under 150 Hz): mono lows are easier on a record, a club and a small speaker (vinyl-safe does it too)", f.LowWidth))
	}
	if f.Spectrum[4] >= -13 {
		need("tame", 65, fmt.Sprintf("a good deal in 2.5 to 5 kHz (%.0f%% of the energy): where a mix is harsh", 100*math.Pow(10, f.Spectrum[4]/10)))
	}
	if top <= -33 && f.Seconds >= 5 && !f.Voice() {
		need("open", 60, fmt.Sprintf("dull: only %.1f dB of the energy over 5 kHz (under -33): lifting the top gives it air", top))
	}
	if f.Spectrum[2]+0 < -9 && f.Spectrum[3] > -6 && !f.Voice() {
		need("warm", 40, "the energy is up in the mids and little in the 120 to 900 Hz range: warm fills the middle")
	}
	if f.Channels == 2 && f.Correlation <= 0.15 && f.Seconds >= 3 {
		need("mono", 60, fmt.Sprintf("the channels hardly agree (a correlation of %.2f): on a mono speaker or a phone parts of it can cancel, check it with the mono preset", f.Correlation))
	}
	if f.Channels == 2 && f.Width <= -30 && f.Width > -90 {
		need("wide", 30, fmt.Sprintf("narrow (the side is %.0f dB under the mid): wide gives the highs room", f.Width))
	}
	if st.Range >= 6 && st.Range < 12 && !f.Loop && f.Seconds >= 20 {
		need("glue", 35, fmt.Sprintf("a range of %.0f LU: a bus compressor holds it together a little", st.Range))
	}
	if f.Crest >= 18 && f.Seconds >= 5 {
		need("punch", 25, fmt.Sprintf("a crest of %.0f dB, transients that stand out: punch keeps them while it compresses the rest", f.Crest))
	}
	slices.SortFunc(character, func(a, b Suggestion) int { return int(b.Score) - int(a.Score) })
	return purpose, character
}

// Auto is the preset of the first suggestion
func Auto(f Features) string {
	p, _ := Suggest(f)
	return p[0].Preset
}

func (f Features) kind() string {
	switch {
	case f.Loop:
		return "a loop"
	case f.Seconds < 3:
		return "a short sound"
	case f.Voice():
		return "voice-like"
	}
	return "a piece"
}

func printSuggestions(path string, a *Audio) {
	f := Analyze(a)
	st := f.Stats
	mins, secs := int(f.Seconds)/60, math.Mod(f.Seconds, 60)
	fmt.Printf("%s: %d:%04.1f, %s, %d channel(s)\n", path, mins, secs, f.kind(), f.Channels)
	fmt.Printf("  loudness %.1f LUFS (loudest 300 ms %.1f), range %.1f LU, true peak %.1f dBTP, crest %.1f dB\n", st.Integrated, st.Short, st.Range, st.TruePeak, f.Crest)
	names := []string{"under 40 Hz", "40-120", "120-900", "0.9-2.5 kHz", "2.5-5 kHz", "5-10 kHz", "over 10 kHz"}
	line := "  where the energy is:"
	for i, n := range names {
		line += fmt.Sprintf("  %s %.0f%%", n, 100*math.Pow(10, f.Spectrum[i]/10))
	}
	fmt.Println(line)
	if f.Channels == 2 {
		fmt.Printf("  stereo: side %.0f dB under the mid, the channels agree %.2f, the lows %.0f dB\n", f.Width, f.Correlation, f.LowWidth)
	}
	purpose, character := Suggest(f)
	fmt.Println("  for where it will be heard:")
	for i, s := range purpose[:min2(4, len(purpose))] {
		fmt.Printf("    %d. %-16s %3.0f  %s\n", i+1, s.Preset, s.Score, strings.Join(s.Why, "; "))
	}
	if len(character) > 0 {
		fmt.Println("  for how it sounds:")
		seen := map[string]bool{}
		for _, s := range character {
			if seen[s.Preset] {
				continue
			}
			seen[s.Preset] = true
			fmt.Printf("    %-16s %3.0f  %s\n", s.Preset, s.Score, strings.Join(s.Why, "; "))
		}
	}
	fmt.Printf("  to try: go run ./cmd/master -preset %s %s\n", purpose[0].Preset, path)
}

func min2(a, b int) int {
	if a < b {
		return a
	}
	return b
}
