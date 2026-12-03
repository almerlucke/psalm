// Uno: a piece for two Uno organs and a piano, in the manner of Clair de lune: Db major, slow, a melody over
// arpeggios, a bass that rings on under them. It goes round three times, each time with more: the first Uno alone, then
// the second Uno answering it, then a piano dancing around the melody: a counterpoint that moves against it and a
// rolling figure under it, both loose and off the beat, with the pedal changed at every bar. Then everything plays
// and the theme is varied three times: its notes filled in with runs, the same tune syncopated over arpeggios twice as
// fast, and at last the theme high and broad, the piano's bass under it.
//
// And out of the last two rounds a synth version of it rises (the shaper synth, no drums, as in awaken: a warm moving pad, a deep sequence of a narrow pulse whose filter opens through the piece, soft mallets, a flute lead, bells, a sine under all): in the second half of the
// syncopated round the pad swells under the Unos and the sequence, an arpeggio of sixteenths in the low register, runs an octave under their own; in the last of the three
// the lead doubles the melody an octave up, with a sine under the piano's bass and the bells shining over it. Then four new variations of the
// tune, in the same key and at the same tempo, the synths in front and the Unos and the piano going on under them (the plain tune, the figures of the
// rounds before), a little less in every one: the lead plays the plain tune, the runs, the syncopated tune and the broad one over an
// arpeggio of its own in the deep sequence (sixteenths up and down, a gated cycle with rests in it, rolling triplets, leaping octaves) and the mallets high above it, and, in the first of the four, a second, brighter arpeggio that fades in and then stays a little behind, a little louder every time, and the last
// ends in the held chord.
//
// The Uno Synth Pro is paraphonic with three voices, and the piece is written for that: a held bass, an
// arpeggio of one note at a time and the melody make three, and where a fourth note comes (the last bar)
// a voice is stolen and slides, the legato glide. The sound is the unoOrgan preset of the subtractive synth,
// played with its three voices (subtractive.Voices).
//
// The aftertouch to the hall of the keyboard example (-hall-aftertouch) is played here by the arrangement:
// the send to the hall of the one channel swells in the second half of a bar where a note is held, as the
// hand would lean on the key, and lets go at the next bar.
//
//	go run ./cmd/songs/uno                          play it
//	go run ./cmd/songs/uno -render uno.wav -seed 7  render it once, with the tail
//	go run ./cmd/songs/uno -glide time              the glide of the Unos in another shape than the preset's own, a constant speed (exponential or time)
package main

import (
	"flag"
	"fmt"
	"log"
	"math"

	"github.com/almerlucke/psalm"
	paengine "github.com/almerlucke/psalm/audio/portaudio"
	"github.com/almerlucke/psalm/modules/controls/arrange"
	"github.com/almerlucke/psalm/modules/controls/score"
	"github.com/almerlucke/psalm/modules/effects/fdnreverb"
	"github.com/almerlucke/psalm/modules/effects/pingpong"
	"github.com/almerlucke/psalm/modules/mixer"
	"github.com/almerlucke/psalm/synths/piano"
	"github.com/almerlucke/psalm/synths/shaper"
	"github.com/almerlucke/psalm/synths/subtractive"
	"github.com/almerlucke/psalm/tools/render"
)

const baseSend = 0.25 // the send to the hall without any pressure

// lean is the aftertouch: in the bars it names (from 0) the pressure rises over the second half of the bar to
// the amount (0-1) and is gone at the next bar; the send to the hall goes from baseSend up to peak with it
func lean(bars arrange.Span, peak float64, pressed map[int]float64) arrange.Curve {
	return func(progress float64) float64 {
		b := progress * float64(bars)
		bar := int(math.Floor(b))
		amount, ok := pressed[bar]
		if !ok {
			return baseSend
		}
		x := max(0, min((b-float64(bar)-0.3)/0.65, 1))
		return baseSend + (peak-baseSend)*amount*(0.5-0.5*math.Cos(math.Pi*x))
	}
}

// the chords of the eight bars, the bass and the three notes of the chord going up
var chords = [8][4]float64{{49, 56, 61, 65}, {46, 58, 61, 65}, {42, 54, 58, 61}, {44, 56, 60, 63}, {49, 56, 61, 65}, {42, 54, 58, 61}, {44, 56, 60, 66}, {49, 56, 61, 65}}

// quick is the arpeggio twice as fast: the bass rings for the bar, then the notes of the chord in sixteenths,
// one at a time, up and down
func quick() []score.Note {
	var notes []score.Note
	for _, c := range chords {
		bass := score.N(c[0], 0.25)
		bass.Hold = 4
		notes = append(notes, bass)
		for i := range 15 {
			notes = append(notes, score.N([]float64{c[1], c[2], c[3], c[2]}[i%4], 0.25))
		}
	}
	return notes
}

