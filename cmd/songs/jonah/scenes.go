package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// A scene is a loop of music for a scene of the game of Jonah: its tempo, the number of bars (of four beats), the hall it plays in and its parts. A part
// is a synth, a script that plays it and what the script is told (V, see scripts/player.js); the level, pan and send are the place of it in the mix.
type part struct {
	Name, Kind, Preset, Script string
	Level, Pan, Send           float64
	V                          map[string]any
}

type scene struct {
	Name, Title string
	BPM         float64
	Bars        int
	Gain        float64 // dB, the loudness of the scene as a whole (the quiet ones are quiet)
	Hall        map[string]float64
	Parts       []part
}

// B writes a bar in a short form: `D4:3` is a note of three steps (the note and two `-`), `.:4` four rests, a word without a number is one step; a bar is sixteen steps
func B(spec string) string {
	var out []string
	for _, tok := range strings.Fields(spec) {
		i := strings.LastIndex(tok, ":")
		if i < 0 {
			out = append(out, tok)
			continue
		}
		n, err := strconv.Atoi(tok[i+1:])
		if err != nil || n < 1 {
			panic(fmt.Sprintf("a bar: %q has no length", tok))
		}
		name := tok[:i]
		out = append(out, name)
		for k := 1; k < n; k++ {
			if name == "." {
				out = append(out, ".")
			} else {
				out = append(out, "-")
			}
		}
	}
	if len(out) != 16 {
		panic(fmt.Sprintf("a bar has sixteen steps, %q has %d", spec, len(out)))
	}
	return strings.Join(out, " ")
}

// bars writes several bars
func bars(specs ...string) []string {
	out := make([]string, len(specs))
	for i, s := range specs {
		out[i] = B(s)
	}
	return out
}

// rest is a bar of nothing, and times repeats a list of bars
const rest = ".:16"

func times(n int, specs ...string) []string {
	var out []string
	for range n {
		out = append(out, bars(specs...)...)
	}
	return out
}

func mask(ones, zeros int) []int {
	var m []int
	for range ones {
		m = append(m, 1)
	}
	for range zeros {
		m = append(m, 0)
	}
	return m
}

// swell is the loudness of n bars that rises from lo to hi in the first half and falls to lo again, the same at the two ends of the loop
func swell(n int, lo, hi float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		x := float64(i) / float64(n) // 0 to 1 over the loop
		out[i] = lo + (hi-lo)*(0.5-0.5*math.Cos(2*math.Pi*x))
	}
	return out
}

func names(n int, s string) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = s
	}
	return out
}

