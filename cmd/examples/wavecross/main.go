// Wavecross: a miniature (about a minute) of the wave sequence synth, light (never more than three parts at once) and warm, in D major at 76 bpm over
// four chords, D Bm G A, a bar each. It looks at the cross: the hours of darkness, the dawn, "It is finished", and the rest after it. Every sound of it is
// the wave sequence synth, the sections are short and each shows one thing it does:
//
//	Toll      (2 bars)  the church bell (the preset of that name: three bells a little apart in pitch, which beat, and a ring of nine seconds)
//	Dawn      (2 bars)  a pad that opens and closes by itself (three tables take turns, a slow LFO moves the filter)
//	Mallets   (4 bars)  the phasing mallet: one figure on two sequences, the second a little slower, so the two drift apart (the preset of that name)
//	Sparkle   (2 bars)  the sparkle figure, fast and high, over the pad (the preset of that name)
//	Sung      (4 bars)  a tune inside one note: the pitches of its steps are the tune, sung through a pipe, with the pad
//	Together  (4 bars)  the mallets and the sparkle on one note each, over the chords: the fullest, and still three parts
//	Rest      (2 bars)  the chords go home (G, A, D), the last strike of the bell
//
// Both figures stay on D (an octave and a pentatonic of it), which all four chords hold, so one long note of each lasts through the chords.
//
//	go run ./cmd/examples/wavecross
//	go run ./cmd/examples/wavecross -render cross.wav
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	paengine "github.com/almerlucke/psalm/audio/portaudio"
	"github.com/almerlucke/psalm/blocks/modmatrix"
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
	chrd = [4][]float64{{50, 57, 62, 66}, {47, 54, 59, 62}, {43, 50, 55, 59}, {45, 52, 57, 61}} // D, Bm, G, A
	home = [4]int{2, 3, 0, 0}                                                                   // the chords of the last section: G, A, D
)

func base(tables []string, mode wavesequence.Mode, steps ...wavesequence.Step) wavesequence.Config {
	cfg := wavesequence.DefaultConfig()
	cfg.Tables = nil
	for _, n := range tables {
		cfg.Tables = append(cfg.Tables, gen.Named(n))
	}
	cfg.Steps, cfg.Mode = steps, mode
	cfg.Cutoff, cfg.Resonance, cfg.KeyTrack = 5000, 0.1, 0.4
	cfg.Level = 0.9
	cfg.AmpEnv = *adsr.NewSetting(1.0, 5.0, 0.9, 500.0, 1.0, 250.0)
	return cfg
}

func rest(length float64) wavesequence.Step                { s := S(0, 0, 0, length, 0); s.Level = 0; return s }
func lvl(s wavesequence.Step, l float64) wavesequence.Step { s.Level = l; return s }

// the voices

// pad: a pipe, a harmonium and a chorused saw, taking turns a beat or two at a time, so the chord opens and closes slowly; a slow LFO breathes through its
// filter, and a harder note is brighter
func pad() wavesequence.Config {
	cfg := base([]string{"pipe", "harmonium", "chorusSaw"}, wavesequence.Loop,
		S(0, 0.30, 0, 8, 1), S(1, 0.45, 0, 8, 1), S(2, 0.35, 0, 8, 1), S(0, 0.60, 0, 8, 1), S(1, 0.30, 0, 8, 1), S(2, 0.55, 0, 8, 1))
	cfg.Unison, cfg.Detune, cfg.Spread = 4, 12, 1
	cfg.Cutoff, cfg.Level = 3200, 0.7
	cfg.AmpEnv = *adsr.NewSetting(1.0, 1100.0, 0.95, 900.0, 1.0, 1600.0)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "cutoff", Amount: 0.3}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "position", Amount: 0.1}
	cfg.LFO1Rate, cfg.LFO2Rate = 0.11, 0.07
	return cfg
}

// tune: four bars of a tune inside one note. The steps are the pitches (the note it is played on is D4, 62), each as long as the notes of it (sixteenths),
// and they run into each other: it is sung through a pipe, and the position of the pipe is a little higher at the high notes
func tune(notes [][2]float64) wavesequence.Config {
	var st []wavesequence.Step
	for _, n := range notes {
		st = append(st, S(0, 0.15+0.025*(n[0]-62-5), n[0]-62, n[1], 0.8))
	}
	cfg := base([]string{"pipe", "tine"}, wavesequence.OneShot, st...)
	cfg.Unison, cfg.Detune = 2, 6
	cfg.Cutoff, cfg.Level, cfg.KeyTrack = 4500, 0.85, 0.3
	cfg.AmpEnv = *adsr.NewSetting(1.0, 250.0, 0.95, 400.0, 1.0, 1400.0)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "pitch", Amount: 0.004} // a little breath in the pitch
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.15}
	cfg.LFO1Rate = 5
	return cfg
}

// the tune: [midi note, sixteenths]; four bars of 16 each
var (
	tuneOne = [][2]float64{{69, 8}, {66, 4}, {69, 4}, {71, 8}, {69, 4}, {66, 4}, {71, 6}, {69, 2}, {67, 8}, {73, 8}, {76, 4}, {73, 4}}
)

// chordAt is the chord of a bar of a section: the progression, or the way home in the last
func chordAt(s arrange.Section, b int) int {
	if s.Name == "Rest" {
		return home[b%4]
	}
	return b % 4
}

