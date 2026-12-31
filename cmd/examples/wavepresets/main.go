// Wavepresets: plays the presets of the wave sequence synth one after another, each two bars at 100 bpm: a D3 for a bar and an A2 for a bar, one key
// each, so what the sequence does with a note is what you hear. The kind of sound and the name print as each starts.
//
//	go run ./cmd/examples/wavepresets                       all of them (about 4 minutes)
//	go run ./cmd/examples/wavepresets -kind Figures         the presets of one kind of sound
//	go run ./cmd/examples/wavepresets -only glassFigure     one preset
//	go run ./cmd/examples/wavepresets -only glassFigure,vsMorphPad   some, in the order given
//	go run ./cmd/examples/wavepresets -list                 the names, by kind
//	go run ./cmd/examples/wavepresets -render presets.wav   render the chosen ones
package main

import (
	"flag"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/almerlucke/psalm"
	paengine "github.com/almerlucke/psalm/audio/portaudio"
	"github.com/almerlucke/psalm/modules/controls/arrange"
	"github.com/almerlucke/psalm/modules/controls/score"
	"github.com/almerlucke/psalm/modules/effects/fdnreverb"
	"github.com/almerlucke/psalm/modules/mixer"
	"github.com/almerlucke/psalm/synths/category"
	"github.com/almerlucke/psalm/synths/wavesequence"
	"github.com/almerlucke/psalm/tools/render"
)

func main() {
	only := flag.String("only", "", "play only these presets (names with commas between, played in that order)")
	kind := flag.String("kind", "", "play only the presets of this kind of sound (see -list)")
	list := flag.Bool("list", false, "list the presets by kind and stop")
	renderTo := flag.String("render", "", "render to this WAV file instead of playing")
	flag.Parse()

	var names []string
	for n := range wavesequence.Presets {
		names = append(names, n)
	}
	slices.SortFunc(names, func(a, b string) int {
		ka, kb := category.Of("wavesequence", a), category.Of("wavesequence", b)
		if ka != kb {
			return category.Rank(ka) - category.Rank(kb)
		}
		return strings.Compare(a, b)
	})
	if *list {
		last := category.Category("")
		for _, n := range names {
			if k := category.Of("wavesequence", n); k != last {
				fmt.Printf("\n%s:", k)
				last = k
			}
			fmt.Print(" ", n)
		}
		fmt.Println()
		return
	}
	var chosen []string
	if *only != "" {
		for _, n := range strings.Split(*only, ",") {
			n = strings.TrimSpace(n)
			if _, ok := wavesequence.Presets[n]; !ok {
				log.Fatalf("no such preset %q (-list shows them)", n)
			}
			if *kind != "" && !strings.EqualFold(*kind, string(category.Of("wavesequence", n))) {
				log.Fatalf("%s is not of the kind %s", n, *kind)
			}
			chosen = append(chosen, n)
		}
	} else {
		for _, n := range names {
			if *kind == "" || strings.EqualFold(*kind, string(category.Of("wavesequence", n))) {
				chosen = append(chosen, n)
			}
		}
	}
	if len(chosen) == 0 {
		log.Fatal("no such preset or kind (-list shows them)")
	}

	psalm.PushConfig(psalm.Config{BPM: 100, PPQ: 240, SampleRate: 44100, BufferSize: 512})
	var p *psalm.Psalm
	if *renderTo != "" {
		p = psalm.New(nil)
	} else {
		p = psalm.New(paengine.New(psalm.SampleRate(), psalm.BufferSize()))
	}
	defer p.Close()

	var sections []arrange.Section
	for _, n := range chosen {
		sections = append(sections, arrange.Section{Name: fmt.Sprintf("%s: %s", category.Of("wavesequence", n), n), Bars: 2})
	}
	form := arrange.NewForm(sections...)
	mix := mixer.New(p)
	hall := fdnreverb.DefaultConfig()
	hall.Decay, hall.Mix = 2.2, 1
	mix.Bus("hall", mixer.StripConfig{}, fdnreverb.New(hall).AddTo(p))
	line := score.MustParse(`D3:3.5 r:0.5 | A2:3.5 r:0.5`)
	for i, n := range chosen {
		synth := wavesequence.NewPoly(wavesequence.Presets[n](), 2).AddTo(p)
		name := sections[i].Name
		form.Part(p, synth, name, score.Config{Velocity: 0.8}, arrange.Only(name, func(arrange.Section) []score.Note { return line }))
		mix.Channel(name, synth, mixer.StripConfig{Volume: -8, Sends: map[string]float64{"hall": 0.2}})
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