// roll is the chord rolled by the piano in sixteenths, in a wave: three notes up, three back, a rest
func roll() []score.Note {
	var notes []score.Note
	for _, c := range chords {
		low := []float64{c[1] - 12, c[2] - 12, c[3] - 12}
		wave := []float64{low[0], low[1], low[2], low[1], low[0], low[1], low[2], low[1], low[0], low[1], low[2], low[1], low[0], 0, low[1], low[2]}
		notes = append(notes, score.Shape(score.Notes(0.25, wave...), score.Velocities(0.6, 0.35, 0.4, 0.35))...)
	}
	return notes
}

func main() {
	renderTo := flag.String("render", "", "render the piece once to this WAV file instead of playing it")
	seed := flag.Uint64("seed", 0, "seed for everything random (the feel of the parts): the same seed plays the same")
	glide := flag.String("glide", "", "the shape of the glide of the Unos instead of the preset's own (rate: a constant speed, the time is for an octave): exponential, time (a straight line that takes the same time whatever the interval) or rate")
	flag.Parse()
	mode := map[string]subtractive.GlideMode{"exponential": subtractive.GlideExponential, "time": subtractive.GlideTime, "rate": subtractive.GlideRate}
	glideMode, ok := mode[*glide]
	if !ok && *glide != "" {
		log.Fatalf("glide %q: exponential, time or rate", *glide)
	}
	if *seed != 0 {
		psalm.Seed(*seed)
	}
	psalm.PushConfig(psalm.Config{BPM: 56, PPQ: 240, SampleRate: 44100, BufferSize: 512})
	var p *psalm.Psalm
	if *renderTo != "" {
		p = psalm.New(nil)
	} else {
		p = psalm.New(paengine.New(psalm.SampleRate(), psalm.BufferSize()))
	}
	defer p.Close()

	form := arrange.NewForm(
		arrange.Section{Name: "Theme", Bars: 8},                       // the Uno alone
		arrange.Section{Name: "Answer", Bars: 8},                      // the second Uno comes in
		arrange.Section{Name: "Counterpoint", Bars: 8, Dynamics: 1.1}, // and the piano
		arrange.Section{Name: "Variation 1", Bars: 8, Dynamics: 1.15}, // everything plays: the theme with runs
		arrange.Section{Name: "Variation 2", Bars: 8, Dynamics: 1.2},  // syncopated, over arpeggios of sixteenths
		arrange.Section{Name: "Variation 3", Bars: 8, Dynamics: 1.3},  // high and broad: and the synths are there, a pad, a pulse, a lead
		arrange.Section{Name: "Variation 4", Bars: 8, Dynamics: 1.3},  // the synths lead: the tune over a pulse of sixteenths up and down
		arrange.Section{Name: "Variation 5", Bars: 8, Dynamics: 1.3},  // the runs over a gated pulse
		arrange.Section{Name: "Variation 6", Bars: 8, Dynamics: 1.2},  // the syncopated tune over rolling triplets
		arrange.Section{Name: "Variation 7", Bars: 8, Dynamics: 1.2},  // the broad tune over leaping sixteenths: the ending
	)
	form.Loop = *renderTo == "" // played live it goes round again; rendered it ends with the last chord, left to ring out

	// the last four variations are in the key and the tempo of the rest: the figures of the Unos and the piano under them are those of Theme, Variation 1, 2 and 3 (style), the
	// organs state the plain tune, and the synths play the variations
	style := func(s arrange.Section) string {
		switch s.Name {
		case "Variation 4":
			return "Theme"
		case "Variation 5":
			return "Variation 1"
		case "Variation 6":
			return "Variation 2"
		case "Variation 7":
			return "Variation 3"
		}
		return s.Name
	}

	const preset = "unoOrgan"
	unoConfig := subtractive.Presets[preset]()
	if *glide != "" {
		unoConfig.GlideMode = glideMode
	}
	uno := subtractive.NewPoly(unoConfig, subtractive.Voices(preset, 3)).AddTo(p)
	keys := piano.NewPoly(piano.SatiePreset(), 8).AddTo(p)
	uno2 := subtractive.NewPoly(unoConfig, subtractive.Voices(preset, 3)).AddTo(p) // another one, for the answer

	// the arpeggios: the bass rings for the bar (the _4), then seven eighths of the three notes of the chord
	// going up and down, one at a time
	arpeggio := func(s arrange.Section) []score.Note {
		if style(s) == "Variation 2" {
			return quick() // twice as fast
		}
		return score.MustParse(`
			Db3:.5_4 Ab3:.5 Db4 F4 Db4 Ab3 Db4 F4 |
			Bb2:.5_4 Bb3:.5 Db4 F4 Db4 Bb3 Db4 F4 |
			Gb2:.5_4 Gb3:.5 Bb3 Db4 Bb3 Gb3 Bb3 Db4 |
			Ab2:.5_4 Ab3:.5 C4 Eb4 C4 Ab3 C4 Eb4 |
			Db3:.5_4 Ab3:.5 Db4 F4 Db4 Ab3 Db4 F4 |
			Gb2:.5_4 Gb3:.5 Bb3 Db4 Bb3 Gb3 Bb3 Db4 |
			Ab2:.5_4 Ab3:.5 C4 Gb4 C4 Ab3 C4 Gb4 |
			Db3:.5_6 Ab3:.5 Db4 F4 Db4 Ab3 Db4:.5 Ab3:.5`)
	}
	melody := func(s arrange.Section) []score.Note {
		name := style(s)
		if s.Name == "Variation 4" || s.Name == "Variation 5" || s.Name == "Variation 6" {
			name = "Theme" // the Unos state the plain tune under the synths' variations, as the ground they stand on
		}
		switch name {
		case "Variation 1": // the notes of the theme filled in with runs
			return score.MustParse(`
				F5:1 Ab5:.5 F5:.5 Ab5:1 Gb5:.5 F5:.5 |
				Db5:.5 F5:.5 Ab5:1 Bb5:1 Ab5:.5 F5:.5 |
				Gb5:1 Bb5:1 F5:.5 Eb5:.5 F5:.5 Eb5:.5 |
				Eb5:1 F5:.5 Eb5:.5 C5:1 Eb5:.5 Ab5:.5 |
				F5:.5 Ab5:.5 Db6:1 Ab5:1 F5:1 |
				Bb5:1 Db6:.5 Bb5:.5 Ab5:1 Gb5:.5 Ab5:.5 |
				Eb5:.5 F5:.5 Gb5:1 Ab5:1 Gb5:.5 F5:.5 |
				F5:2 Eb5:1 F5:1`)
		case "Variation 2": // the same tune syncopated, the notes pushed a half beat early
			return score.MustParse(`
				r:.5 F5:1.5 Ab5:1 Gb5:1 |
				Db5:.5 F5:.5 Ab5:1.5 F5:.5 Db5:1 |
				r:.5 Gb5:1.5 F5:1 Eb5:1 |
				Eb5:1.5 C5:.5 Eb5:1 Ab5:1 |
				r:.5 F5:1.5 Ab5:1 Db6:1 |
				Bb5:1.5 Ab5:.5 Gb5:1 Eb5:1 |
				Eb5:1 F5:1 Gb5:1 Ab5:1 |
				F5:2 Ab5:2`)
		case "Variation 3": // high and broad, the ending
			return score.MustParse(`
				F5:1 Ab5:1 Db6:2 |
				Db6:1 Bb5:1 Ab5:2 |
				Gb5:1 Bb5:1 Db6:2 |
				C6:2 Eb6:1 C6:1 |
				Db6:1.5 Ab5:.5 F5:1 Db6:1 |
				Bb5:1 Db6:1 Gb6:2 |
				Ab5:1 Gb5:1 F5:1 Eb5:1 |
				Db6:4_7`)
		}
		return score.MustParse(`
			F5:2 Ab5:1 Gb5:1 |
			Db5:1 F5:1 Ab5:2 |
			Gb5:2 F5:1 Eb5:1 |
			Eb5:2 C5:1 Eb5:1 |
			F5:2 Ab5:1 Db6:1 |
			Bb5:2 Ab5:1 Gb5:1 |
			Eb5:2 F5:1 Gb5:1 |
			F5:4_5`)
	}
	form.Part(p, uno, "arpeggio", score.Config{Amp: 0.3, Legato: 0.9, Velocity: 0.6}, arpeggio)
	form.Part(p, uno, "melody", score.Config{Amp: 0.4, Legato: 0.97, Velocity: 0.7}, melody)

	// the answer, on a second Uno an octave up and softer: it comes in on the third beat of every bar, where the
	// melody has just stated its phrase, and one note at a time (three voices are plenty)
	answer := func(s arrange.Section) []score.Note {
		switch style(s) {
		case "Variation 1", "Variation 3": // the answer in eighths
			return score.MustParse(`
				r:2 Ab6:.5 Bb6:.5 Ab6:.5 F6:.5 |
				r:2 F6:.5 Ab6:.5 F6:.5 Db6:.5 |
				r:2 Bb6:.5 Db7:.5 Bb6:.5 Gb6:.5 |
				r:2 C6:.5 Eb6:.5 C6:.5 Ab5:.5 |
				r:2 F6:.5 Ab6:.5 F6:.5 Ab6:.5 |
				r:2 Db6:.5 Bb5:.5 Db6:.5 Gb6:.5 |
				r:2 C6:.5 Eb6:.5 Gb6:.5 Eb6:.5 |
				r:2 Ab6:1 F6:1_3`)
		case "Variation 2": // long notes that come in on the second beat
			return score.MustParse(`
				r:1 Ab6:1.5 F6:1.5 |
				r:1 F6:1.5 Db6:1.5 |
				r:1 Bb6:1.5 Gb6:1.5 |
				r:1 C6:1.5 Eb6:1.5 |
				r:1 Ab6:1.5 F6:1.5 |
				r:1 Bb6:1.5 Db7:1.5 |
				r:1 C6:1.5 Gb6:1.5 |
				r:1 Ab6:3`)
		}
		return score.MustParse(`
			r:2 Ab6:1 F6:1 |
			r:2 F6:1 Db6:1 |
			r:2 Bb6:1 Gb6:1 |
			r:2 C6:1 Eb6:1 |
			r:2 F6:1 Ab6:1 |
			r:2 Db6:1 Bb6:1 |
			r:2 C6:1 Gb6:1 |
			r:1 Ab6:3_5`)
	}
	form.Part(p, uno2, "answer", score.Config{Amp: 0.14, Legato: 0.95, Velocity: 0.5}, answer)

	// the piano dances around the melody in two lines that never fall on the beat together: a low one that rolls
	// the chord up and back in uneven steps (a dotted figure, a rest where the melody moves, a leap), and a high one,
	// the counterpoint, that comes in between the notes of the melody and goes down where it goes up
	dance := func(s arrange.Section) []score.Note {
		if style(s) == "Variation 2" { // rolling the chord, sixteenths in a wave
			return roll()
		}
		return score.MustParse(`
			r:.5 F3:.5 Ab3:.5 Db4:1.5 Ab3:.5 F3:.5 |
			Bb2:.75 Db3:.75 F3:.5 Bb3:1 F3:.5 Db3:.5 |
			r:1 Gb3:.5 Bb3:.5 Db4:1 Bb3:.5 Gb3:.5 |
			Eb3:.5 Ab3:1 C4:.5 r:.5 Ab3:.5 Eb3:1 |
			r:.5 Ab3:.5 F4:.75 Db4:.75 Ab3:.5 F3:1 |
			Db3:.5 Gb3:.5 Bb3:1 r:.5 Db4:.5 Bb3:.5 Gb3:.5 |
			Eb3:.5 Gb3:.5 C4:1 Eb4:.5 C4:.5 Gb3:1 |
			Db3:1 Ab3:.5 F4:.5 Db4:2_4`)
	}
	counterpoint := func(s arrange.Section) []score.Note {
		return score.MustParse(`
			r:1.5 Db5:.5 Bb4:1 Ab4:1 |
			Bb4:.5 Ab4:.5 r:.5 F5:.5 Db5:1 Bb4:1 |
			r:.5 Bb4:1 Db5:.5 F5:.5 Db5:1 Bb4:.5 |
			Ab4:1.5 Eb5:.5 C5:1 r:.5 Ab4:.5 |
			r:1 Db5:.5 Ab4:.5 F4:1 Ab4:.5 Db5:.5 |
			Gb5:1.5 Db5:.5 Bb4:1 r:1 |
			r:.5 C5:.5 Bb4:1 Db5:.5 Gb4:.5 Bb4:1 |
			r:1 Ab4:1 Db5:2_3`)
	}
	// played a little loose: a light swing on the eighths, the notes a few milliseconds off, laid back
	loose := score.Feel{Swing: 0.57, Timing: 7, Push: 5, Velocity: 0.12}
	form.Part(p, keys, "dance", score.Config{Amp: 0.5, Legato: 0.97, Velocity: 0.55}, dance).SetFeel(loose)
	form.Part(p, keys, "counterpoint", score.Config{Amp: 0.4, Legato: 0.98, Velocity: 0.62}, counterpoint).SetFeel(loose)

	// the piano's bass, in the last variation only: the root of every bar, two octaves under the Uno's
	bass := func(s arrange.Section) []score.Note {
		if style(s) != "Variation 3" {
			return []score.Note{score.Rest(float64(s.Bars) * 4)}
		}
		var notes []score.Note
		for i, root := range []float64{37, 34, 42, 44, 37, 42, 44, 37} {
			n := score.N(root, 4)
			n.Hold = 4
			if i == 7 {
				n.Hold = 7
			}
			notes = append(notes, n)
		}
		return notes
	}
	form.Part(p, keys, "bass", score.Config{Amp: 0.45, Legato: 1, Velocity: 0.6}, bass)

	// --- the synths: they come out of the organs and the piano. In Variation 2 a pad swells under the second half and a soft pulse runs under the sixteenths of the
	// Unos; in Variation 3 a lead doubles the melody an octave up, a sine is under the piano's bass and the bells shine; then in the four variations that follow the synths lead
	// (the shaper synth, as in awaken) and the organs and the piano, fading from Variation 2 on, are far back under them until the last, where they come back ---
	pad := shaper.NewPoly(shaper.Evolve(), 6).AddTo(p)       // a warm pad that moves
	pulse := shaper.NewPoly(shaper.PulseBass(), 4).AddTo(p)  // the deep sequence: a narrow pulse in the low register, its filter opening through the piece
	bells := shaper.NewPoly(shaper.Kalimba(), 6).AddTo(p)    // a high arpeggio of soft mallets over it
	spark := shaper.NewPoly(shaper.CZPulseArp(), 6).AddTo(p) // a second arpeggio, two octaves higher and brighter: it thickens round by round
	lead := shaper.NewPoly(shaper.FluteLead(), 3).AddTo(p)   // the tune
	deep := shaper.NewPoly(shaper.SubSine(), 2).AddTo(p)     // a sine under all
	glass := shaper.NewPoly(shaper.ChurchBell(), 6).AddTo(p) // bells

	// ramp is a number that goes from a to b over the bars of a section
	ramp := func(s arrange.Section, bar int, a, b float64) float64 {
		return a + (b-a)*float64(bar)/float64(max(1, s.Bars-1))
	}
	// loud is how loud the synths are in the bars of a section (0 is silent): the pad, the pulse, the lead, the bass and the glass
	type level struct{ pad, pulse, bells, spark, lead, bass, glass float64 }
	// the spark fades in in Variation 4: silent in its first two bars, then a rise over the other six to the level it keeps from there on
	sparkFade := func(bar int) float64 {
		if bar < 2 {
			return 0
		}
		return 0.03 + (0.45-0.03)*float64(bar-2)/5
	}
	loud := func(s arrange.Section, bar int) level {
		switch s.Name {
		case "Variation 2": // the second half: a pad that swells, a pulse behind the Unos' own
			if bar < 3 {
				return level{}
			}
			return level{pad: ramp(s, bar-3, 0.08, 0.35), pulse: ramp(s, bar-3, 0.12, 0.3)}
		case "Variation 3": // the lead doubles the melody, the sine and the bells come in with the high bars
			return level{pad: ramp(s, bar, 0.35, 0.45), pulse: ramp(s, bar, 0.2, 0.32), lead: ramp(s, bar, 0.12, 0.4), bass: ramp(s, bar, 0.25, 0.4), glass: ramp(s, bar, 0, 0.2)}
		// from Variation 4 the synths are held back and stay level: the vibe of the first half, the organs and the piano with the synths round them, not over them
		case "Variation 4":
			return level{pad: 0.45, pulse: ramp(s, bar, 0.35, 0.4), spark: sparkFade(bar), bells: ramp(s, bar, 0.2, 0.25), lead: ramp(s, bar, 0.5, 0.55), bass: 0.45, glass: 0.25}
		case "Variation 5":
			return level{pad: 0.4, pulse: ramp(s, bar, 0.4, 0.45), spark: 0.45, bells: ramp(s, bar, 0.25, 0.3), lead: ramp(s, bar, 0.55, 0.6), bass: 0.45, glass: 0.25}
		case "Variation 6":
			return level{pad: 0.4, pulse: 0.42, spark: 0.45, bells: 0.28, lead: 0.58, bass: 0.45, glass: 0.25}
		case "Variation 7":
			return level{pad: 0.4, pulse: 0.42, spark: 0.45, bells: 0.28, lead: 0.58, bass: 0.45, glass: 0.25}
		}
		return level{}
	}
	// the chords: wide, the triad of the bar and its first two notes an octave up
	padPart := func(s arrange.Section) []score.Note {
		return arrange.PerBar(s, func(bar int) []score.Note {
			a := loud(s, bar).pad
			if a == 0 {
				return nil
			}
			c := chords[bar%8]
			n := score.Chord([]float64{c[0], c[1], c[2], c[3], c[2] + 12}, 4)
			n.Hold, n.Amp = 4.1, a
			return []score.Note{n}
		})
	}
	// the pulse, the deep sequence: the synth's arpeggio of the chord of every bar, in the low register, a different figure in every round it plays:
	//   Variation 2: sixteenths up and down, the Unos' own an octave under them (a pulse behind theirs)
	//   Variation 3: sixteenths, wider, a leap up to the top of the chord in the middle of the figure
	//   Variation 4: sixteenths up and down
	//   Variation 5: gated: a cycle of eight sixteenths with two rests in it, so that it skips
	//   Variation 6: rolling: triplets, three notes of the chord to a beat, an octave higher in every other beat
	//   Variation 7: leaping: sixteenths that jump an octave from every note to the next
	pulsePart := func(s arrange.Section) []score.Note {
		return arrange.PerBar(s, func(bar int) []score.Note {
			a := loud(s, bar).pulse
			if a == 0 {
				return nil
			}
			c := chords[bar%8]
			var notes []score.Note
			add := func(beats, pitch, accent float64) {
				if pitch == 0 {
					notes = append(notes, score.Rest(beats))
					return
				}
				n := score.N(pitch, beats)
				n.Amp = a * accent
				notes = append(notes, n)
			}
			accent := func(first bool) float64 {
				if first {
					return 1.2
				}
				return 1
			}
			if s.Name == "Variation 6" { // twelve notes of a third of a beat
				for i := range 12 {
					add(1.0/3, []float64{c[1], c[2], c[3]}[i%3]-12+float64(12*((i/3)%2)), accent(i%3 == 0))
				}
				return notes
			}
			// the register is an octave under the Unos' (the chords' triad, c[1] to c[3], is round Ab3 to F4)
			lo := []float64{c[1] - 12, c[2] - 12, c[3] - 12}
			var cycle []float64
			switch s.Name {
			case "Variation 2", "Variation 4":
				cycle = []float64{lo[0], lo[1], lo[2], lo[1]}
			case "Variation 3":
				cycle = []float64{lo[0], lo[1], lo[2], c[2], lo[2], lo[1], lo[0], c[3]}
			case "Variation 5":
				cycle = []float64{lo[0], 0, lo[1], lo[2], 0, lo[1], lo[0], lo[2]}
			case "Variation 7":
				cycle = []float64{lo[0], lo[0] + 12, lo[1], lo[1] + 12, lo[2], lo[2] + 12, lo[1] + 12, lo[1]}
			}
			for i := range 16 {
				add(0.25, cycle[i%len(cycle)], accent(i%4 == 0))
			}
			return notes
		})
	}
	// the spark: a second arpeggio, two octaves over the Unos' (the register of the top of the tune and above), thickening round by round and never the same as the pulse's:
	//   Variation 4: sixteenths with half of them silent (x . . x . x . .), fading in from silence over the last six bars (it is not there before)
	//   Variation 5: sixteenths, five of every eight silent in another cycle, so it skips against the pulse's
	//   Variation 6: sixteenths up and down
	//   Variation 7: sixteenths over two octaves, the top of the chord leaping up an octave
	sparkPart := func(s arrange.Section) []score.Note {
		return arrange.PerBar(s, func(bar int) []score.Note {
			a := loud(s, bar).spark
			if a == 0 {
				return nil
			}
			c := chords[bar%8]
			t := []float64{c[1] + 24, c[2] + 24, c[3] + 24} // the triad, two octaves up
			var cycle []float64
			step := 0.25
			switch s.Name {
			case "Variation 4":
				cycle = []float64{t[0], 0, 0, t[2], 0, t[1], 0, 0}
			case "Variation 5":
				cycle = []float64{0, t[1], 0, 0, t[2], 0, t[0], 0, 0, t[2], 0, t[1], 0, 0, t[0], t[2]}
			case "Variation 6":
				cycle = []float64{t[0], t[1], t[2], t[1]}
			default: // Variation 7
				cycle = []float64{t[0], t[1], t[2], t[2] + 12, t[1], t[2], t[0] + 12, t[1]}
			}
			n := int(4/step + 0.5)
			notes := make([]score.Note, n)
			for i := range notes {
				if pitch := cycle[i%len(cycle)]; pitch != 0 {
					notes[i] = score.N(pitch, step)
					notes[i].Amp = a
				} else {
					notes[i] = score.Rest(step)
				}
			}
			return notes
		})
	}
	// the bells: a high arpeggio of soft mallets in eighths over the pulse, from Variation 4 (up and down; with rests in it; wider; widest)
	bellsPart := func(s arrange.Section) []score.Note {
		return arrange.PerBar(s, func(bar int) []score.Note {
			a := loud(s, bar).bells
			if a == 0 {
				return nil
			}
			c := chords[bar%8]
			var cycle []float64
			switch s.Name {
			case "Variation 4":
				cycle = []float64{c[1] + 12, c[2] + 12, c[3] + 12, c[2] + 12, c[1] + 12, c[2] + 12, c[3] + 12, c[2] + 12}
			case "Variation 5":
				cycle = []float64{c[1] + 12, c[2] + 12, 0, c[3] + 12, c[2] + 12, 0, c[1] + 12, c[3] + 12}
			case "Variation 6":
				cycle = []float64{c[1] + 12, c[2] + 12, c[3] + 12, c[2] + 24, c[3] + 12, c[2] + 12, c[1] + 12, c[3] + 12}
			default:
				cycle = []float64{c[1] + 12, c[2] + 12, c[3] + 12, c[2] + 24, c[3] + 24, c[2] + 24, c[3] + 12, c[2] + 12}
			}
			notes := score.Notes(0.5, cycle...)
			for i := range notes {
				notes[i].Amp = a
			}
			return notes
		})
	}
	// the lead: the tune, an octave up, over the pulse: in Variation 3 the melody of the round; then the four new rounds each play one of the variations of the tune the rounds
	// before had (the plain tune, the runs, the syncopated tune, the broad one in octaves)
	leadNotes := func(s arrange.Section) []score.Note {
		switch s.Name {
		case "Variation 4":
			return melody(arrange.Section{Name: "Theme", Bars: 8})
		case "Variation 5":
			return melody(arrange.Section{Name: "Variation 1", Bars: 8})
		case "Variation 6":
			return melody(arrange.Section{Name: "Variation 2", Bars: 8})
		case "Variation 7": // the broad tune
			return melody(arrange.Section{Name: "Variation 3", Bars: 8})
		}
		return melody(s) // Variation 3: the melody of the round
	}
	leadPart := func(s arrange.Section) []score.Note {
		// the notes are in bars of four beats: scale every note by the amplitude of the bar it sounds in (a bar of 0 is a rest)
		var out []score.Note
		beat := 0.0
		for _, n := range leadNotes(s) {
			bar := min(s.Bars-1, int(beat/4))
			a := loud(s, bar).lead
			n.Pitches = append([]float64(nil), n.Pitches...)
			for i := range n.Pitches {
				n.Pitches[i] += 12
			}
			n.Amp = a
			if a == 0 {
				n.Pitches = nil
			}
			out = append(out, n)
			beat += n.Beats
		}
		return out
	}
	// the bass: the root of the bar, two notes of two beats (a pulse of eighths from the fifth variation on)
	deepPart := func(s arrange.Section) []score.Note {
		return arrange.PerBar(s, func(bar int) []score.Note {
			a := loud(s, bar).bass
			if a == 0 {
				return nil
			}
			root := chords[bar%8][0] - 12
			if s.Index >= 7 { // Variation 5 and on
				return score.Shape(score.Notes(0.5, root, root, root+12, root, root, root+12, root, root+7), score.Hold(0.45), func(_ int, n *score.Note) { n.Amp = a })
			}
			return score.Shape(score.Notes(2, root, root), score.Hold(1.95), func(_ int, n *score.Note) { n.Amp = a })
		})
	}
	// the glass: two high notes of the chord on the last beat of the bar (and again on the second from the fourth variation on)
	glassPart := func(s arrange.Section) []score.Note {
		return arrange.PerBar(s, func(bar int) []score.Note {
			a := loud(s, bar).glass
			if a == 0 {
				return nil
			}
			c := chords[bar%8]
			var notes []score.Note
			if s.Index >= 6 { // Variation 4 and on
				notes = append(notes, score.Rest(1), score.N(c[3]+24, 0.5), score.N(c[2]+24, 0.5), score.Rest(1))
			} else {
				notes = append(notes, score.Rest(3))
			}
			notes = append(notes, score.N(c[2]+24, 0.5), score.N(c[3]+24, 0.5))
			for i := range notes {
				if !notes[i].IsRest() {
					notes[i].Amp, notes[i].Hold = a, 1.5
				}
			}
			return notes
		})
	}
	form.Part(p, pad, "pad", score.Config{Amp: 0.5, Legato: 1, Velocity: 0.6}, padPart)
	form.Part(p, pulse, "pulse", score.Config{Amp: 0.5, Legato: 0.8, Velocity: 0.6}, pulsePart)
	form.Part(p, bells, "bells", score.Config{Amp: 0.5, Legato: 0.9, Velocity: 0.6}, bellsPart)
	form.Part(p, spark, "spark", score.Config{Amp: 0.5, Legato: 0.7, Velocity: 0.6}, sparkPart)
	form.Part(p, lead, "lead", score.Config{Amp: 0.5, Legato: 0.97, Velocity: 0.7}, leadPart)
	form.Part(p, deep, "bass synth", score.Config{Amp: 0.5, Legato: 1, Velocity: 0.7}, deepPart)
	form.Part(p, glass, "glass", score.Config{Amp: 0.5, Legato: 1, Velocity: 0.6}, glassPart)

	// a channel for each, and a hall for the aftertouch to open
	mix := mixer.New(p)
	hall := fdnreverb.DefaultConfig()
	hall.Decay = 5
	hall.Mix = 1
	mix.Bus("hall", mixer.StripConfig{}, fdnreverb.New(hall).AddTo(p))
	// an echo of a dotted eighth for the synths
	echo := pingpong.DefaultConfig()
	echo.Feedback, echo.Mix = 0.42, 1
	mix.Bus("echo", mixer.StripConfig{Volume: -6}, pingpong.New(echo).AddTo(p))
	channel := mix.Channel("uno", uno, mixer.StripConfig{Volume: -2, Pan: -0.15, Sends: map[string]float64{"hall": baseSend}})
	answerChannel := mix.Channel("uno answer", uno2, mixer.StripConfig{Volume: -6, Pan: 0.3, Sends: map[string]float64{"hall": baseSend}})

	pianoChannel := mix.Channel("piano", keys, mixer.StripConfig{Volume: -2.5, Pan: 0.1, Sends: map[string]float64{"hall": 0.3}})
	padChannel := mix.Channel("pad", pad, mixer.StripConfig{Volume: -1.5, Sends: map[string]float64{"hall": 0.35}})
	pulseChannel := mix.Channel("pulse", pulse, mixer.StripConfig{Volume: 1, Sends: map[string]float64{"hall": 0.2}})
	sparkChannel := mix.Channel("spark", spark, mixer.StripConfig{Volume: 4, Pan: -0.35, Sends: map[string]float64{"hall": 0.3, "echo": 0.45}})
	bellsChannel := mix.Channel("bells", bells, mixer.StripConfig{Volume: -5, Pan: 0.3, Sends: map[string]float64{"hall": 0.4, "echo": 0.4}})
	leadChannel := mix.Channel("lead", lead, mixer.StripConfig{Volume: -1.5, Pan: 0.1, Sends: map[string]float64{"hall": 0.3, "echo": 0.3}})
	deepChannel := mix.Channel("bass synth", deep, mixer.StripConfig{Volume: 0})
	glassChannel := mix.Channel("glass", glass, mixer.StripConfig{Volume: -4.5, Pan: 0.35, Sends: map[string]float64{"hall": 0.5, "echo": 0.4}})

	// the leaning grows with every time round
	pressure := arrange.Sections{
		"Theme":        lean(form.Span("Theme"), 0.6, map[int]float64{3: 0.6, 7: 1}),
		"Answer":       lean(form.Span("Answer"), 0.8, map[int]float64{1: 0.5, 3: 0.8, 7: 1}),
		"Counterpoint": lean(form.Span("Counterpoint"), 1, map[int]float64{1: 0.6, 3: 0.9, 5: 0.7, 7: 1}),
		"Variation 1":  lean(form.Span("Variation 1"), 1, map[int]float64{1: 0.7, 3: 1, 5: 0.7, 7: 1}),
		"Variation 2":  lean(form.Span("Variation 2"), 1, map[int]float64{1: 0.8, 3: 1, 5: 0.8, 7: 1}),
		"Variation 3":  lean(form.Span("Variation 3"), 1, map[int]float64{0: 0.5, 1: 0.8, 3: 1, 5: 0.9, 7: 1}),
		"Variation 4":  lean(form.Span("Variation 4"), 1, map[int]float64{1: 0.8, 3: 1, 5: 0.9, 7: 1}),
		"Variation 5":  lean(form.Span("Variation 5"), 1, map[int]float64{1: 0.8, 3: 1, 5: 0.9, 7: 1}),
		"Variation 6":  lean(form.Span("Variation 6"), 1, map[int]float64{1: 0.8, 3: 1, 5: 0.9, 7: 1}),
		"Variation 7":  lean(form.Span("Variation 7"), 1, map[int]float64{0: 0.6, 1: 0.8, 3: 1, 5: 0.9, 7: 1}),
	}
	arrangement := arrange.NewArrangement(form).AutomateFunc(pressure.Else(baseSend), func(v float64) {
		channel.SetSend("hall", v)
		answerChannel.SetSend("hall", min(1, v*1.15)) // the answer sits a little further back, in the hall
	})
	pedal := arrange.Sections{}
	for _, name := range []string{"Counterpoint", "Variation 1", "Variation 2", "Variation 3", "Variation 4", "Variation 5", "Variation 6", "Variation 7"} {
		pedal[name] = form.Span(name).Pedal(0, 8)
	}
	arrangement.AutomateMessage(pedal, keys, "sustain")
	arrangement.Play(answerChannel, "Answer", "Counterpoint", "Variation 1", "Variation 2", "Variation 3", "Variation 4", "Variation 5", "Variation 6", "Variation 7")
	arrangement.Play(pianoChannel, "Counterpoint", "Variation 1", "Variation 2", "Variation 3", "Variation 4", "Variation 5", "Variation 6", "Variation 7")
	arrangement.Play(padChannel, "Variation 2", "Variation 3", "Variation 4", "Variation 5", "Variation 6", "Variation 7")
	arrangement.Play(pulseChannel, "Variation 2", "Variation 3", "Variation 4", "Variation 5", "Variation 6", "Variation 7")
	arrangement.Play(bellsChannel, "Variation 4", "Variation 5", "Variation 6", "Variation 7")
	arrangement.Play(sparkChannel, "Variation 4", "Variation 5", "Variation 6", "Variation 7")
	// the filters open through the synth variations, as in awaken (Hz): the pulse and the pad
	arrangement.AutomateMessage(arrange.Sections{"Variation 2": arrange.Linear(600, 900), "Variation 3": arrange.Linear(900, 1400), "Variation 4": arrange.Linear(1000, 1800),
		"Variation 5": arrange.Linear(1200, 2200), "Variation 6": arrange.Linear(1400, 2600), "Variation 7": arrange.Linear(1600, 3200)}, pulse, "cutoff")
	arrangement.AutomateMessage(arrange.Sections{"Variation 2": arrange.Linear(500, 800), "Variation 3": arrange.Linear(800, 1400), "Variation 4": arrange.Linear(1000, 1800),
		"Variation 5": arrange.Linear(1200, 2200), "Variation 6": arrange.Linear(1500, 2600), "Variation 7": arrange.Linear(1800, 3400)}, pad, "cutoff")
	arrangement.Play(leadChannel, "Variation 3", "Variation 4", "Variation 5", "Variation 6", "Variation 7")
	arrangement.Play(deepChannel, "Variation 3", "Variation 4", "Variation 5", "Variation 6", "Variation 7")
	arrangement.Play(glassChannel, "Variation 3", "Variation 4", "Variation 5", "Variation 6", "Variation 7")

	// the organs and the piano fade as the synths come in, over the two rounds they start in (a little in the first, more in the second), then come a little forward again
	// and stay there in the variations that follow, the synths round them
	steps := arrange.Sections{"Variation 2": arrange.Linear(0, -4), "Variation 3": arrange.Linear(-4, -12), "Variation 4": arrange.Linear(-12, -9), "Variation 5": arrange.Const(-9),
		"Variation 6": arrange.Const(-9), "Variation 7": arrange.Const(-9)}
	arrangement.AutomateFunc(steps.Else(0), func(db float64) {
		channel.SetVolume(-2 + db)
		answerChannel.SetVolume(-6 + db)
		pianoChannel.SetVolume(-2.5 + db)
	})
	arrangement.AddTo(p)

	p.Out(mix.Master())
	if *renderTo == "" {
		fmt.Println("playing, Ctrl-C to stop")
		if err := p.Listen(); err != nil {
			panic(err)
		}
		return
	}
	stats, err := render.ToFile(p, *renderTo, render.Options{Seconds: arrangement.Duration(), Tail: 14})
	if err != nil {
		panic(err)
	}
	fmt.Println(stats)
}
