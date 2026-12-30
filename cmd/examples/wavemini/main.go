// Wavemini: a miniature (about a minute) of the wave sequence synth, with the ideas of its tour put together, in D minor over four chords, Dm Bb Gm A,
// a bar each. Every sound of it is the wave sequence synth, and what plays in time is made inside the notes:
//
//	Intro  (4 bars)  the choir (a chord of voices that walk the vowels) and the echo (one bell that comes back higher and softer)
//	Groove (8 bars)  the growl (a bass whose timbre has a rhythm), the chopped chord (a gate made of the levels of the steps), the plucked rhythm
//	                 (a wave and its rests); the last two bars the rough tone rises under it (steps so fast that they are a timbre)
//	Lift   (8 bars)  all that, and the melody that is inside one note (the pitches of the steps are the tune, the vowels move), the choir under it
//	Out    (4 bars)  the choir and the echoes, the chords one by one
//
//	go run ./cmd/examples/wavemini
//	go run ./cmd/examples/wavemini -render mini.wav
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

var (
	S    = wavesequence.S
	chrd = [4][]float64{{50, 57, 62, 65}, {46, 53, 58, 62}, {43, 50, 55, 58}, {45, 52, 57, 61}} // Dm, Bb, Gm, A
	root = [4]float64{38, 34, 31, 33}                                                           // the bass of each
)

