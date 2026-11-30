// Cantus: chants as slow clouds, after examples/granular/loopup. Five granular synths, one cloud for each voice: grains of a chant that are
// short (20 to 700 ms) and thick (about a hundred at once), played at the speed they were sung (a few hundredths of a semitone off, half
// of them backwards), while the place in the recording where they begin glides through the file in a straight line, so slowly that a pass
// takes minutes. The words are not heard, only what the singers do with their breath and their vowels, a colour that changes as the voice
// moves through its chant. There are four chants (the Crux fidelis, the Procedamus in pace, the Hymnus of St John and the Factus est repente)
// and the Crux again an octave lower; each is moved by a few cents to the note its singers rest on (C, D, A, and the F below the Crux),
// the open chord of F major and D minor. One after the other they come in, the speeds of the grains spread a little as they thicken, and
// in the last minutes they go away again in the opposite order until only the first is left. Five sections of 60 bpm, eight minutes.
//
// One script plays all the voices (scripts/voice.js, with the voice written in front of it); in the page double tap it to read it and change it while
// it plays (Ctrl+Enter takes it), the song's tiles play a section next.
//
//	go run ./cmd/songs/cantus
//	go run ./cmd/songs/cantus -render cantus.wav -seed 7      render it to a file (-stems: the parts too)
//	go run ./cmd/songs/cantus -render x.wav -stems -only crux -until 120   only some parts, only up to a section (or seconds)
//	go run ./cmd/songs/cantus -profile                          the time every module takes
//	go run ./cmd/songs/cantus -theme midnight -addr localhost:8088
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
	ctl := panel.New(p, "Cantus")
	ctl.SetTheme(t)
	ctl.Section("Patch")
	pt := patcher.New(p, ctl, "Patch", catalog.Kinds(catalog.Config{Input: midi.NewQueue()}), patcher.Theme(t))
	ids, err := buildPatch(pt, *renderTo != "" || *profile)
	if err != nil {
		log.Fatal(err)
	}
	master := mixer.New(p)
	master.Channel("patch", pt.Out(), mixer.StripConfig{Volume: 0.6})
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
