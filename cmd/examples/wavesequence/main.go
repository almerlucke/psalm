// Wavesequence: a tour of the wave sequence synth, each of its settings playing four bars of a bass note that moves (D, Bb, G, A), so what the
// sequence does with one note is heard: a note that is an arpeggio, a note that talks, a bell that fades, a rhythm of rests, a sweep, a flourish
// that holds its last step, a slow pad, a chord chopped by the levels of its steps, a melody inside one note, an echo made by one oscillator, steps so
// fast that they are a timbre, a bass whose timbre has a rhythm, a chord of voices that walk the vowels. Every note starts the sequence again at its
// first step. The name of each prints as it starts.
//
//	go run ./cmd/examples/wavesequence                  all of them (about 2.5 minutes)
//	go run ./cmd/examples/wavesequence -only 3          one of them (the number prints)
//	go run ./cmd/examples/wavesequence -from 10         from the tenth to the end (the newest six: about a minute)
//	go run ./cmd/examples/wavesequence -render ws.wav   render it
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	paengine "github.com/almerlucke/psalm/audio/portaudio"
	"github.com/almerlucke/psalm/modules/controls/arrange"
	"github.com/almerlucke/psalm/modules/controls/score"
	"github.com/almerlucke/psalm/modules/effects/fdnreverb"
	"github.com/almerlucke/psalm/modules/mixer"
	"github.com/almerlucke/psalm/synths/wavesequence"
	"github.com/almerlucke/psalm/synths/wavetable/gen"
	"github.com/almerlucke/psalm/tools/render"
)

type demo struct {
	name  string
	cfg   wavesequence.Config
	notes []score.Note // what is played: the bass line when nil
}

// chords is four bars of chords (Dm, Bb, Gm, A) for the demos that want a chord, a bar each
func chords() []score.Note {
	var ns []score.Note
	for _, c := range [][]float64{{50, 57, 62, 65}, {46, 53, 58, 62}, {43, 50, 55, 58}, {45, 52, 57, 61}} {
		ns = append(ns, score.Chord(c, 3.5), score.Rest(0.5))
	}
	return ns
}