func base(tables []string, mode wavesequence.Mode, steps ...wavesequence.Step) wavesequence.Config {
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

func rest(length float64) wavesequence.Step                { s := S(0, 0, 0, length, 0); s.Level = 0; return s }
func lvl(s wavesequence.Step, l float64) wavesequence.Step { s.Level = l; return s }

// the voices
func choir() wavesequence.Config {
	cfg := base([]string{"vowels"}, wavesequence.Loop,
		S(0, 0.05, 0, 8, 1), S(0, 0.35, 0, 8, 1), S(0, 0.65, 0, 8, 1), S(0, 0.95, 0, 8, 1), S(0, 0.5, 0, 8, 1), S(0, 0.2, 0, 8, 1))
	cfg.AmpEnv = *adsr.NewSetting(1.0, 500.0, 0.9, 700.0, 1.0, 900.0)
	cfg.Cutoff, cfg.Level = 5000, 0.7
	return cfg
}

func echo() wavesequence.Config {
	return base([]string{"bell"}, wavesequence.OneShot,
		lvl(S(0, 0.0, 0, 3, 0.3), 1), lvl(S(0, 0.1, 12, 3, 0.3), 0.7), lvl(S(0, 0.2, 19, 3, 0.3), 0.5),
		lvl(S(0, 0.3, 24, 3, 0.3), 0.35), lvl(S(0, 0.4, 28, 3, 0.3), 0.25), lvl(S(0, 0.5, 31, 3, 0.3), 0.18), rest(8))
}

func chop() wavesequence.Config {
	var steps []wavesequence.Step
	for i, l := range []float64{1, 0, 0.45, 1, 0, 0.45, 1, 0.25, 1, 0, 0.45, 1, 0.25, 0, 0.7, 0.3} {
		steps = append(steps, lvl(S(0, 0.55+0.02*float64(i%4), 0, 1, 0), l))
	}
	cfg := base([]string{"pdSaw"}, wavesequence.Loop, steps...)
	cfg.Cutoff = 3200
	return cfg
}

func growl() wavesequence.Config {
	pos := []float64{0.0, 0.9, 0.4, 0.9, 0.0, 0.7, 0.2, 1.0}
	semi := []float64{0, 0, 0, 12, 0, 0, 7, 0}
	var steps []wavesequence.Step
	for i := range pos {
		steps = append(steps, S(0, pos[i], semi[i], 1, 0.2))
	}
	cfg := base([]string{"fm"}, wavesequence.Loop, steps...)
	cfg.Cutoff, cfg.Resonance, cfg.Level = 2600, 0.25, 0.8
	return cfg
}

func pluck() wavesequence.Config {
	return base([]string{"karplus"}, wavesequence.Loop,
		lvl(S(0, 0.2, 0, 1, 0), 1), rest(2), lvl(S(0, 0.2, 7, 1, 0), 0.8), rest(2), lvl(S(0, 0.3, 12, 1, 0), 0.9), rest(1),
		lvl(S(0, 0.2, 0, 1, 0), 0.7), rest(1), lvl(S(0, 0.2, 12, 1, 0), 0.9), rest(2))
}

func tune() wavesequence.Config {
	return base([]string{"vowels"}, wavesequence.Loop,
		S(0, 0.10, 0, 2, 0.4), S(0, 0.40, 3, 2, 0.4), S(0, 0.70, 7, 3, 0.4), S(0, 0.90, 5, 1, 0.4),
		S(0, 0.50, 3, 2, 0.4), S(0, 0.20, 0, 2, 0.4), S(0, 0.80, -2, 2, 0.4), S(0, 0.00, 0, 2, 0.4))
}

func rough() wavesequence.Config {
	cfg := base([]string{"oddEven", "walsh", "stretch", "pdSaw"}, wavesequence.Loop,
		S(0, 0.2, 0, 1, 0.5), S(1, 0.5, 0, 1, 0.5), S(2, 0.9, 0, 1, 0.5), S(3, 0.7, 0, 1, 0.5))
	cfg.Rate = 24
	cfg.Cutoff = 4500
	cfg.AmpEnv = *adsr.NewSetting(1.0, 1500.0, 0.9, 800.0, 1.0, 400.0)
	return cfg
}

func chordBar(i int) []score.Note { return []score.Note{score.Chord(chrd[i], 3.5), score.Rest(0.5)} }
func rootBar(i int, up float64) []score.Note {
	return []score.Note{score.Notes(3.5, root[i]+up)[0], score.Rest(0.5)}
}

func main() {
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

	form := arrange.NewForm(
		arrange.Section{Name: "Intro", Bars: 4}, arrange.Section{Name: "Groove", Bars: 8},
		arrange.Section{Name: "Lift", Bars: 8}, arrange.Section{Name: "Out", Bars: 4})
	mix := mixer.New(p)
	hall := fdnreverb.DefaultConfig()
	hall.Decay, hall.Mix = 2.4, 1
	mix.Bus("hall", mixer.StripConfig{}, fdnreverb.New(hall).AddTo(p))

	// the parts: the name, its voice, how many voices, the notes by section, the volume (dB) and the send of the hall
	type part struct {
		name   string
		cfg    wavesequence.Config
		voices int
		sc     arrange.Score
		vol    float64
		send   float64
		vel    float64
	}
	in := func(names ...string) func(s arrange.Section) bool {
		return func(s arrange.Section) bool { return arrange.In(s, names...) }
	}
	by := func(f func(s arrange.Section) bool, notes func(i int) []score.Note) arrange.Score {
		return func(s arrange.Section) []score.Note {
			if !f(s) {
				return nil
			}
			return arrange.PerBar(s, func(b int) []score.Note { return notes(b % 4) })
		}
	}
	parts := []part{
		{"choir", choir(), 4, by(in("Intro", "Lift", "Out"), chordBar), -13, 0.3, 0.7},
		{"echo", echo(), 2, func(s arrange.Section) []score.Note {
			// a bell at the start of every section and at the half of the long ones, an octave and a half above the chord
			return arrange.PerBar(s, func(b int) []score.Note {
				if b == 0 || (s.Bars >= 8 && b == 4) || (s.Name == "Out" && b%2 == 0) {
					return []score.Note{score.Notes(3.5, chrd[b%4][2]+12)[0], score.Rest(0.5)}
				}
				return nil
			})
		}, -6, 0.35, 0.8},
		{"chop", chop(), 4, by(in("Groove", "Lift"), chordBar), -17, 0.2, 0.8},
		{"growl", growl(), 1, by(in("Groove", "Lift"), func(i int) []score.Note { return rootBar(i, 0) }), -8, 0.05, 0.85},
		{"pluck", pluck(), 2, by(in("Groove", "Lift"), func(i int) []score.Note { return rootBar(i, 24) }), -8, 0.3, 0.75},
		{"tune", tune(), 1, by(in("Lift"), func(i int) []score.Note { return rootBar(i, 24) }), -8, 0.3, 0.8},
		{"rough", rough(), 1, func(s arrange.Section) []score.Note {
			if s.Name != "Groove" {
				return nil
			}
			return arrange.PerBar(s, func(b int) []score.Note { // the last two bars of the groove: one note, rising (its envelope is slow)
				if b == 6 {
					return []score.Note{score.Notes(7.9, 50)[0], score.Rest(0.1)}
				}
				return nil // (the note lasts through bar 7)
			})
		}, -10, 0.3, 0.8},
	}
	for _, pt := range parts {
		synth := wavesequence.NewPoly(pt.cfg, pt.voices).AddTo(p)
		form.Part(p, synth, pt.name, score.Config{Velocity: pt.vel}, pt.sc)
		mix.Channel(pt.name, synth, mixer.StripConfig{Volume: pt.vol - 4, Sends: map[string]float64{"hall": pt.send}})
	}
	arrangement := arrange.NewArrangement(form).PrintSections(true)
	arrangement.AddTo(p)
	p.Out(mix.Master())

	if *renderTo != "" {
		stats, err := render.ToFile(p, *renderTo, render.Options{Seconds: arrangement.Duration(), Tail: 5})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(stats)
		return
	}
	fmt.Println("playing, Ctrl-C to stop")
	_ = p.Listen()
}
