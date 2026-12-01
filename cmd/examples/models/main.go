package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/almerlucke/genny/sequence"
	"github.com/almerlucke/genny/template"
	"github.com/almerlucke/psalm"
	paengine "github.com/almerlucke/psalm/audio/portaudio"
	"github.com/almerlucke/psalm/modules/controls/templ"
	"github.com/almerlucke/psalm/modules/controls/timer"
	"github.com/almerlucke/psalm/modules/controls/timer/steps"
	"github.com/almerlucke/psalm/modules/effects/fdnreverb"
	"github.com/almerlucke/psalm/modules/effects/gain"
	"github.com/almerlucke/psalm/synths/grains"
	"github.com/almerlucke/psalm/tools/render"
	"github.com/almerlucke/sndfile"
)

// The models of the granular sampler, a tour: a ball that is thrown and bounces. Every grain is an impact of the ball, so the
// grains come closer and closer (a ratchet that speeds up to a buzz) until it rests, and the next note throws it again. The outputs of the ball go
// to the modulation matrix: where it is (model x) to the pan, how hard it hits (model y) to the level, how far the throw is (model z) to the pitch.
// Four sections of the ball on four sounds, then two of attractors (a note starts a path of its own), then two on oscillators, with no recording at all (a sine, a wave that morphs), 16 s each (60 bpm): two throws of eight seconds in every one, and at the end all four balls and the Lorenz attractor together. The tour loops, the schedule is printed at start.
//
//	go run ./cmd/examples/models
//	go run ./cmd/examples/models -from 15                play the tour from section 15 onward, then round again from the first
//	go run ./cmd/examples/models -section 5              play only one section (the numbers are printed at the start), round and round
//	go run ./cmd/examples/models -render models.wav      render the tour once to a file
//
// While it plays, every section that begins is printed with its time in the tour.

const sectionBeats = 16.0 // 4 bars

// seq plays the values in order and loops
func seq[T any](values ...T) *sequence.Sequence[T] {
	return sequence.NewLoop(values...)
}

// note is one or more pitches (a chord when more than one) with a length in beats, no pitches is a rest
type note struct {
	pitches []float64
	beats   float64
}

func single(pitch float64, beats float64) note {
	if pitch == 0 {
		return note{nil, beats}
	}
	return note{[]float64{pitch}, beats}
}

// notes builds single notes of equal length
func notes(beats float64, pitches ...float64) []note {
	ns := make([]note, len(pitches))
	for i, p := range pitches {
		ns[i] = single(p, beats)
	}
	return ns
}

// chordNotes builds chords of equal length
func chordNotes(beats float64, chords ...[]float64) []note {
	ns := make([]note, len(chords))
	for i, c := range chords {
		ns[i] = note{c, beats}
	}
	return ns
}

type section struct {
	name   string
	cfg    grains.Config
	voices int
	amp    float64
	legato float64
	notes  []note
	params map[string][]float64
	patch  func(p *psalm.Psalm, synth psalm.Modular)
	// wrap puts the synth in something (a grain buffer that is listened to: it passes the sound on), and what comes out is what is heard
	wrap func(p *psalm.Psalm, synth psalm.Modular) psalm.Modular
}

// build plays the notes of the section in its slot of the looping tour
func (s *section) build(p *psalm.Psalm, index int, numSections int) psalm.Modular {
	var (
		stps    []any
		pitches [][]float64
		durs    []float64
		total   float64
		beatSec = 60.0 / psalm.BPM()
	)

	if index > 0 {
		stps = append(stps, -float64(index)*sectionBeats)
	}
	for _, n := range s.notes {
		total += n.beats
		if len(n.pitches) == 0 {
			stps = append(stps, -n.beats)
			continue
		}
		stps = append(stps, n.beats)
		pitches = append(pitches, n.pitches)
		durs = append(durs, n.beats*beatSec*s.legato)
	}
	if total != sectionBeats {
		panic(fmt.Sprintf("section %q lasts %v beats, expected %v", s.name, total, sectionBeats))
	}
	if after := numSections - 1 - index; after > 0 {
		stps = append(stps, -float64(after)*sectionBeats)
	}

	synth := grains.NewPoly(s.cfg, s.voices).AddTo(p)

	msg := template.Template{"pitch": seq(pitches...)}
	for key, values := range s.params {
		msg[key] = seq(values...)
	}
	synth.ValueIn(templ.NewDurationTrigger(seq(durs...), s.amp, msg).
		ValueIn(timer.WithSteps(steps.QuickSteps(stps...)).AddTo(p)))

	if s.patch != nil {
		s.patch(p, synth)
	}

	if s.wrap != nil {
		return s.wrap(p, synth)
	}
	return synth
}