// the Jonah motif is a rising fourth and a fall by steps: 1 4 3 2 1 (D G F E D). Every scene bends it to its own mode, and the last asks it as a question.
var scenes = []scene{
	{
		// JOPPA: the harbour, and a man who has decided to go the other way. It plays under the scene, so it is sparse and goes on for a minute: D Phrygian
		// dominant (D Eb F# G A Bb C), a plucked oud that says the motif in a phrase every few bars with long rests between, a drone that goes from D to the Eb
		// above it (the flat second, the unease), a soft frame drum that only marks some of the bars, and in the middle a bansuri (a bamboo flute) that answers
		// the motif slowly. Three parts of eight bars: the phrases, the answer, the phrases again and then a breath of nothing before the loop.
		Name: "Joppa", Title: "Joppa: the harbour", BPM: 96, Bars: 24, Gain: -2.0,
		Hall: map[string]float64{"mix": 0.3, "decay": 2.4, "size": 0.55, "damping": 0.5},
		Parts: []part{
			{Name: "oud", Kind: "waveguide", Preset: "oud", Script: "player", Level: 0.55, Pan: -0.2, Send: 0.25, V: map[string]any{"mode": "line", "vel": 0.65, "lean": 0.05, "jitter": 0.1, "seed": 1,
				"lines": bars(
					// the phrases
					"D4:3 . G4:2 F#4:2 Eb4:2 D4:2 .:4", ".:2 A4:2 Bb4:2 A4:2 G4:2 F#4:2 .:4", rest, "Eb4:4 D4:12",
					"F#4:4 G4:4 F#4:4 Eb4:4", "D4:8 .:8", rest, "A3:8 .:8",
					// the answer: a few single notes under the flute
					"D4:2 F#4:2 A4:2 .:10", rest, "G4:2 F#4:2 Eb4:2 D4:2 .:8", rest,
					"Bb4:4 A4:4 G4:4 F#4:4", rest, "Eb4:4 D4:12", rest,
					// the phrases again, and a breath
					"D4:3 . G4:2 F#4:2 Eb4:2 D4:2 .:4", ".:2 A4:2 Bb4:2 A4:2 G4:2 F#4:2 .:4", rest, rest,
					"G4:4 F#4:4 Eb4:4 D4:4", "D4:12 .:4", rest, rest)}},
			{Name: "drone", Kind: "waveguide", Preset: "celloDrone", Script: "player", Level: 0.30, Pan: 0.1, Send: 0.2, V: map[string]any{"mode": "pad", "voicing": "bass", "bass": 38, "vel": 0.45, "legato": 0.98,
				"chords": []string{"D", "D", "D", "D", "Eb", "Eb", "D", "D", "Gm", "Gm", "Eb", "Eb", "D", "D", "Eb", "D", "D", "D", "Gm", "Gm", "Eb", "D", "D", "D"}}},
			{Name: "frame", Kind: "waveguide", Preset: "frameDrum", Script: "player", Level: 0.27, Pan: 0.15, Send: 0.15, V: map[string]any{"mode": "drum", "pitch": "D2", "vel": 0.5, "lean": 0.04, "jitter": 0.1, "seed": 2,
				"lines": append(append(
					bars("o . . . . . . . . . . . o . . .", rest, "o . . . . . . . . . . . o . . .", rest, "o . . . . . . . . . . . o . . .", rest, "o . . . . . . . . . . . o . . .", rest),
					times(8, "x . . . . . o . . . . . x . . .")...),
					bars("o . . . . . . . . . . . o . . .", rest, "o . . . . . . . . . . . o . . .", rest, "o . . . . . . . . . . . o . . .", rest, rest, rest)...)}},
			{Name: "bansuri", Kind: "waveguide", Preset: "bansuri", Script: "player", Level: 0.81, Pan: 0.25, Send: 0.4, V: map[string]any{"mode": "line", "vel": 0.5, "legato": 0.97, "lean": 0.1, "jitter": 0.15, "seed": 18,
				"lines": append(append(times(8, rest),
					bars("D5:8 G5:4 F#5:4", "Eb5:8 D5:8", rest, rest, "Bb4:8 A4:8", "G4:8 F#4:8", "Eb4:12 .:4", rest)...), times(8, rest)...)}},
		},
	},
	{
		// STORM: the boat. D minor at a driving 140, sixteen bars that go round without a seam: no fill and no crash where the loop turns, the end as intense as the
		// beginning (the dynamics rise from the first bar to the middle and fall again), the harmony ending on the A that leads back to the D minor. Taiko and toms
		// for the swell, tremolo strings under a growling brass that says the motif low and then an octave up and then lower again, two strokes of a gong for
		// the lightning (in the middle, not at the turn), a little wind.
		Name: "Storm", Title: "The storm and the boat", BPM: 140, Bars: 16, Gain: 1.6,
		Hall: map[string]float64{"mix": 0.35, "decay": 3.5, "size": 0.7, "damping": 0.55},
		Parts: []part{
			{Name: "taiko", Kind: "waveguide", Preset: "taiko", Script: "player", Level: 0.14, Pan: 0, Send: 0.2, V: map[string]any{"mode": "drum", "pitch": "D2", "vel": 0.8, "lean": 0.03, "jitter": 0.06, "seed": 4,
				"lines": times(16, "X . . . x . x . X . . . x . x x"), "dyn": swell(16, 0.75, 1.1)}},
			{Name: "toms", Kind: "waveguide", Preset: "floorTom", Script: "player", Level: 0.26, Pan: -0.2, Send: 0.25, V: map[string]any{"mode": "drum", "pitch": "A2", "vel": 0.5, "jitter": 0.1, "seed": 5,
				"lines": times(4, ". . x . . . x . . . x . . . x .", ". . x . . . x . . . x . . . x .", ". . x . . . x . . . x . . . x .", ". x x . . x x . . x x . . x x .")}},
			{Name: "strings", Kind: "waveguide", Preset: "tremoloStrings", Script: "player", Level: 0.22, Pan: 0, Send: 0.3, V: map[string]any{"mode": "pad", "voicing": "close", "lo": 50, "bass": 38, "vel": 0.6, "legato": 0.97,
				"chords": []string{"Dm", "Dm", "Bb", "A", "Dm", "Gm", "Bb", "A", "Dm", "Dm", "Bb", "A", "Gm", "Gm", "Bb", "A"}, "dyn": swell(16, 0.7, 1)}},
			{Name: "brass", Kind: "wavetable", Preset: "synthBrass", Script: "player", Level: 0.58, Pan: 0, Send: 0.25, V: map[string]any{"mode": "line", "vel": 0.7, "legato": 0.92, "lean": 0.02, "jitter": 0.06, "seed": 6,
				"lines": bars("D3:4 G3:2 F3:2 E3:2 D3:2 .:4", "D3:4 A3:2 G3:2 F3:2 E3:2 .:4", "Bb2:4 Eb3:2 D3:2 C3:2 Bb2:2 .:4", "A2:4 D3:2 C#3:2 B2:2 A2:2 .:4",
					"D4:4 G4:2 F4:2 E4:2 D4:2 .:4", "D4:4 A4:2 G4:2 F4:2 E4:2 .:4", "Bb3:4 Eb4:2 D4:2 C4:2 Bb3:2 .:4", "A3:4 D4:2 C#4:2 B3:2 A3:2 .:4",
					"D4:4 G4:2 F4:2 E4:2 D4:2 .:4", "D4:4 A4:2 G4:2 F4:2 E4:2 .:4", "Bb3:4 Eb4:2 D4:2 C4:2 Bb3:2 .:4", "A3:4 D4:2 C#4:2 B3:2 A3:2 .:4",
					"G3:4 C4:2 Bb3:2 A3:2 G3:2 .:4", "G3:4 D4:2 C4:2 Bb3:2 A3:2 .:4", "Bb2:4 Eb3:2 D3:2 C3:2 Bb2:2 .:4", "A2:6 .:2 E3:6 .:2")}},
			{Name: "gong", Kind: "modal", Preset: "gong", Script: "player", Level: 0.18, Pan: 0.2, Send: 0.5, V: map[string]any{"mode": "drum", "pitch": "D2", "vel": 0.6,
				"lines": append(append(times(4, rest), bars("X .:15")...), append(times(7, rest), append(bars("x .:15"), times(3, rest)...)...)...)}},
			{Name: "wind", Kind: "wavetable", Preset: "windFx", Script: "player", Level: 0.14, Pan: 0, Send: 0.4, V: map[string]any{"mode": "pad", "voicing": "close", "lo": 50, "vel": 0.3, "legato": 0.98,
				"chords": names(16, "Dm")}},
		},
	},
	{
		// BELLY: inside the fish. D and the A flat above it (the devil's interval), slow, close and dark: a dark drone, a heart that beats a little too
		// slowly, drops of water that fall into a long hall, a ghostly bowed line that says the motif very slowly and never finishes, a bowl now and then.
		Name: "Belly", Title: "Inside the belly", BPM: 54, Bars: 8, Gain: -1.4,
		Hall: map[string]float64{"mix": 0.6, "decay": 7.5, "size": 0.85, "damping": 0.75},
		Parts: []part{
			{Name: "drone", Kind: "wavetable", Preset: "darkDrone", Script: "player", Level: 0.16, Pan: 0, Send: 0.3, V: map[string]any{"mode": "pad", "voicing": "bass", "bass": 26, "vel": 0.5, "legato": 0.99,
				"chords": []string{"Ddim", "Ddim", "Bbmaj7", "Ddim", "Gm", "Ddim", "Eb", "Dsus4"}}},
			{Name: "heart", Kind: "waveguide", Preset: "kickDrum", Script: "player", Level: 0.32, Pan: 0, Send: 0.35, V: map[string]any{"mode": "drum", "pitch": "D1", "vel": 0.45, "jitter": 0.04, "seed": 7,
				"lines": []string{"x . o . x . o . x . o . x . o ."}, "dyn": []float64{1, 0.9, 1, 0.85}}},
			{Name: "drops", Kind: "grains", Preset: "glassKeys", Script: "drops", Level: 0.68, Pan: 0, Send: 0.6, V: map[string]any{"density": 0.7, "pitch": 72, "spread": 8, "cutoff": 1800, "level": 0.7, "root": 62}},
			{Name: "ghost", Kind: "waveguide", Preset: "ghostBow", Script: "player", Level: 0.86, Pan: -0.15, Send: 0.5, V: map[string]any{"mode": "line", "vel": 0.5, "legato": 0.98, "lean": 0.15, "jitter": 0.2, "seed": 8,
				"lines": bars("D4:8 .:8", "G4:8 F4:8", "E4:8 .:8", "D4:12 .:4", "A3:8 .:8", "D4:8 C#4:8", "Bb3:8 .:8", "A3:16")}}, // the last note rings to the turn, into the swell of the first
			{Name: "bowl", Kind: "modal", Preset: "singingBowl", Script: "player", Level: 0.22, Pan: 0.25, Send: 0.6, V: map[string]any{"mode": "line", "vel": 0.95,
				"lines": bars(rest, rest, "A4 .:15", rest, rest, rest, "Ab4 .:15", rest)}}, // not on the first beat: a strike at the turn would say where the loop begins
		},
	},
	{
		// NINEVEH: the great city and its repentance, sixteen bars in two halves. The first is a bright D major: a clarinet that proclaims the motif, a
		// dulcimer that is the bustle of the streets, a brass fanfare under it and a march of frame drums. The second is the city on its knees: the same
		// motif in D minor, slow, on a solo violin over strings, with only a heart of a drum. It ends on A, so the loop goes back to the proclamation.
		Name: "Nineveh", Title: "Nineveh", BPM: 92, Bars: 16, Gain: -2.7,
		Hall: map[string]float64{"mix": 0.4, "decay": 3.8, "size": 0.7, "damping": 0.5},
		Parts: []part{
			{Name: "clarinet", Kind: "waveguide", Preset: "clarinet", Script: "player", Level: 1.48, Pan: -0.15, Send: 0.25, V: map[string]any{"mode": "line", "vel": 0.75, "lean": 0.05, "jitter": 0.1, "seed": 9,
				"lines": append(bars("D4:3 . G4:2 F#4:2 E4:2 D4:2 .:4", "A4:3 . D5:2 C#5:2 B4:2 A4:2 .:4", "D4:3 . G4:2 F#4:2 E4:2 D4:2 .:4", "E4:2 F#4:2 G4:2 A4:2 B4:2 A4:2 G4:2 F#4:2",
					"D5:3 . B4:2 A4:2 G4:2 F#4:2 E4:2 .:2", "G4:3 . D5:2 C#5:2 B4:2 A4:2 .:4", "F#4:2 G4:2 A4:2 B4:2 D5:2 .:2 E5:2 F#5:2", "D5:8 .:8"), times(8, rest)...)}},
			{Name: "dulcimer", Kind: "waveguide", Preset: "dulcimer", Script: "player", Level: 0.26, Pan: 0.25, Send: 0.3, V: map[string]any{"mode": "arp", "every": 2, "lo": 57, "hi": 81, "vel": 0.5, "jitter": 0.08, "seed": 10,
				"arp": []int{0, 1, 2, 3, 2, 1, 2, 3, 0, 2, 1, 3, 2, 1, 3, 2}, "chords": append([]string{"D", "A", "D", "G", "D", "G", "A", "D"}, names(8, "D")...), "active": mask(8, 8)}},
			{Name: "brass", Kind: "wavetable", Preset: "brassSection", Script: "player", Level: 0.23, Pan: 0, Send: 0.3, V: map[string]any{"mode": "pad", "voicing": "close", "lo": 50, "bass": 38, "vel": 0.55, "legato": 0.97,
				"chords": append([]string{"D", "A", "D", "G", "D", "G", "A", "D"}, names(8, "D")...), "active": mask(8, 8)}},
			{Name: "drums", Kind: "waveguide", Preset: "bodhran", Script: "player", Level: 0.20, Pan: 0.1, Send: 0.2, V: map[string]any{"mode": "drum", "pitch": "D2", "vel": 0.65, "lean": 0.03, "jitter": 0.06, "seed": 11,
				"lines": append(times(8, "X . . x . . x . X . . x . x x ."), times(8, "o . . . . . . . . . . . o . . .")...)}},
			{Name: "violin", Kind: "waveguide", Preset: "violinSolo", Script: "player", Level: 0.60, Pan: -0.1, Send: 0.4, V: map[string]any{"mode": "line", "vel": 0.6, "legato": 0.97, "lean": 0.1, "jitter": 0.15, "seed": 12,
				"lines": append(times(8, rest), bars("D4:8 G4:4 F4:2 E4:2", "D4:8 .:8", "Bb3:8 D4:4 C4:2 Bb3:2", "A3:8 .:8", "G3:4 Bb3:4 D4:4 C4:2 Bb3:2", "A3:4 C#4:4 E4:4 D4:4", "F4:4 E4:4 D4:4 .:4", "A3:8 .:8")...)}},
			{Name: "strings", Kind: "waveguide", Preset: "slowStrings", Script: "player", Level: 0.12, Pan: 0, Send: 0.4, V: map[string]any{"mode": "pad", "voicing": "close", "lo": 50, "bass": 38, "vel": 0.5, "legato": 0.98,
				"chords": append(names(8, "D"), "Dm", "Dm", "Bb", "Bb", "Gm", "Gm", "A", "A"), "active": append(mask(0, 8), mask(8, 0)...)}},
		},
	},
	{
		// THE VINE (Jonah 4): God makes a vine grow over Jonah for shade, and he is glad of it; then a worm kills it, and a hot east wind comes, and Jonah
		// wants to die; and the book ends on God's question, which he does not answer. Sixteen bars in three movements, at 66:
		//   1-6   the vine grows: a harp that climbs a little further in every bar, a flute that comes in on bar 3 with the motif in D major, warm strings: Jonah is glad
		//   7-11  the worm and the wind: the harp stops, a woodblock gnaws, a glass pad opens on a hot cluster (D, E flat, E), the flute breaks off, a cello goes down to the D
		//   12-16 the question: the flute asks the motif, suspended chords under it, a bell; it goes up and does not come down. It ends on a B over an A, unresolved, and the loop begins again with the vine.
		Name: "Vine", Title: "The vine, the worm and the question", BPM: 66, Bars: 16, Gain: -6.1,
		Hall: map[string]float64{"mix": 0.45, "decay": 5, "size": 0.75, "damping": 0.6},
		Parts: []part{
			{Name: "harp", Kind: "waveguide", Preset: "celticHarp", Script: "player", Level: 0.42, Pan: -0.25, Send: 0.35, V: map[string]any{"mode": "arp", "every": 2, "lo": 55, "hi": 83, "vel": 0.5, "jitter": 0.1, "lean": 0.04, "seed": 13,
				"arp":    []int{0, 1, 2, 3, 4, 3, 2, 1, 0, 2, 4, 5, 4, 2, 3, 1},
				"chords": []string{"D", "D", "Gmaj7", "D", "Bm7", "Gmaj7", "Dm", "Dm", "Dm", "Dm", "Dm", "Gsus2", "Dsus2", "Asus4", "Gsus2", "Asus4"}, "active": mask(6, 10), "dyn": []float64{0.6, 0.7, 0.8, 0.9, 1, 1}}},
			{Name: "flute", Kind: "waveguide", Preset: "flute", Script: "player", Level: 1.15, Pan: 0.2, Send: 0.4, V: map[string]any{"mode": "line", "vel": 0.6, "legato": 0.97, "lean": 0.1, "jitter": 0.15, "seed": 14,
				"lines": bars(rest, rest, "D5:4 G5:2 F#5:2 E5:2 D5:2 .:4", "A5:4 G5:2 F#5:2 E5:4 .:4", "F#5:2 G5:2 A5:2 B5:2 A5:2 G5:2 F#5:2 E5:2", "D5:8 .:8",
					"D5:4 .:12", ".:8 Eb5:2 D5:2 .:4", rest, "C5:8 .:8", rest,
					"D5:4 G5:6 .:6", rest, "D5:4 G5:4 A5:4 B5:4", "B5:12 .:4", rest)}},
			{Name: "pad", Kind: "wavetable", Preset: "ensemblePad", Script: "player", Level: 0.25, Pan: 0, Send: 0.4, V: map[string]any{"mode": "pad", "voicing": "close", "lo": 53, "bass": 38, "vel": 0.5, "legato": 0.99,
				"chords": []string{"D", "D", "Gmaj7", "D", "Bm7", "Gmaj7", "Dm", "Dm", "Ddim", "Ddim", "Dm", "Gsus2", "Dsus2", "Asus4", "Gsus2", "Asus4"},
				"dyn":    []float64{0.6, 0.65, 0.7, 0.7, 0.75, 0.75, 0.55, 0.45, 0.4, 0.35, 0.3, 0.3, 0.3, 0.3, 0.3, 0.25}}},
			{Name: "cello", Kind: "waveguide", Preset: "cello", Script: "player", Level: 0.81, Pan: -0.1, Send: 0.35, V: map[string]any{"mode": "line", "vel": 0.6, "legato": 0.98, "lean": 0.1, "jitter": 0.1, "seed": 15,
				"lines": bars(rest, rest, rest, rest, rest, rest, "D3:8 A2:8", "Bb2:8 A2:8", "G2:8 .:8", "D2:16", rest, rest, rest, rest, rest, rest)}},
			{Name: "heat", Kind: "wavetable", Preset: "glassPad", Script: "player", Level: 0.18, Pan: 0.1, Send: 0.5, V: map[string]any{"mode": "line", "vel": 0.35, "legato": 0.99, "lean": 0.1, "seed": 16,
				"lines": bars(rest, rest, rest, rest, rest, rest, rest, "D4+Eb4+E4:16", "D4+Eb4+E4:16", "D4+Eb4+E4:16", "D4+Eb4+E4:16", rest, rest, rest, rest, rest)}},
			{Name: "worm", Kind: "modal", Preset: "woodBlock", Script: "player", Level: 0.36, Pan: 0.3, Send: 0.2, V: map[string]any{"mode": "drum", "pitch": "A5", "vel": 0.4, "jitter": 0.15, "seed": 17,
				"lines": append(append(times(6, rest), ". . x . . x . . . x . . . . x .", ". . x . . . . x . . . . x . . ."), times(8, rest)...)}},
			{Name: "bell", Kind: "modal", Preset: "tubularBells", Script: "player", Level: 0.66, Pan: 0, Send: 0.6, V: map[string]any{"mode": "line", "vel": 0.35,
				"lines": append(times(11, rest), bars("D4 .:15", rest, "G4 .:15", rest, rest)...)}},
		},
	},
	{
		// CUTSCENE: a light backing for dialogue and narration, which must not ask to be listened to. Eighty seconds in an open D major (suspended and major seventh
		// chords that neither smile nor frown, a cycle that ends on the dominant so that it turns by itself), very soft and tonal: a pad, a harp that touches
		// the chord twice a bar, a kalimba with a note now and then (and, twice, a quiet quote of the motif), a bansuri with a long note every few bars.
		// No drums, no fill, no strike where it turns, and the end as quiet as the beginning.
		Name: "Cutscene", Title: "A light backing for cutscenes", BPM: 72, Bars: 24, Gain: 1.5,
		Hall: map[string]float64{"mix": 0.4, "decay": 4, "size": 0.7, "damping": 0.55},
		Parts: []part{
			{Name: "pad", Kind: "wavetable", Preset: "ensemblePad", Script: "player", Level: 0.13, Pan: 0, Send: 0.4, V: map[string]any{"mode": "pad", "voicing": "close", "lo": 55, "bass": 38, "vel": 0.4, "legato": 1.03,
				"chords": []string{"Dsus2", "Dsus2", "Gmaj7", "Gmaj7", "Bm7", "Bm7", "Asus4", "Asus4", "Gmaj7", "Gmaj7", "Dsus2", "Dsus2", "Em7", "Em7", "Asus4", "Asus4",
					"Dsus2", "Dsus2", "Gmaj7", "Gmaj7", "Bm7", "Bm7", "Asus4", "Asus4"}}},
			{Name: "harp", Kind: "waveguide", Preset: "celticHarp", Script: "player", Level: 0.26, Pan: -0.25, Send: 0.4, V: map[string]any{"mode": "arp", "every": 8, "lo": 55, "hi": 76, "vel": 0.4, "jitter": 0.15, "lean": 0.05, "seed": 19,
				"arp": []int{0, 2, 1, 3, 2, 0, 3, 1},
				"chords": []string{"Dsus2", "Dsus2", "Gmaj7", "Gmaj7", "Bm7", "Bm7", "Asus4", "Asus4", "Gmaj7", "Gmaj7", "Dsus2", "Dsus2", "Em7", "Em7", "Asus4", "Asus4",
					"Dsus2", "Dsus2", "Gmaj7", "Gmaj7", "Bm7", "Bm7", "Asus4", "Asus4"}}},
			{Name: "kalimba", Kind: "modal", Preset: "kalimba", Script: "player", Level: 0.35, Pan: 0.25, Send: 0.5, V: map[string]any{"mode": "line", "vel": 0.4, "lean": 0.05, "jitter": 0.2, "seed": 20,
				"lines": bars(rest, "A5:2 .:14", rest, "D5:2 G5:2 F#5:2 E5:2 D5:4 .:4", rest, "B5:2 .:6 A5:2 .:6", rest, "E5:2 .:14",
					"F#5:2 .:6 A5:2 .:6", rest, "D6:2 .:14", "A5:2 B5:2 A5:2 F#5:2 .:8", rest, "E5:2 .:6 B5:2 .:6", rest, "A5:2 .:14",
					rest, "F#5:2 A5:2 .:12", rest, "D5:2 G5:2 F#5:2 E5:2 D5:4 .:4", rest, "B5:2 .:14", "E5:2 .:14", rest)}},
			{Name: "bansuri", Kind: "waveguide", Preset: "bansuri", Script: "player", Level: 0.14, Pan: 0.15, Send: 0.45, V: map[string]any{"mode": "line", "vel": 0.3, "legato": 0.98, "lean": 0.15, "jitter": 0.2, "seed": 21,
				"lines": bars(rest, rest, "A4:16", rest, rest, rest, "B4:16", rest, rest, rest, "D5:16", rest, rest, rest, "B4:16", rest,
					rest, rest, "A4:16", rest, rest, rest, "D5:16", rest)}},
		},
	},
}
