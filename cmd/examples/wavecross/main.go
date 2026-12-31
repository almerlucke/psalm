// Wavecross: a miniature (about three minutes) of the wave sequence synth, light (never more than three parts at once) and warm, in D major at 76 bpm over
// four chords, D Bm G A, a bar each. It looks at the cross: the hours of darkness, the dawn, "It is finished", and the rest after it. Every sound of it is
// the wave sequence synth, the sections are short and each shows one thing it does:
//
//	Toll      (2 bars)  a bell strikes (the church bell of the library's presets: three bells a little apart in pitch, which beat)
//	Dawn      (2 bars)  a pad that opens and closes by itself (three tables take turns, a slow LFO moves the filter)
//	Mallets   (4 bars)  a phasing figure: one figure on two sequences, the second a little slower, so the two drift apart (a preset of the synth)
//	Sparkle   (2 bars)  a fast, high figure over the pad (a preset of the synth)
//	Sung      (4 bars)  a tune inside one note: the pitches of its steps are the tune, sung through a pipe, with the pad
//	Together  (4 bars)  the mallets and the sparkle on one note each, over the chords: the fullest, and still three parts
//	Rest      (2 bars)  the chords go home (G, A, D), the last strike of the bell
//
// That is a round of 20 bars, and it goes three times, each time with other presets, another tune and another rhythm:
//
//	Round 1  the church bell, the phasing mallet and the sparkle figure; the pad holds each chord for the bar; the tune of long notes
//	Round 2  tubular bells, five against seven bells (on B) and three against four (a figure of three steps against one of four); the pad and the bells play long-short (two hits a bar); a tune of dotted notes
//	Round 3  celesta bells, phasing glass and three against two (played on B, so that its minor third is the D of the chords); the pad and the bells play three hits a bar; a tune of running eighths; the church bell
//	         has the last word
//
// The figures stay on D (an octave and a pentatonic of it; the ones of round 3 and the mallets of round 2 on B, its fifth and its third being the F# and the D of D major), which all four chords hold, so one long note of each lasts through the chords.
//
//	go run ./cmd/examples/wavecross
//	go run ./cmd/examples/wavecross -render cross.wav
package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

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

