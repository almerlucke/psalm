// Jonah: music for a game about Jonah, five scenes, each a loop of a minute or less: Joppa (the harbour, a man who goes the other way), the storm and the
// boat, the inside of the fish, Nineveh (the city and its repentance) and the vine (Jonah 4: God makes a vine grow over him and he is glad; a worm
// kills it, a hot east wind comes, Jonah wants to die; the book ends on God's question and he does not answer it). One motif, a rising fourth and a fall
// by steps (1 4 3 2 1), runs through them all, in the mode and on the instruments of each: an oud, a growl of brass, a bowed ghost, a clarinet and a
// violin, and in the last scene a flute that asks it as a question and does not come down.
//
// A scene is data (scenes.go): the parts, each a synth and a line of notes in a short notation (scripts/player.js plays it). Any synthesis of the
// project can be a part: plucked strings and flutes and drums of waveguides, wavetable pads and brass, modal bells, grains (the drops of the belly).
//
//	go run ./cmd/songs/jonah -scene storm            play a scene round and round (the page on localhost:8087: double tap a script to change it)
//	go run ./cmd/songs/jonah -list                   the scenes
//	go run ./cmd/songs/jonah -scene vine -render vine.wav     render a loop to a WAV file that loops on its own (the second round of two, with the tails of the first in its beginning and the seam blended, and the loop points in the file)
//	go run ./cmd/songs/jonah -all music/             render all the loops to a folder, joppa.wav, storm.wav, belly.wav, nineveh.wav, vine.wav
package main

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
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
	name := flag.String("scene", "joppa", "the scene: joppa, storm, belly, nineveh, vine, cutscene")
	list := flag.Bool("list", false, "list the scenes")
	renderTo := flag.String("render", "", "render the loop of the scene to this WAV file instead of playing it")
	stems := flag.Bool("stems", false, "with -render, also write the parts to their own files (two rounds each: the folder next to the file, name-stems)")
	raw := flag.Bool("raw", false, "with -render, write the two rounds as they are (not the second one)")
	all := flag.String("all", "", "render every scene to this folder")
	gain := flag.Float64("gain", math.NaN(), "the loudness of the scene as a whole, in dB (the scene has its own)")
	seed := flag.Uint64("seed", 1, "seed the random choices (0: different every time)")
	flag.Parse()

	if *list {
		for _, sc := range scenes {
			fmt.Printf("%-8s %5.0f bpm  %2d bars  %5.1f s  %s\n", strings.ToLower(sc.Name), sc.BPM, sc.Bars, sc.loopSeconds(), sc.Title)
		}
		return
	}
	if *all != "" {
		if err := os.MkdirAll(*all, 0o755); err != nil {
			log.Fatal(err)
		}
		for _, sc := range scenes {
			out := filepath.Join(*all, strings.ToLower(sc.Name)+".wav")
			cmd := exec.Command(os.Args[0], "-scene", sc.Name, "-render", out, "-seed", fmt.Sprint(*seed))
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				log.Fatalf("%s: %v", sc.Name, err)
			}
		}
		return
	}
	sc, ok := sceneNamed(*name)
	if !ok {
		log.Fatalf("scene %q: one of the scenes of -list", *name)
	}

	psalm.PushConfig(psalm.Config{BPM: sc.BPM, PPQ: 240, SampleRate: 44100, BufferSize: 256})
	if *seed != 0 {
		psalm.Seed(*seed)
	}
	var p *psalm.Psalm
	if *renderTo != "" {
		p = psalm.New(nil)
	} else {
		p = psalm.New(paengine.New(psalm.SampleRate(), psalm.BufferSize()))
	}
	defer p.Close()

	t, ok := panel.Themes[*theme]
	if !ok {
		log.Fatalf("theme %q: one of %v", *theme, slices.Sorted(maps.Keys(panel.Themes)))
	}
	ctl := panel.New(p, "Jonah: "+sc.Title)
	ctl.SetTheme(t)
	ctl.Section("Patch")
	pt := patcher.New(p, ctl, "Patch", catalog.Kinds(catalog.Config{Input: midi.NewQueue()}), patcher.Theme(t))
	ids, err := buildPatch(pt, sc)
	if err != nil {
		log.Fatal(err)
	}
	g := sc.Gain
	if !math.IsNaN(*gain) {
		g = *gain
	}
	master := mixer.New(p)
	master.Channel("patch", pt.Out(), mixer.StripConfig{Volume: g})
	p.Out(master.Master())

	if *renderTo != "" {
		// two rounds: the second has the tails of the first in its beginning, and is cut out as the loop
		sr := psalm.SampleRate()
		n := int(math.Round(sc.loopSeconds() * sr))
		tmp := *renderTo
		if !*raw {
			tmp = *renderTo + ".tmp.wav"
		}
		var sources map[string]psalm.Modular
		if *stems {
			sources = map[string]psalm.Modular{}
			for part, id := range ids.synths {
				sources[part] = pt.Module(id)
			}
		}
		const over = 0.05 // seconds of the continuation, for the seam
		stats, err := render.Stems(p, tmp, render.Options{Seconds: 2*sc.loopSeconds() + over}, sources)
		if err != nil {
			log.Fatal(err)
		}
		for _, s := range ids.scripts {
			if st := pt.Status(s); strings.HasPrefix(st, "error") {
				log.Fatalf("script %s: %s", s, st)
			}
		}
		if !*raw {
			if err := cutLoop(tmp, *renderTo, n, int(over*sr)); err != nil {
				log.Fatal(err)
			}
			os.Remove(tmp)
		}
		fmt.Printf("%-8s %5.1f s to %s: peak %.1f dB, rms %.1f dB\n", sc.Name, sc.loopSeconds(), *renderTo, stats.Peak, stats.RMS)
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
	log.Printf("%s: open http://%s", sc.Title, *addr)
	if err := p.Listen(); err != nil {
		log.Fatal(err)
	}
}