func long(s arrange.Section, bars int, pitch float64) []score.Note { // one note for some bars
	return []score.Note{score.Notes(float64(bars)*4-0.1, pitch)[0], score.Rest(0.1)}
}

func main() {
	renderTo := flag.String("render", "", "render to this WAV file instead of playing")
	solo := flag.String("solo", "", "play only this part (pad, bell, mallets, sparkle, tune)")
	flag.Parse()
	psalm.PushConfig(psalm.Config{BPM: 76, PPQ: 240, SampleRate: 44100, BufferSize: 512})
	var p *psalm.Psalm
	if *renderTo != "" {
		p = psalm.New(nil)
	} else {
		p = psalm.New(paengine.New(psalm.SampleRate(), psalm.BufferSize()))
	}
	defer p.Close()

	form := arrange.NewForm(
		arrange.Section{Name: "Toll", Bars: 2}, arrange.Section{Name: "Dawn", Bars: 2}, arrange.Section{Name: "Mallets", Bars: 4},
		arrange.Section{Name: "Sparkle", Bars: 2}, arrange.Section{Name: "Sung", Bars: 4}, arrange.Section{Name: "Together", Bars: 4},
		arrange.Section{Name: "Rest", Bars: 2})
	mix := mixer.New(p)
	hall := fdnreverb.DefaultConfig()
	hall.Decay, hall.Mix = 3.2, 1
	mix.Bus("hall", mixer.StripConfig{}, fdnreverb.New(hall).AddTo(p))

	type part struct {
		name   string
		cfg    wavesequence.Config
		voices int
		sc     arrange.Score
		vol    float64
		send   float64
		vel    float64
	}
	bellAt := func(s arrange.Section, b int) []score.Note { // the church bell strikes the root of the chord (it sounds an octave below the note)
		return []score.Note{score.Notes(3.5, chrd[chordAt(s, b)][0]+12)[0], score.Rest(0.5)}
	}
	// the part is playing in a section, from the bar of it (a bar without notes is a rest)
	from := func(s arrange.Section, names ...string) bool { return arrange.In(s, names...) }
	padOn := func(s arrange.Section, b int) bool {
		switch s.Name {
		case "Dawn", "Sparkle", "Sung", "Together", "Rest":
			return true
		case "Mallets":
			return b >= 2 // the pad comes in under the mallets at their third bar
		}
		return false
	}
	// one long note of a figure from the bar it starts for the bars it lasts
	figure := func(sec string, at, bars int, pitch float64) arrange.Score {
		return arrange.Bars(sec, func(s arrange.Section, b int) []score.Note {
			if b == at {
				return long(s, bars, pitch)
			}
			return nil
		})
	}
	parts := []part{
		{"pad", pad(), 8, func(s arrange.Section) []score.Note {
			return arrange.PerBar(s, func(b int) []score.Note {
				if !padOn(s, b) {
					return nil
				}
				up := make([]float64, 0, 4)
				oct := 12.0 // an octave above the chord: light; under the tune, where it would hide it, the chord as it is
				if s.Name == "Sung" {
					oct = 0
				}
				for _, n := range chrd[chordAt(s, b)] {
					up = append(up, n+oct)
				}
				return []score.Note{score.Chord(up, 3.9), score.Rest(0.1)}
			})
		}, -16, 0.4, 0.7},
		{"bell", wavesequence.Presets["churchBell"](), 3, func(s arrange.Section) []score.Note {
			return arrange.PerBar(s, func(b int) []score.Note {
				switch {
				case s.Name == "Toll", s.Name == "Mallets" && b == 0:
					return bellAt(s, b)
				case s.Name == "Rest" && b == 1: // the last, when the chords are home
					return bellAt(s, b)
				}
				return nil
			})
		}, -5, 0.45, 0.85},
		// the presets of the synth, as they are
		{"mallets", wavesequence.Presets["phasingMallet"](), 1, func(s arrange.Section) []score.Note {
			switch s.Name {
			case "Mallets":
				return long(s, 4, 62)
			case "Together":
				return long(s, 4, 62)
			}
			return nil
		}, -8, 0.4, 0.7},
		{"sparkle", wavesequence.Presets["sparkleFigure"](), 1, func(s arrange.Section) []score.Note {
			if from(s, "Sparkle", "Together") {
				return long(s, s.Bars, 50)
			}
			return nil
		}, -8, 0.45, 0.7},
		{"tune", tune(tuneOne), 1, figure("Sung", 0, 4, 62), -5, 0.4, 0.9},
	}
	for _, pt := range parts {
		if *solo != "" && pt.name != *solo {
			continue
		}
		synth := wavesequence.NewPoly(pt.cfg, pt.voices).AddTo(p)
		form.Part(p, synth, pt.name, score.Config{Velocity: pt.vel}, pt.sc)
		mix.Channel(pt.name, synth, mixer.StripConfig{Volume: pt.vol - 4, Sends: map[string]float64{"hall": pt.send}})
	}
	arrangement := arrange.NewArrangement(form).PrintSections(true)
	arrangement.AddTo(p)
	p.Out(mix.Master())

	if *renderTo != "" {
		stats, err := render.ToFile(p, *renderTo, render.Options{Seconds: arrangement.Duration(), Tail: 7})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(stats)
		return
	}
	fmt.Println("playing, Ctrl-C to stop")
	_ = p.Listen()
}