func main() {
	only := flag.Int("only", 0, "play only this one of the demos (1 is the first; 0 is all)")
	from := flag.Int("from", 1, "start at this one of the demos, and play to the end")
	renderTo := flag.String("render", "", "render to this WAV file instead of playing")
	flag.Parse()
	psalm.PushConfig(psalm.Config{BPM: 100, PPQ: 240, SampleRate: 44100, BufferSize: 512})
	var p *psalm.Psalm
	if *renderTo != "" {
		p = psalm.New(nil)
	} else {
		p = psalm.New(paengine.New(psalm.SampleRate(), psalm.BufferSize()))
	}
	defer p.Close()

	S := wavesequence.S
	// base: a low pass filter that is mostly open, the amplitude envelope a short attack and a release
	base := func(tables []string, mode wavesequence.Mode, steps ...wavesequence.Step) wavesequence.Config {
		cfg := wavesequence.DefaultConfig()
		cfg.Tables = nil
		for _, n := range tables {
			cfg.Tables = append(cfg.Tables, gen.Named(n))
		}
		cfg.Steps, cfg.Mode = steps, mode
		cfg.Cutoff, cfg.Resonance, cfg.KeyTrack = 7000, 0.15, 0.4
		cfg.Level = 0.9
		cfg.AmpEnv = *adsr.NewSetting(1.0, 5.0, 0.9, 500.0, 1.0, 250.0)
		return cfg
	}
	up := func(n float64) []score.Note { return score.Transpose(bassLine(), n) }
	rest := func(length float64) wavesequence.Step { s := S(0, 0, 0, length, 0); s.Level = 0; return s }
	lvl := func(s wavesequence.Step, l float64) wavesequence.Step { s.Level = l; return s }

	demos := []demo{
		// a note that is an arpeggio: the same wave at four pitches, in eighths, hard cuts
		{"1 one note, four pitches: 0, 12, 7, 12 (eighths, hard cuts)", base([]string{"pdSaw"}, wavesequence.Loop,
			S(0, 0.5, 0, 2, 0), S(0, 0.5, 12, 2, 0), S(0, 0.5, 7, 2, 0), S(0, 0.5, 12, 2, 0)), nil},
		// a note that talks: the positions of the vowels table, a beat each, crossfaded
		{"2 vowels: a beat a vowel, crossfaded", base([]string{"vowels"}, wavesequence.Loop,
			S(0, 0.0, 0, 4, 0.7), S(0, 0.25, 0, 4, 0.7), S(0, 0.5, 0, 4, 0.7), S(0, 0.75, 0, 4, 0.7)), nil},
		// a bell whose strike and soft tone take turns: the bell table at its two ends
		{"3 bell: the strike, the soft tone, the strike an octave up", base([]string{"bell"}, wavesequence.Loop,
			S(0, 0.0, 0, 6, 0.8), S(0, 1.0, 0, 6, 0.8), S(0, 0.0, 12, 4, 0.5)), nil},
		// a rhythm of rests: a plucked wave (karplus) in a pattern, one note and no sequencer
		{"4 rests: a rhythm of one plucked wave (3 + 3 + 2, a rest, 2 + 3)", base([]string{"karplus"}, wavesequence.Loop,
			lvl(S(0, 0.2, 0, 1, 0), 1), rest(2), lvl(S(0, 0.2, 7, 1, 0), 0.8), rest(2), lvl(S(0, 0.3, 12, 1, 0), 0.9), rest(1),
			lvl(S(0, 0.2, 0, 1, 0), 0.7), rest(1), lvl(S(0, 0.2, 12, 1, 0), 0.9), rest(2)), nil},
		// a sweep: ping pong through eight positions of the fm table, crossfaded, a note's worth of sweep up and back
		{"5 sweep: ping pong through eight places of the fm table", base([]string{"fm"}, wavesequence.PingPong,
			S(0, 0.00, 0, 2, 0.9), S(0, 0.14, 0, 2, 0.9), S(0, 0.28, 0, 2, 0.9), S(0, 0.42, 0, 2, 0.9),
			S(0, 0.57, 0, 2, 0.9), S(0, 0.71, 0, 2, 0.9), S(0, 0.85, 0, 2, 0.9), S(0, 1.00, 0, 2, 0.9)), nil},
		// a flourish: it climbs in sixteenths and holds the top (one shot)
		{"6 flourish: it climbs 0 2 4 7 9 12 16 19 in sixteenths and holds the top (one shot)", base([]string{"stackedFM"}, wavesequence.OneShot,
			S(0, 0.2, 0, 1, 0), S(0, 0.2, 2, 1, 0), S(0, 0.2, 4, 1, 0), S(0, 0.2, 7, 1, 0), S(0, 0.2, 9, 1, 0),
			S(0, 0.2, 12, 1, 0), S(0, 0.2, 16, 1, 0), S(0, 0.2, 19, 8, 0)), nil},
		// a slow pad: two tables that take turns for four beats each, crossfaded the whole way
		{"7 slow: walsh and ring fm take turns, four beats each, always crossfading", func() wavesequence.Config {
			cfg := base([]string{"walsh", "ringFM"}, wavesequence.Loop,
				S(0, 0.3, 0, 16, 1), S(1, 0.2, 0, 16, 1), S(0, 0.7, 7, 16, 1), S(1, 0.6, 0, 16, 1))
			cfg.AmpEnv = *adsr.NewSetting(1.0, 600.0, 0.9, 800.0, 1.0, 900.0)
			cfg.Cutoff = 3500
			return cfg
		}(), nil},
		// a texture: steps of different tables and pitches, short, crossfaded a little
		{"8 texture: six different waves of three tables, short, crossfaded a little", base([]string{"stretch", "oddEven", "pdSaw"}, wavesequence.Loop,
			S(0, 0.1, 0, 3, 0.3), S(1, 0.8, 12, 3, 0.3), S(2, 0.4, 7, 3, 0.3), S(0, 0.9, 0, 3, 0.3), S(1, 0.2, 19, 3, 0.3), S(2, 0.8, 5, 3, 0.3)), nil},
		// the same arpeggio as 1, a wave of the table that is bright at its end, twice as fast (Rate 2)
		{"9 the same as 1, twice as fast (the rate)", func() wavesequence.Config {
			cfg := base([]string{"pdSaw"}, wavesequence.Loop, S(0, 0.5, 0, 2, 0), S(0, 0.5, 12, 2, 0), S(0, 0.5, 7, 2, 0), S(0, 0.5, 12, 2, 0))
			cfg.Rate = 2
			return cfg
		}(), nil},

		// a chord, chopped: one pad wave, the level of the steps in a sixteenth pattern, no envelope or LFO doing it
		{"10 chopped: a chord, a gate of sixteenths made of the levels of the steps", func() wavesequence.Config {
			pat := []float64{1, 0, 0.45, 1, 0, 0.45, 1, 0.25, 1, 0, 0.45, 1, 0.25, 0, 0.7, 0.3}
			var steps []wavesequence.Step
			for i, l := range pat {
				steps = append(steps, lvl(S(0, 0.55+0.02*float64(i%4), 0, 1, 0), l))
			}
			cfg := base([]string{"pdSaw"}, wavesequence.Loop, steps...)
			cfg.Cutoff = 3200
			return cfg
		}(), chords()},
		// a melody inside one note: the pitches of the steps are the tune, the vowels move, and the note transposes the whole of it
		{"11 a melody in one note: the tune is in the steps (0 3 7 5 3 0 -2 0), the vowels move", base([]string{"vowels"}, wavesequence.Loop,
			S(0, 0.10, 0, 2, 0.4), S(0, 0.40, 3, 2, 0.4), S(0, 0.70, 7, 3, 0.4), S(0, 0.90, 5, 1, 0.4),
			S(0, 0.50, 3, 2, 0.4), S(0, 0.20, 0, 2, 0.4), S(0, 0.80, -2, 2, 0.4), S(0, 0.00, 0, 2, 0.4)), up(12)},
		// an echo from one oscillator: the bell again and again, each higher and softer, then silence (one shot)
		{"12 echoes: the bell comes back an octave, a fifth, an octave higher, softer each time (one shot)", base([]string{"bell"}, wavesequence.OneShot,
			lvl(S(0, 0.0, 0, 3, 0.3), 1), lvl(S(0, 0.1, 12, 3, 0.3), 0.7), lvl(S(0, 0.2, 19, 3, 0.3), 0.5),
			lvl(S(0, 0.3, 24, 3, 0.3), 0.35), lvl(S(0, 0.4, 28, 3, 0.3), 0.25), lvl(S(0, 0.5, 31, 3, 0.3), 0.18), rest(8)), up(12)},
		// steps so short that they are the timbre: at a rate of 24 a step is 6 ms
		{"13 audio rate: four steps of 6 ms, they are not heard as steps but as one rough tone", func() wavesequence.Config {
			cfg := base([]string{"oddEven", "walsh", "stretch", "pdSaw"}, wavesequence.Loop,
				S(0, 0.2, 0, 1, 0.5), S(1, 0.5, 0, 1, 0.5), S(2, 0.9, 0, 1, 0.5), S(3, 0.7, 0, 1, 0.5))
			cfg.Rate = 24
			cfg.Cutoff = 4500
			return cfg
		}(), nil},
		// a bass with a rhythm of timbre: eight sixteenths, the fm table moves between plain and harsh
		{"14 growl: a bass whose timbre has a rhythm (eight sixteenths, plain to harsh)", func() wavesequence.Config {
			pos := []float64{0.0, 0.9, 0.4, 0.9, 0.0, 0.7, 0.2, 1.0}
			semi := []float64{0, 0, 0, 12, 0, 0, 7, 0}
			var steps []wavesequence.Step
			for i := range pos {
				steps = append(steps, S(0, pos[i], semi[i], 1, 0.2))
			}
			cfg := base([]string{"fm"}, wavesequence.Loop, steps...)
			cfg.Cutoff, cfg.Resonance, cfg.Level = 2600, 0.25, 0.8
			return cfg
		}(), up(-12)},
		// a chord of voices that each move through the vowels, slowly: a choir that is a table walk
		{"15 choir: a chord, every voice walks the vowels, two beats a vowel, always crossfading", func() wavesequence.Config {
			cfg := base([]string{"vowels"}, wavesequence.Loop,
				S(0, 0.05, 0, 8, 1), S(0, 0.35, 0, 8, 1), S(0, 0.65, 0, 8, 1), S(0, 0.95, 0, 8, 1), S(0, 0.5, 0, 8, 1), S(0, 0.2, 0, 8, 1))
			cfg.AmpEnv = *adsr.NewSetting(1.0, 500.0, 0.9, 700.0, 1.0, 900.0)
			cfg.Cutoff, cfg.Level = 5000, 0.7
			return cfg
		}(), chords()},
	}

	// the demos that measured louder or softer than the rest (dB)
	trims := map[int]float64{10: -9, 12: 2, 15: -5}
	var chosen []demo
	for i, d := range demos {
		if (*only == 0 && i+1 >= *from) || *only == i+1 {
			chosen = append(chosen, d)
		}
	}
	if len(chosen) == 0 {
		log.Fatalf("there are %d demos", len(demos))
	}
	var sections []arrange.Section
	for _, d := range chosen {
		sections = append(sections, arrange.Section{Name: d.name, Bars: 4})
	}
	form := arrange.NewForm(sections...)

	mix := mixer.New(p)
	hall := fdnreverb.DefaultConfig()
	hall.Decay, hall.Mix = 2.4, 1
	mix.Bus("hall", mixer.StripConfig{}, fdnreverb.New(hall).AddTo(p))
	for _, d := range chosen {
		synth := wavesequence.NewPoly(d.cfg, 4).AddTo(p)
		form.Part(p, synth, d.name, score.Config{Velocity: 0.8}, arrange.Only(d.name, func(arrange.Section) []score.Note {
			if d.notes != nil {
				return d.notes
			}
			return bassLine()
		}))
		var n int
		_, _ = fmt.Sscanf(d.name, "%d", &n) // the number of the demo: a few of them are balanced by ear (by measure: they were louder or softer than the others)
		mix.Channel(d.name, synth, mixer.StripConfig{Volume: -8 + trims[n], Sends: map[string]float64{"hall": 0.2}})
	}
	arrangement := arrange.NewArrangement(form).PrintSections(true)
	arrangement.AddTo(p)
	p.Out(mix.Master())

	if *renderTo != "" {
		stats, err := render.ToFile(p, *renderTo, render.Options{Seconds: arrangement.Duration(), Tail: 4})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(stats)
		return
	}
	fmt.Println("playing, Ctrl-C to stop")
	_ = p.Listen()
}

// bassLine is four bars of a note that moves, D, Bb, G, A, a bar each
func bassLine() []score.Note {
	return score.MustParse(`D3:3.5 r:0.5 | Bb2:3.5 r:0.5 | G2:3.5 r:0.5 | A2:3.5 r:0.5`)
}