// pad: three tables taking turns a beat or two at a time, so the chord opens and closes slowly; a slow LFO breathes through its filter
func pad(tables ...string) wavesequence.Config {
	var st []wavesequence.Step
	for i, pos := range []float64{0.30, 0.45, 0.35, 0.60, 0.30, 0.55} {
		st = append(st, S(i%len(tables), pos, 0, 8, 1))
	}
	cfg := base(tables, wavesequence.Loop, st...)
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

// the tunes: [midi note, sixteenths]; four bars of 16 each, one bar for each chord of the round (D, Bm, G, A)
var tunes = [3][][2]float64{
	{{69, 8}, {66, 4}, {69, 4}, {71, 8}, {69, 4}, {66, 4}, {71, 6}, {69, 2}, {67, 8}, {73, 8}, {76, 4}, {73, 4}},                                                                         // long notes
	{{74, 6}, {71, 2}, {69, 8}, {71, 6}, {74, 2}, {78, 8}, {74, 6}, {71, 2}, {67, 4}, {71, 4}, {73, 6}, {69, 2}, {76, 8}},                                                                // dotted
	{{66, 2}, {69, 2}, {74, 4}, {78, 4}, {74, 4}, {71, 2}, {74, 2}, {78, 4}, {74, 4}, {71, 4}, {67, 2}, {71, 2}, {74, 4}, {79, 4}, {74, 4}, {69, 2}, {73, 2}, {76, 4}, {81, 4}, {76, 4}}, // running
}

// chordAt is the chord of a bar of a section: the progression, or the way home in the last
func chordAt(s arrange.Section, b int) int {
	if kind(s) == "Rest" {
		return home[b%4]
	}
	return b % 4
}

// kind is the name of a section without the round ("2 Sparkle" is Sparkle), and round the number of the round (from 0)
func kind(s arrange.Section) string { return s.Name[strings.IndexByte(s.Name, ' ')+1:] }
func round(s arrange.Section) int   { return s.Index / 7 }

// hits are the notes of a bar of four beats from the lengths of its hits (the last of a hit is a rest of a tenth of a beat, so that it ends before the next)
func hits(lens []float64, pitches ...float64) []score.Note {
	var out []score.Note
	for _, l := range lens {
		if len(pitches) == 1 {
			out = append(out, score.Notes(l-0.1, pitches[0])[0])
		} else {
			out = append(out, score.Chord(pitches, l-0.1))
		}
		out = append(out, score.Rest(0.1))
	}
	return out
}

func long(s arrange.Section, bars int, pitch float64) []score.Note { // one note for some bars
	return []score.Note{score.Notes(float64(bars)*4-0.1, pitch)[0], score.Rest(0.1)}
}

// panOf is where a part sits (-1 left to 1 right, as the balance of its stereo): the pad in the middle, the bell and the figures on either side, and the
// sides swap with each round, so that each round has its own picture; the tune a little off the middle, the church bell of the end in it
func panOf(name string) float64 {
	r := int(name[len(name)-1] - '1')
	part := name[:len(name)-1]
	side := [3]float64{1, -1, 1}[r]
	switch part {
	case "bell":
		return -0.3 * side
	case "mallets":
		return -0.45 * side
	case "sparkle":
		return 0.45 * side
	case "tune":
		return 0.15 * side
	}
	return 0 // the pad, the closing bell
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

	var secs []arrange.Section
	for r := range 3 {
		for _, k := range []struct {
			name string
			bars int
		}{{"Toll", 2}, {"Dawn", 2}, {"Mallets", 4}, {"Sparkle", 2}, {"Sung", 4}, {"Together", 4}, {"Rest", 2}} {
			secs = append(secs, arrange.Section{Name: fmt.Sprintf("%d %s", r+1, k.name), Bars: k.bars})
		}
	}
	form := arrange.NewForm(secs...)
	mix := mixer.New(p)
	hall := fdnreverb.DefaultConfig()
	hall.Decay, hall.Mix = 3.2, 1
	mix.Bus("hall", mixer.StripConfig{}, fdnreverb.New(hall).AddTo(p))

	// what is other in each round: the presets, the pad, the pitches of the figures, the rhythm of the pad and the bells (the lengths of their hits in a bar,
	// in beats), the speed of the mallets, and the volume (dB) of each part
	type variant struct {
		bell, mallets, sparkle    wavesequence.Config
		padTables                 []string
		malletPitch, sparklePitch float64
		padHits, bellHits         []float64
		vols                      map[string]float64
		closing                   bool // the church bell strikes the last of it
	}
	pr := func(name string) wavesequence.Config { return wavesequence.Presets[name]() }
	bright := func(c wavesequence.Config, cutoff float64) wavesequence.Config { c.Cutoff = cutoff; return c }
	// rings: the notes sound longer (sustain, decay in ms): a plucked figure that dies at once leaves little between its hits, and its peak is all of it
	rings := func(c wavesequence.Config, sustain, decay float64) wavesequence.Config {
		curve := c.AmpEnv.Curve
		c.AmpEnv = *adsr.NewSetting(1.0, 2.0, sustain, decay, 1.0, 900.0)
		c.AmpEnv.Curve = curve
		return c
	}
	faster := func(c wavesequence.Config, rate float64) wavesequence.Config { c.Rate = rate; return c }
	rounds := [3]variant{
		{pr("churchBell"), pr("phasingMallet"), pr("sparkleFigure"), []string{"pipe", "harmonium", "chorusSaw"}, 62, 50, []float64{4}, []float64{4},
			map[string]float64{"pad": -16, "bell": -5, "mallets": -8, "sparkle": -8, "tune": -5}, false},
		{pr("tubularBells"), pr("fiveSevenBells"), bright(pr("threeAgainstFour"), 9000), []string{"bowPoint", "chorusSaw", "pipe"}, 47, 74, []float64{1.5, 2.5}, []float64{2, 2},
			map[string]float64{"pad": -17, "bell": -5, "mallets": -6.5, "sparkle": -6.5, "tune": -5}, false},
		{pr("celestaBells"), rings(bright(faster(pr("phasingGlass"), 0.75), 9000), 0.6, 2200), bright(pr("threeAgainstTwoPulse"), 12000), []string{"harmonium", "pipe", "bowPoint"}, 62, 71, []float64{1, 1.5, 1.5}, []float64{1.5, 1.5, 1},
			map[string]float64{"pad": -14.5, "bell": -4.5, "mallets": -7.5, "sparkle": -6.5, "tune": -5}, true},
	}

	type part struct {
		name   string
		cfg    wavesequence.Config
		voices int
		sc     arrange.Score
		vol    float64
		send   float64
		vel    float64
	}
	// a part plays in the sections of its round; f gets the kind of section and the bar
	in := func(r int, f func(s arrange.Section, k string, b int) []score.Note) arrange.Score {
		return func(s arrange.Section) []score.Note {
			if round(s) != r {
				return nil
			}
			return arrange.PerBar(s, func(b int) []score.Note { return f(s, kind(s), b) })
		}
	}
	// one long note of a figure for the bars of a section
	longIn := func(r int, pitch float64, kinds ...string) arrange.Score {
		return func(s arrange.Section) []score.Note {
			if round(s) != r || !arrange.In(arrange.Section{Name: kind(s)}, kinds...) {
				return nil
			}
			return long(s, s.Bars, pitch)
		}
	}
	var parts []part
	for r, rd := range rounds {
		rd := rd
		n := func(base string) string { return fmt.Sprintf("%s%d", base, r+1) }
		parts = append(parts,
			part{n("pad"), pad(rd.padTables...), 8, in(r, func(s arrange.Section, k string, b int) []score.Note {
				on := k == "Dawn" || k == "Sparkle" || k == "Sung" || k == "Together" || k == "Rest" || (k == "Mallets" && b >= 2) // under the mallets at their third bar
				if !on {
					return nil
				}
				oct := 12.0 // an octave above the chord: light; under the tune, where it would hide it, the chord as it is
				if k == "Sung" {
					oct = 0
				}
				up := make([]float64, 0, 4)
				for _, p := range chrd[chordAt(s, b)] {
					up = append(up, p+oct)
				}
				return hits(rd.padHits, up...)
			}), rd.vols["pad"], 0.4, 0.7},
			part{n("bell"), rd.bell, 3, in(r, func(s arrange.Section, k string, b int) []score.Note {
				if k == "Toll" || (k == "Mallets" && b == 0) || (k == "Rest" && b == 1 && !rd.closing) {
					pitch := chrd[chordAt(s, b)][0] + 12 // the root of the chord (the church bell sounds an octave below the note)
					if r > 0 {
						pitch -= 12 // the bells of the other rounds an octave lower
					}
					return hits(rd.bellHits, pitch)
				}
				return nil
			}), rd.vols["bell"], 0.45, 0.85},
			part{n("mallets"), rd.mallets, 1, longIn(r, rd.malletPitch, "Mallets", "Together"), rd.vols["mallets"], 0.4, 0.7},
			part{n("sparkle"), rd.sparkle, 1, longIn(r, rd.sparklePitch, "Sparkle", "Together"), rd.vols["sparkle"], 0.45, 0.7},
			part{n("tune"), tune(tunes[r]), 1, in(r, func(s arrange.Section, k string, b int) []score.Note {
				if k == "Sung" && b == 0 {
					return []score.Note{score.Notes(15.9, 62)[0], score.Rest(0.1)}
				}
				return nil
			}), rd.vols["tune"], 0.4, 0.9})
		if rd.closing { // the church bell has the last word
			parts = append(parts, part{n("closing"), pr("churchBell"), 2, in(r, func(s arrange.Section, k string, b int) []score.Note {
				if k == "Rest" && b == 1 {
					return []score.Note{score.Notes(3.5, chrd[0][0]+12)[0], score.Rest(0.5)}
				}
				return nil
			}), rd.vols["bell"], 0.45, 0.85})
		}
	}
	for _, pt := range parts {
		if *solo != "" && strings.TrimRight(pt.name, "123") != *solo && pt.name != *solo {
			continue
		}
		synth := wavesequence.NewPoly(pt.cfg, pt.voices).AddTo(p)
		form.Part(p, synth, pt.name, score.Config{Velocity: pt.vel}, pt.sc)
		mix.Channel(pt.name, synth, mixer.StripConfig{Volume: pt.vol - 4, Pan: panOf(pt.name), Sends: map[string]float64{"hall": pt.send}})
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