func main() {
	renderTo := flag.String("render", "", "render the tour once to this WAV file instead of playing it")
	from := flag.Int("from", 0, "play the tour from this section onward (the numbers are in the list), to the last and then round again from the first")
	only := flag.Int("section", 0, "play only this section of the tour, round and round (the numbers are in the list; 0 is the whole tour)")
	flag.Parse()

	psalm.PushConfig(psalm.Config{BPM: 60, PPQ: 240, SampleRate: 44100, BufferSize: 1024})

	var p *psalm.Psalm
	if *renderTo != "" {
		p = psalm.New(nil)
	} else {
		p = psalm.New(paengine.New(psalm.SampleRate(), psalm.BufferSize()))
	}
	defer p.Close()

	load := func(path string) sndfile.SoundFiler[float32] {
		return sndfile.MustMipMapSoundFile[float32](path, 4)
	}
	tubes := load("assets/sounds/various/wooden-tubes-32138.wav")
	keys := load("assets/sounds/various/Cymatics - Orchid KEYS Swirl (C).wav")
	chant := load("assets/sounds/chants/Johannes.Hymnus.wav")
	sea := load("assets/sounds/various/mixkit-gentle-sea-wave-1204.wav")
	choir := load("assets/sounds/various/mixkit-angelical-choir-654.wav")
	conga := load("assets/sounds/various/conga-drums-100-bpm-99620.wav")
	tabla := load("assets/sounds/various/tabla_loop_4bars_90bpm-86005.wav")
	bells := load("assets/sounds/various/mixkit-sleigh-bells-584.wav")
	perc := load("assets/sounds/various/66-bpm-uniq-percussions-264333.wav")

	const (
		C4 = 60.0
		D4 = 62.0
		B3 = 59.0
		A3 = 57.0
		E4 = 64.0
		G4 = 67.0
		A4 = 69.0
		G3 = 55.0
	)

	// bounce sets the ball of a section: how long the first flight lasts (seconds), how much of its speed it keeps, how fast it goes sideways
	bounce := func(cfg grains.Config, time, keeps, sideways float64) grains.Config {
		cfg.Model, cfg.ModelTime, cfg.ModelA, cfg.ModelB, cfg.ModelRhythm = grains.ModelBounce, time, keeps, sideways, 1
		return cfg
	}
	// attractor sets the model of a section to an attractor (the kind of grains.ModelNames), a lap of so many seconds, from steady (0) to chaotic (1),
	// with so much of a lap between the grains
	attractor := func(cfg grains.Config, kind int, lap, chaos, between float64) grains.Config {
		cfg.Model, cfg.ModelTime, cfg.ModelA, cfg.ModelB, cfg.ModelRhythm = kind, lap, chaos, between, 1
		return cfg
	}
	// wave makes the settings of grains of an oscillator (no recording): a single cycle wave, 0 sine, 1 triangle, 2 saw, 3 square, 4 the one the
	// position says (a morph between them), held to the pentatonic scale so that a pitch that moves goes from note to note
	wave := func(kind int) grains.Config {
		cfg := grains.DefaultConfig()
		cfg.SourceKind, cfg.Wave, cfg.RootNote = grains.SourceWave, kind, 60
		cfg.Scale, cfg.ScaleRoot = grains.ScaleNamed("pentatonic"), 0
		cfg.StereoSpread, cfg.Spray, cfg.Scan, cfg.Normalize = 0, 0, 0, false
		return cfg
	}
	// model sets the model of a section (the kind of grains.ModelNames), a time scale in seconds, the setting 0 to 1, and the second setting 0 to 1
	model := func(cfg grains.Config, kind int, time, a, b float64) grains.Config {
		cfg.Model, cfg.ModelTime, cfg.ModelA, cfg.ModelB, cfg.ModelRhythm = kind, time, a, b, 1
		return cfg
	}
	// route sends an output of the ball (a source of the modulation matrix) to a destination
	route := func(cfg grains.Config, slot, source, dest int, amount float64) grains.Config {
		cfg.Mods[slot] = grains.Mod{Source: source, Dest: dest, Amount: amount, Rate: 1}
		return cfg
	}
	// rich sends the three outputs of a model to the sound the way the Lorenz attractor on the morphing wave does: x moves the pitch from note to note of
	// the pentatonic scale (and the pan), y the place in the recording (or the morph of a wave), z the cutoff of a lowpass
	rich := func(cfg grains.Config, pitch, position, cutoff float64) grains.Config {
		cfg.Scale, cfg.ScaleRoot = grains.ScaleNamed("pentatonic"), 0
		cfg.Filter, cfg.Cutoff, cfg.Resonance = grains.FilterLowpass, 3200, 0.25
		cfg = route(cfg, 0, grains.ModModelX, 1, pitch)
		cfg = route(cfg, 1, grains.ModModelY, 0, position)
		cfg = route(cfg, 2, grains.ModModelZ, 5, cutoff)
		return route(cfg, 3, grains.ModModelX, 3, 1)
	}
	// thrown sends the outputs of a ball to the sound the way the attractors do: z (how far the throw is) climbs the pitch up the pentatonic scale, y (how hard
	// it hits) opens a lowpass and sets the level, x (where it is) the pan
	thrown := func(cfg grains.Config, pitch, bright, level float64) grains.Config {
		cfg.Scale, cfg.ScaleRoot = grains.ScaleNamed("pentatonic"), 0
		cfg.Filter, cfg.Cutoff, cfg.Resonance = grains.FilterLowpass, 2500, 0.2
		cfg = route(cfg, 0, grains.ModModelZ, 1, pitch)
		cfg = route(cfg, 1, grains.ModModelY, 5, bright)
		cfg = route(cfg, 2, grains.ModModelY, 4, level)
		return route(cfg, 3, grains.ModModelX, 3, 0.9)
	}
	// knocks plays a percussion recording by its hits (cut at their onsets): every impact of a ball plays another hit, in this order (a hit that is not
	// there goes round to one that is)
	knocks := func(sample sndfile.SoundFiler[float32], size float64, order ...float64) grains.Config {
		cfg := grains.Stutter(sample, 60)
		cfg.Slices, cfg.Position, cfg.GrainSize, cfg.Spray, cfg.Scan, cfg.StereoSpread = 1, 0, size, 0, 0, 0
		cfg.Streams.Slice = func() grains.Stream { return grains.Seq(order...) }
		return cfg
	}
	// a quick amp envelope: an impact has no attack
	quick := func(cfg grains.Config) grains.Config {
		cfg.AmpEnv.AttackDuration = 5
		cfg.AmpEnv.ReleaseDuration = 600
		cfg.AmpEnv.DecayLevel = 1 // no pluck: the grains of the ball sound as long as it bounces
		return cfg
	}

	sectionSec := sectionBeats * 60.0 / psalm.BPM()

	sections := []*section{
		{
			name: "A ball on wooden tubes: thrown twice, the knocks speed up to a roll, and the ball goes from one side to the other (model x on the pan)",
			cfg: thrown(quick(bounce(func() grains.Config {
				cfg := grains.Stutter(tubes, 60)
				// every impact plays another knock of the recording (cut at its onsets), one after the other round and round
				cfg.Slices, cfg.Position, cfg.GrainSize, cfg.Spray, cfg.Scan, cfg.StereoSpread = 1, 0, 160, 0, 0, 0
				cfg.Streams.Slice = func() grains.Stream { return grains.Seq(1, 3, 2, 5, 4, 6, 3, 7) }
				return cfg
			}(), 2, 0.75, 0.45)), 0.5, 1, 0.5),
			voices: 4, amp: 0.6, legato: 1.0,
			notes:  notes(8, C4, C4),
			params: map[string][]float64{"velocity": {1, 0.6}},
		},
		{
			name:   "A ball on conga drums: every impact another drum, a little higher in the scale as the ball settles (model z), the hard hits bright and loud (model y)",
			cfg:    thrown(quick(bounce(knocks(conga, 260, 1, 4, 2, 7, 3, 9, 5, 12, 6, 10, 8, 14), 2, 0.78, 0.3)), 0.75, 1, 0.9),
			voices: 4, amp: 0.3, legato: 1.0,
			notes:  notes(8, A3, E4),
			params: map[string][]float64{"velocity": {1, 0.8}},
		},
		{
			name:   "A heavy ball on the tabla: a long slow bounce, each impact another stroke, the hard ones loud and bright (model y)",
			cfg:    thrown(quick(bounce(knocks(tabla, 320, 2, 5, 1, 8, 4, 11, 3, 14, 6, 9, 7, 13), 3, 0.85, 0.25)), 0.4, 1, 0.9),
			voices: 4, amp: 0.7, legato: 1.0,
			notes:  notes(8, G3, G3),
			params: map[string][]float64{"velocity": {1, 0.5}},
		},
		{
			name:   "A light ball on sleigh bells: a fast bounce that goes on and on, every impact another shake of the bells, rising towards the rest (model z on the pitch)",
			cfg:    thrown(quick(bounce(knocks(bells, 140, 1, 3, 2, 5, 4, 7, 6, 9, 8, 11, 10, 13), 1.2, 0.9, 0.7)), 0.5, 1, 0.3),
			voices: 4, amp: 0.3, legato: 1.0,
			notes:  notes(8, C4, C4),
			params: map[string][]float64{"velocity": {1, 0.7}},
		},
		{
			name: "The Lorenz attractor on the choir: the path of the butterfly, round and round and never the same: where it is moves the grains in the stereo field (model x), in the recording (model y) and in pitch (model z)",
			cfg: rich(quick(attractor(func() grains.Config {
				cfg := grains.ChoirPad(choir, 60)
				cfg.GrainSize, cfg.Spray, cfg.StereoSpread, cfg.Scan = 320, 0.02, 0, 0
				return cfg
			}(), grains.ModelLorenz, 1.2, 0.8, 0.3)), 0.7, 1, 0.6),
			voices: 4, amp: 0.7, legato: 1.0,
			notes:  notes(8, A3, E4),
			params: map[string][]float64{"velocity": {1, 0.6}},
		},
		{
			name: "Four other attractors on the glass keys, four seconds each: the Rossler (a spiral that spikes), the Aizawa (a sphere with a tube), the Thomas (a slow wander) and the Halvorsen (three arms)",
			cfg: rich(quick(attractor(func() grains.Config {
				cfg := grains.GlassKeys(keys, 60)
				cfg.Position, cfg.Scan, cfg.GrainSize, cfg.Spray, cfg.StereoSpread = 0.03, 0, 100, 0.02, 0
				return cfg
			}(), grains.ModelRossler, 1, 0.8, 0.25)), 0.8, 0.2, 0.6), // the swirl sounds in its first part: the position moves only a little
			voices: 4, amp: 0.6, legato: 1.0,
			notes: notes(4, A3, A3, A3, A3),
			// a new note starts a new path (every note a model of its own): rossler, aizawa, thomas, halvorsen
			params: map[string][]float64{"model": {grains.ModelRossler, grains.ModelAizawa, grains.ModelThomas, grains.ModelHalvorsen}, "modelTime": {1, 1.5, 3, 1.5}},
		},
		{
			name: "The ball on a sine: no recording, a wave: every impact a short bell, and as the ball settles the notes climb the pentatonic scale (model z on the pitch, quantized), the hard ones loud (model y), from side to side (model x)",
			cfg: route(route(route(quick(bounce(func() grains.Config {
				cfg := wave(0)
				cfg.GrainSize, cfg.Shape = 260, 0.9 // a pluck
				return cfg
			}(), 2.2, 0.8, 0.5)), 0, grains.ModModelZ, 1, 1), 1, grains.ModModelY, 4, 0.8), 2, grains.ModModelX, 3, 0.8),
			voices: 4, amp: 0.8, legato: 1.0,
			notes:  notes(8, C4, G3),
			params: map[string][]float64{"velocity": {1, 0.7}},
		},
		{
			name: "The ball on a wave that morphs: the hard hits are saw and square, the soft ones sine (model y on the position in the morph), and every impact is higher in the scale as it settles",
			cfg: route(route(route(route(quick(bounce(func() grains.Config {
				cfg := wave(4)
				cfg.GrainSize, cfg.Shape, cfg.Position = 260, 0.6, 0
				cfg.Filter, cfg.Cutoff, cfg.Resonance = grains.FilterLowpass, 3500, 0.25
				return cfg
			}(), 2.4, 0.8, 0.5)), 0, grains.ModModelZ, 1, 1), 1, grains.ModModelY, 0, 1), 2, grains.ModModelY, 4, 0.7), 3, grains.ModModelX, 3, 0.9),
			voices: 4, amp: 0.7, legato: 1.0,
			notes:  notes(8, C4, G3),
			params: map[string][]float64{"velocity": {1, 0.7}},
		},
		{
			name: "A flock of balls on sines: six notes at once, each ball its own (modelSpread), bells that climb the scale at their own times",
			cfg: thrown(quick(bounce(func() grains.Config {
				cfg := wave(0)
				cfg.GrainSize, cfg.Shape = 300, 0.9
				cfg.ModelSpread = 0.8
				return cfg
			}(), 2.2, 0.8, 0.45)), 0.5, 1, 0.8),
			voices: 8, amp: 0.24, legato: 1.0,
			notes: chordNotes(8,
				[]float64{A3, C4, D4, E4, G4, A4}, []float64{G3, A3, C4, D4, E4, G4},
			),
			params: map[string][]float64{"velocity": {1, 0.8}},
		},
		{
			name: "The four waves, a throw for each, four seconds: sine, triangle, saw and square, the ball speeding up to a buzz on each",
			cfg: thrown(quick(bounce(func() grains.Config {
				cfg := wave(0)
				cfg.GrainSize, cfg.Shape = 220, 0.7
				return cfg
			}(), 1.1, 0.7, 0.5)), 0.7, 1, 0.6),
			voices: 4, amp: 0.5, legato: 1.0,
			notes:  notes(4, A3, E4, A3, E4),
			params: map[string][]float64{"wave": {0, 1, 2, 3}},
		},
		{
			name: "The Lorenz attractor on a wave that morphs: the pitch wanders from note to note of the scale (model x), the wave goes from a sine to a saw and a square and back (model y: the position in the morph), the filter opens as the path rises (model z)",
			cfg: route(route(route(quick(attractor(func() grains.Config {
				cfg := wave(4)
				cfg.GrainSize, cfg.Shape, cfg.Position = 380, 0.2, 0.5
				cfg.Filter, cfg.Cutoff, cfg.Resonance = grains.FilterLowpass, 2500, 0.3
				return cfg
			}(), grains.ModelLorenz, 1.5, 0.8, 0.22)), 0, grains.ModModelX, 1, 0.6), 1, grains.ModModelY, 0, 1), 2, grains.ModModelZ, 5, 0.5),
			voices: 4, amp: 1.0, legato: 1.0,
			notes:  notes(8, A3, E4),
			params: map[string][]float64{"velocity": {1, 0.6}},
		},
		{
			name: "Four other attractors on the morphing wave, four seconds each: the Rossler, the Aizawa, the Thomas and the Halvorsen, each a melody of its own in the scale and a colour of its own",
			cfg: rich(quick(attractor(func() grains.Config {
				cfg := wave(4)
				cfg.GrainSize, cfg.Shape, cfg.Position = 380, 0.2, 0.5
				return cfg
			}(), grains.ModelRossler, 1, 0.8, 0.22)), 0.6, 1, 0.5),
			voices: 4, amp: 0.5, legato: 1.0,
			notes:  notes(4, A3, A3, E4, E4),
			params: map[string][]float64{"model": {grains.ModelRossler, grains.ModelAizawa, grains.ModelThomas, grains.ModelHalvorsen}, "modelTime": {1, 1.5, 3, 1.5}},
		},
		{
			name: "A flock of balls on percussion: six notes at once, every one a ball of its own (modelSpread: a little different in time, bounce and start) and each playing the hits in another order",
			cfg: thrown(quick(bounce(func() grains.Config {
				cfg := knocks(perc, 180, 1)
				cfg.ModelSpread = 0.8
				start := 0 // every voice begins at another hit
				cfg.Streams.Slice = func() grains.Stream {
					start += 7
					var order []float64
					for i := range 16 {
						order = append(order, float64(1+(start+i*3)%40))
					}
					return grains.Seq(order...)
				}
				return cfg
			}(), 2, 0.8, 0.45)), 0.4, 1, 0.8),
			voices: 8, amp: 0.25, legato: 1.0,
			notes: chordNotes(8,
				[]float64{A3, C4, D4, E4, G4, A4}, []float64{G3, A3, C4, D4, E4, G4},
			),
			params: map[string][]float64{"velocity": {1, 0.8}},
		},
		{
			name: "A swarm of Lorenz attractors on the choir: four notes at once, each its own path (modelSpread), the position in the recording, the pan and the level of every one from where it is",
			cfg: rich(quick(attractor(func() grains.Config {
				cfg := grains.ChoirPad(choir, 60)
				cfg.GrainSize, cfg.Spray, cfg.StereoSpread, cfg.Scan = 320, 0.02, 0, 0
				cfg.ModelSpread = 0.9
				return cfg
			}(), grains.ModelLorenz, 1.4, 0.8, 0.25)), 0.6, 1, 0.5),
			voices: 8, amp: 0.45, legato: 1.0,
			notes: chordNotes(8,
				[]float64{A3, C4, E4, G4}, []float64{G3, B3, D4, A3},
			),
			params: map[string][]float64{"velocity": {1, 0.7}},
		},
		{
			name:   "Billiards on percussion: five balls in a box, every hit of a wall or of each other plays another hit of the recording; where the hit is moves the pan (model x) and the pitch up the scale (model y), how hard it is opens the filter (model z)",
			cfg:    route(route(route(route(quick(model(knocks(perc, 170, 1, 5, 2, 8, 3, 13, 4, 21, 6, 9, 7, 11), grains.ModelBilliards, 1.6, 0.5, 0.35)), 0, grains.ModModelX, 3, 1), 1, grains.ModModelY, 1, 0.5), 2, grains.ModModelZ, 5, 0.8), 3, grains.ModModelZ, 4, 0.6),
			voices: 4, amp: 0.27, legato: 1.0,
			notes:  notes(8, C4, C4),
			params: map[string][]float64{"velocity": {1, 0.7}},
		},
		{
			name: "A double pendulum on the morphing wave: the swings of the first rod move the pitch from note to note of the scale, the second the morph of the wave, the speed the filter; it flips over and is not the same twice",
			cfg: rich(quick(model(func() grains.Config {
				cfg := wave(4)
				cfg.GrainSize, cfg.Shape, cfg.Position = 380, 0.2, 0.5
				return cfg
			}(), grains.ModelPendulum, 1, 0.9, 0.25)), 0.7, 1, 0.5),
			voices: 4, amp: 0.5, legato: 1.0,
			notes:  notes(8, A3, E4),
			params: map[string][]float64{"velocity": {1, 0.7}},
		},
		{
			name: "Oscillators that fall into step (Kuramoto) on sines: the pull rises from nothing to strong over four notes, and the grains, a scatter at first, come together into a pulse (the speed of the clusters is their order)",
			cfg: route(route(route(route(quick(model(func() grains.Config {
				cfg := wave(0)
				cfg.GrainSize, cfg.Shape = 140, 0.8
				cfg.Scale, cfg.ScaleRoot = grains.ScaleNamed("pentatonic"), 0
				cfg.Filter, cfg.Cutoff, cfg.Resonance = grains.FilterLowpass, 1200, 0.25
				return cfg
			}(), grains.ModelKuramoto, 0.9, 0.2, 0.25)), 0, grains.ModModelX, 1, 1), 1, grains.ModModelY, 5, 1), 2, grains.ModModelY, 4, 0.8), 3, grains.ModModelZ, 3, 1),
			voices: 4, amp: 0.25, legato: 1.0,
			notes:  notes(4, C4, C4, C4, C4),
			params: map[string][]float64{"modelA": {0, 0.3, 0.55, 1}},
		},
		{
			name: "A plucked chain of springs on sines: the masses move the pitch, the stiffer the springs the more the energy runs between the modes; four plucks, from soft to stiff",
			cfg: rich(quick(model(func() grains.Config {
				cfg := wave(0)
				cfg.GrainSize, cfg.Shape = 150, 0.85
				return cfg
			}(), grains.ModelString, 1.2, 0.4, 0.3)), 1, 0, 0.5),
			voices: 4, amp: 0.45, legato: 1.0,
			notes:  notes(4, G3, G3, G3, G3),
			params: map[string][]float64{"modelA": {0.05, 0.3, 0.6, 1}, "velocity": {0.3, 0.55, 0.8, 1}},
		},
		{
			name: "Three bodies on the choir: they pull each other in a bowl, and the three distances between them move the pitch, the place in the recording and the filter; the figure eight at first, a tangle after",
			cfg: rich(quick(model(func() grains.Config {
				cfg := grains.ChoirPad(choir, 60)
				cfg.GrainSize, cfg.Spray, cfg.StereoSpread, cfg.Scan = 320, 0.02, 0, 0
				return cfg
			}(), grains.ModelThreeBody, 1.5, 0.3, 0.25)), 0.6, 1, 0.5),
			voices: 4, amp: 0.7, legato: 1.0,
			notes:  notes(8, A3, E4),
			params: map[string][]float64{"modelA": {0, 0.9}},
		},
		{
			name: "Predators and prey on the chant: round and round in a loop, the one rising when the other falls, the logarithms of both move the pitch, the place in the chant and the filter",
			cfg: rich(quick(model(func() grains.Config {
				cfg := grains.FrozenDrone(chant, 60)
				cfg.GrainSize, cfg.Spray, cfg.Scan, cfg.StereoSpread = 420, 0.1, 0, 0
				return cfg
			}(), grains.ModelLotka, 1.2, 0.6, 0.3)), 0.6, 0.8, 0.5),
			voices: 4, amp: 0.7, legato: 1.0,
			notes:  notes(8, G3, D4),
			params: map[string][]float64{"velocity": {0.4, 1}},
		},
		{
			name:   "Events that make events (Hawkes) on sleigh bells: bursts that begin by themselves and die away, more and longer as the setting rises (0, 0.5, 0.8, 0.95 of the events an event makes); the place of each is the golden sequence",
			cfg:    route(route(route(quick(model(knocks(bells, 140, 1, 3, 2, 5, 4, 7, 6, 9, 8, 11, 10, 13), grains.ModelHawkes, 0.7, 0.5, 0.3)), 0, grains.ModModelX, 3, 1), 1, grains.ModModelY, 4, 0.8), 2, grains.ModModelZ, 1, 0.4),
			voices: 4, amp: 0.17, legato: 1.0,
			notes:  notes(4, C4, C4, C4, C4),
			params: map[string][]float64{"modelA": {0, 0.5, 0.8, 1}},
		},
		{
			name:   "A Levy flight on percussion: mostly small steps in the box and now and then a jump (the heavier the tail, the longer the jumps), the place moves the pan and the pitch, the length of the step the level; each jump is followed by a pause",
			cfg:    route(route(route(quick(model(knocks(perc, 150, 3, 7, 1, 11, 5, 17, 9, 13, 2, 19, 6, 15), grains.ModelLevy, 0.5, 0.9, 0.3)), 0, grains.ModModelX, 3, 1), 1, grains.ModModelY, 1, 0.5), 2, grains.ModModelZ, 4, 0.8),
			voices: 4, amp: 0.4, legato: 1.0,
			notes:  notes(8, C4, C4),
			params: map[string][]float64{"modelA": {0.2, 1}},
		},
		{
			name:   "A cellular automaton on conga drums: four rules in a row, 90 (a pattern of triangles), 110, 54 and 30 (chaos), the halves of the row choose the pitch and the pan, the cells that are on the level",
			cfg:    route(route(route(quick(model(knocks(conga, 220, 1, 4, 2, 7, 3, 9, 5, 12, 6, 10, 8, 14), grains.ModelAutomaton, 0.7, 0, 0.3)), 0, grains.ModModelX, 1, 0.7), 1, grains.ModModelY, 3, 1), 2, grains.ModModelZ, 4, 0.7),
			voices: 4, amp: 0.2, legato: 1.0,
			notes:  notes(4, C4, C4, C4, C4),
			params: map[string][]float64{"modelA": {0.05, 0.4, 0.8, 1}},
		},
		{
			name: "The game of life on a saw wave: the living cells of a torus of eight by eight, born and dying, move the pitch and the pan; when it dies or stands still it is sown again",
			cfg: rich(quick(model(func() grains.Config {
				cfg := wave(2)
				cfg.GrainSize, cfg.Shape = 300, 0.5
				return cfg
			}(), grains.ModelLife, 0.8, 0.6, 0.3)), 0.7, 0, 0.6),
			voices: 4, amp: 1.0, legato: 1.0,
			notes:  notes(8, A3, E4),
			params: map[string][]float64{"velocity": {1, 0.6}},
		},
		{
			name:   "The logistic map on conga drums: r rises through four notes, a steady beat, a limp (two values), a gallop (four) and chaos; the beat is the map",
			cfg:    route(route(quick(model(knocks(conga, 200, 2, 5, 1, 8, 4, 11, 3, 14, 6, 9, 7, 13), grains.ModelLogistic, 1.2, 0, 0.3)), 0, grains.ModModelX, 3, 1), 1, grains.ModModelY, 1, 0.4),
			voices: 4, amp: 0.4, legato: 1.0,
			notes:  notes(4, C4, C4, C4, C4),
			params: map[string][]float64{"modelA": {0, 0.27, 0.55, 0.95}},
		},
		{
			name:   "The circle map on the tabla: a beat that locks to another, the push rises (0, 0.3, 0.5, 0.9) and the steps fall into a rhythm that repeats",
			cfg:    route(route(quick(model(knocks(tabla, 260, 2, 5, 1, 8, 4, 11, 3, 14, 6, 9, 7, 13), grains.ModelCircle, 1.5, 0, 0.5)), 0, grains.ModModelX, 3, 1), 1, grains.ModModelY, 1, 0.4),
			voices: 4, amp: 0.45, legato: 1.0,
			notes:  notes(4, C4, C4, C4, C4),
			params: map[string][]float64{"modelA": {0, 0.3, 0.5, 0.9}},
		},
		{
			name: "No model, only the sources of the matrix: the golden ratio scatters the position and the pitch of a choir (evenly, never twice), smooth noise moves the pan and the filter",
			cfg: route(route(route(route(quick(func() grains.Config {
				cfg := grains.ChoirPad(choir, 60)
				cfg.GrainSize, cfg.Spray, cfg.StereoSpread, cfg.Scan, cfg.Density = 260, 0.02, 0, 0, 14
				cfg.Scale, cfg.ScaleRoot = grains.ScaleNamed("pentatonic"), 0
				cfg.Filter, cfg.Cutoff, cfg.Resonance = grains.FilterLowpass, 2500, 0.25
				return cfg
			}()), 0, grains.ModGolden, 0, 1), 1, grains.ModGolden, 1, 0.5), 2, grains.ModNoise, 3, 1), 3, grains.ModNoise, 5, 0.8),
			voices: 4, amp: 0.6, legato: 1.0,
			notes: notes(8, A3, E4),
		},
	}

	// the last section: all four balls together, each thrown at another moment (a rest first, then the two throws, the second one shorter)
	// and a little softer, so that they add up to about what one was
	stagger := func(s *section, lead float64) *section {
		c := *s
		c.name = ""
		c.amp *= 0.55
		c.notes = nil
		if lead > 0 {
			c.notes = append(c.notes, single(0, lead))
		}
		c.notes = append(c.notes, note{s.notes[0].pitches, 8}, note{s.notes[1].pitches, 8 - lead})
		return &c
	}
	together := []*section{stagger(sections[0], 0), stagger(sections[1], 2), stagger(sections[2], 4), stagger(sections[3], 1), stagger(sections[4], 3)}

	// the parts of the tour: a section each, and the last one is the four balls and the attractor together
	type part struct {
		num   int // the number in the list
		name  string
		items []*section
	}
	var parts []part
	for _, s := range sections {
		parts = append(parts, part{name: s.name, items: []*section{s}})
	}
	// the drum and the choir that follows it, together
	follower := []*section{
		{
			name:   "The follower: a ball bounces on the conga drums and the choir answers it, denser with every hit (follow level on the density), brighter when the hit is bright (follow bright on the filter)",
			cfg:    route(route(route(quick(bounce(knocks(conga, 240, 1, 4, 2, 7, 3, 9, 5, 12, 6, 10, 8, 14), 2, 0.8, 0.3)), 0, grains.ModModelX, 3, 1), 1, grains.ModModelZ, 1, 0.3), 2, grains.ModModelY, 5, 0.5),
			voices: 4, amp: 0.25, legato: 1.0,
			notes:  notes(8, C4, C4),
			params: map[string][]float64{"velocity": {1, 0.7}},
			wrap: func(p *psalm.Psalm, synth psalm.Modular) psalm.Modular {
				rec := grains.NewRecorder(2) // the drum is heard through a grain buffer called "drum", which passes the sound on
				rec.SetName("drum")
				rec.AddTo(p)
				rec.In(synth)
				return rec
			},
		},
		{
			name: "The follower: the choir that listens to the drum: its density follows how loud the drum is, its filter how bright",
			cfg: route(route(route(quick(func() grains.Config {
				cfg := grains.ChoirPad(choir, 60)
				cfg.GrainSize, cfg.Spray, cfg.StereoSpread, cfg.Scan, cfg.Density = 300, 0.02, 0.6, 0, 5
				cfg.Follow = "drum"
				cfg.Filter, cfg.Cutoff, cfg.Resonance = grains.FilterLowpass, 1500, 0.2
				return cfg
			}()), 0, grains.ModFollowLevel, 6, 1), 1, grains.ModFollowBright, 5, 0.8), 2, grains.ModFollowLevel, 4, 0.8),
			voices: 4, amp: 0.5, legato: 1.0,
			notes: notes(16, A3),
		},
	}
	// one of each attractor at the same time, every one on a sound of its own and a note of its own (the notes make an open chord)
	five := []*section{
		{name: "lorenz", cfg: rich(quick(attractor(grains.ChoirPad(choir, 60), grains.ModelLorenz, 0.9, 0.8, 0.25)), 0.6, 0.8, 0.5), voices: 2, amp: 0.4, legato: 1.0, notes: []note{single(A3, 12), single(0, 4)}, params: map[string][]float64{"velocity": {1}}},
		{name: "rossler", cfg: rich(quick(attractor(grains.GlassKeys(keys, 60), grains.ModelRossler, 0.7, 0.8, 0.25)), 0.6, 0.8, 0.5), voices: 2, amp: 0.4, legato: 1.0, notes: []note{single(0, 2), single(C4, 11), single(0, 3)}, params: map[string][]float64{"velocity": {1}}},
		{name: "aizawa", cfg: rich(quick(attractor(grains.FrozenDrone(chant, 60), grains.ModelAizawa, 1.1, 0.8, 0.25)), 0.6, 0.8, 0.5), voices: 2, amp: 0.4, legato: 1.0, notes: []note{single(0, 4), single(D4, 9), single(0, 3)}, params: map[string][]float64{"velocity": {1}}},
		{name: "thomas", cfg: rich(quick(attractor(grains.Texture(sea, 60), grains.ModelThomas, 1.8, 0.8, 0.3)), 0.6, 0.8, 0.5), voices: 2, amp: 0.4, legato: 1.0, notes: []note{single(0, 6), single(E4, 7), single(0, 3)}, params: map[string][]float64{"velocity": {1}}},
		{name: "halvorsen", cfg: rich(quick(attractor(wave(2), grains.ModelHalvorsen, 1.0, 0.8, 0.25)), 0.6, 0.8, 0.5), voices: 2, amp: 0.16, legato: 1.0, notes: []note{single(0, 8), single(G3, 8)}, params: map[string][]float64{"velocity": {1}}},
	}
	five[4].cfg.Filter, five[4].cfg.Cutoff, five[4].cfg.GrainSize = grains.FilterLowpass, 1800, 300
	parts = append(parts, part{name: "The follower: a ball bounces on the conga drums and the choir listens to the drum: its density follows how loud the drum is (follow level), its filter how bright (follow bright)", items: follower})
	parts = append(parts, part{name: "All five attractors, one after another every two beats: the Lorenz on the choir, then the Rossler on the glass keys, the Aizawa on the chant, the Thomas on the sea and the Halvorsen on a saw wave, a chord that builds up, each on a note of its own, and goes away in the same order", items: five})
	parts = append(parts, part{name: "All together: the four balls and the Lorenz attractor, each started at another moment", items: together})

	for i := range parts {
		parts[i].num = i + 1
	}
	fmt.Println("the sections (play one round and round with -section n, or from one onward with -from n):")
	for i, pt := range parts {
		fmt.Printf("%3d  %6.1fs  %s\n", pt.num, float64(i)*sectionSec, pt.name)
	}
	listed := len(parts)
	if *only != 0 && *from != 0 {
		log.Fatal("-section and -from: one of them")
	}
	if *only != 0 {
		if *only < 1 || *only > len(parts) {
			log.Fatalf("-section %d: a number from 1 to %d", *only, len(parts))
		}
		parts = parts[*only-1 : *only]
		fmt.Printf("playing only section %d, round and round\n", *only)
	}
	if *from != 0 {
		if *from < 1 || *from > len(parts) {
			log.Fatalf("-from %d: a number from 1 to %d", *from, len(parts))
		}
		// the tour begins at this section, goes to the last and comes round to the first again
		parts = append(append([]part{}, parts[*from-1:]...), parts[:*from-1]...)
		fmt.Printf("playing from section %d onward, then round again from the first\n", *from)
	}
	total := len(parts)

	var mix []any
	for i, pt := range parts {
		for _, s := range pt.items {
			mix = append(mix, s.build(p, i, total), 0, 0)
		}
	}

	rcfg := fdnreverb.DefaultConfig()
	rcfg.Decay = 3.0
	rcfg.Mix = 0.2

	p.Out(gain.New(-2).AddTo(p).In(fdnreverb.New(rcfg).AddTo(p).In(mix...)))

	if *renderTo != "" {
		stats, err := render.ToFile(p, *renderTo, render.Options{Seconds: float64(total) * sectionSec, Tail: 4})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("rendered %.0f s to %s: peak %.1f dB, rms %.1f dB\n", stats.Seconds, *renderTo, stats.Peak, stats.RMS)
		return
	}
	// where we are: the section that begins is printed (the tour is a loop of sections of the same length; the time is that of the clock of the
	// program, the sound is a little after it, by the buffer of the sound card)
	clock := func(sec float64) string { return fmt.Sprintf("%d:%02d", int(sec)/60, int(sec)%60) } // the time in the tour
	go func() {
		start := time.Now()
		last := -1
		for range time.Tick(50 * time.Millisecond) {
			el := time.Since(start).Seconds()
			n := int(el / sectionSec)
			if n == last {
				continue
			}
			last = n
			round := n / len(parts)
			i := n % len(parts)
			fmt.Printf("%s  >> section %d of %d, %s%s\n", clock(float64(i)*sectionSec), parts[i].num, listed, parts[i].name, map[bool]string{true: fmt.Sprintf("  (round %d)", round+1), false: ""}[round > 0])
		}
	}()
	_ = p.Listen()
}
