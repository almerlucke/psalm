// Spiritus: a piece for the Holy Spirit, light on its feet and playful, who hovered over the waters, came as a rushing wind and as tongues of fire, and
// makes us dance. Everything that sounds is granular (the piano is the only instrument that is not, and its notes are followed by grains of it),
// and the grains are driven by the models of the granular synth (a ball that bounces, an attractor, a process of bursts, oscillators that fall into
// step, a cellular automaton): the **waters** (rain: a simulation of drops, after examples/granular/drops, sine blips that rise as they sound), the **gusts** (a cymbal in bursts that
// make bursts: the wind), two **choirs** and the **crux** (the chants, clouds of short grains at the speed they were sung, that sing the chords), a
// **dove** (a Lorenz attractor flying through the scale on a wave that morphs), **feet** (balls that are thrown and bounce on wooden tubes, conga
// drums, a tabla and sleigh bells: a skipping roll that climbs the scale), **sparks** (the tongues of fire: bursts of plucks that flare at every
// change of chord), **fireflies** (oscillators that fall into step), **play** (a groove that a cellular automaton makes), **heaven** (a rain of
// plucks on the notes of the chords, after examples/granular/heavenly), **chimes**, a **piano** that has the tune (loose, not on the beat, with rolled chords that ring), a **flute** (a modelled one) that accompanies it, and the **keys** (grains of the piano that follow
// its notes). D major at 96 bpm, six sections, about three and a half minutes: Hovering (the Spirit over the waters), Wind (a sound from heaven),
// Fire (a tongue of fire on each of them), Tongues (every one in his own language: the chants of many places), Dance (the lift, a whole step to E major: from
// glory to glory) and Amen.
//
// The scripts are in scripts/ (embedded); in the page double tap a script to read it and change it while
// it plays (Ctrl+Enter takes it), the song's tiles play a section next.
//
//	go run ./cmd/songs/spiritus
//	go run ./cmd/songs/spiritus -render spiritus.wav -seed 7      render it to a file (-stems: the parts too)
//	go run ./cmd/songs/spiritus -render x.wav -stems -only dove,feet -until Fire   only some parts, only up to a section (or seconds)
//	go run ./cmd/songs/spiritus -profile                          the time every module takes
//	go run ./cmd/songs/spiritus -theme midnight -addr localhost:8088
package main

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"

	"github.com/almerlucke/psalm"
	paengine "github.com/almerlucke/psalm/audio/portaudio"
	"github.com/almerlucke/psalm/midi"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher/catalog"
	"github.com/almerlucke/psalm/modules/controls/panel/widgets"
	"github.com/almerlucke/psalm/modules/mixer"
	"github.com/almerlucke/psalm/tools/render"
)

func main() {
	addr := flag.String("addr", "localhost:8087", "the address of the page")
	theme := flag.String("theme", "default", "the theme of the page")
	renderTo := flag.String("render", "", "render the tour once to this WAV file instead of playing it")
	profile := flag.Bool("profile", false, "play the piece offline and report the time every module takes")
	stems := flag.Bool("stems", false, "with -render, also write the parts to their own files")
	until := flag.String("until", "", "with -render, stop after this section (Wind, Fire ...) or this many seconds, not the whole piece")
	only := flag.String("only", "", "with -stems, write only these parts (comma separated: sparkle,piano)")
	seed := flag.Uint64("seed", 0, "seed the random choices (0: different every time); with it a render is the same every time")
	flag.Parse()

	psalm.PushConfig(psalm.Config{BPM: tempo, PPQ: 240, SampleRate: 44100, BufferSize: 256})
	if *seed != 0 {
		psalm.Seed(*seed)
	}
	var p *psalm.Psalm
	if *renderTo != "" || *profile {
		p = psalm.New(nil)
	} else {
		p = psalm.New(paengine.New(psalm.SampleRate(), psalm.BufferSize()))
	}
	defer p.Close()

	t, ok := panel.Themes[*theme]
	if !ok {
		log.Fatalf("theme %q: one of %v", *theme, slices.Sorted(maps.Keys(panel.Themes)))
	}
	ctl := panel.New(p, "Spiritus")
	ctl.SetTheme(t)
	ctl.Section("Patch")
	pt := patcher.New(p, ctl, "Patch", catalog.Kinds(catalog.Config{Input: midi.NewQueue()}), patcher.Theme(t))
	ids, err := buildPatch(pt, *renderTo != "" || *profile)
	if err != nil {
		log.Fatal(err)
	}
	master := mixer.New(p)
	master.Channel("patch", pt.Out(), mixer.StripConfig{Volume: 2.8})
	p.Out(master.Master())

	if *profile {
		fmt.Print(render.RunProfiled(p, render.Options{Seconds: tourSeconds(), Tail: 2}))
		return
	}
	if *renderTo != "" {
		var sources map[string]psalm.Modular
		if *stems {
			sources = map[string]psalm.Modular{}
			for part, id := range ids.synths {
				if *only == "" || slices.Contains(strings.Split(*only, ","), part) {
					sources[part] = pt.Module(id)
				}
			}
		}
		stats, err := render.Stems(p, *renderTo, render.Options{Seconds: untilSeconds(*until), Tail: 12}, sources)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("rendered %.0f s to %s\n", stats.Seconds, *renderTo)
		for _, s := range ids.scripts {
			if st := pt.Status(s); strings.HasPrefix(st, "error") {
				log.Fatalf("script %s: %s", s, st)
			}
		}
		return
	}

	ctl.Fader("Volume", -40, 6, panel.Linear, panel.Message(master.Master(), "volume"), panel.Unit("dB"), panel.Default(0), panel.Smooth(0.03)).Top()
	widgets.Readout(ctl, "Time", pt.SongClock).Top()
	ctl.Meter("Out", master.Master()).Top()
	widgets.Scope(ctl, "Scope", master.Master()).Top()
	go func() {
		if err := ctl.Serve(*addr); err != nil {
			log.Fatal(err)
		}
	}()
	defer ctl.Close()
	log.Printf("open http://%s", *addr)
	if err := p.Listen(); err != nil {
		log.Fatal(err)
	}
}
