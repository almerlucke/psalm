package kinds_test

import (
	"math"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/patchbay"
	"github.com/almerlucke/psalm/modules/patchbay/kinds"
)

func note(pitch float64) psalm.Message {
	return psalm.Message{"command": "trigger", "duration": 1.0, "amplitude": 0.8, "tick": psalm.CtrlTick{},
		"message": psalm.Message{"pitch": pitch, "velocity": 0.8}}
}

func peak(p *psalm.Psalm, out psalm.Modular, buffers int) float64 {
	m := 0.0
	for range buffers {
		p.ResetRun()
		p.Run()
		for _, ch := range out.Output(0).Channels {
			for _, x := range ch {
				m = max(m, math.Abs(float64(x)))
			}
		}
	}
	return m
}

// the kinds of a patch without a page: the sources and effects, the synths with their presets, and none of what takes a page
func TestKindNames(t *testing.T) {
	var names []string
	for _, k := range kinds.Kinds(kinds.Config{}) {
		names = append(names, k.Name)
	}
	for _, want := range []string{"keyboard", "input", "recorder", "audiolooper", "subtractive", "dx", "wavetable", "supersaw", "shaper", "sampler", "piano", "waveguide",
		"drumsynth", "chorus", "tape", "reverb", "eq", "compressor", "vocoder"} {
		if !slices.Contains(names, want) {
			t.Errorf("no kind %q in %v", want, names)
		}
	}
	for _, not := range []string{"midiplayer", "drummachine", "script", "song"} {
		if slices.Contains(names, not) {
			t.Errorf("kind %q needs a page or the song: it is not here", not)
		}
	}
	if hall := slices.IndexFunc(kinds.Kinds(kinds.Config{IR: [][]float64{{1}}}), func(k patchbay.Kind) bool { return k.Name == "hall" }); hall < 0 {
		t.Errorf("no hall with an impulse response")
	}
}

// a synth of each kind (at its first preset) through an effect into the output, played by a note sent to it, rendered offline: it sounds
func TestKindsSound(t *testing.T) {
	for _, name := range []string{"subtractive", "supersaw", "wavetable", "piano", "waveguide", "modal", "drumsynth", "dx"} {
		t.Run(name, func(t *testing.T) {
			p := psalm.New(nil)
			bay := patchbay.New(p, kinds.Kinds(kinds.Config{Voices: 4}))
			p.Out(bay.Out())
			synth, err := bay.Add(name, "", 0, 0)
			if err != nil {
				t.Fatal(err)
			}
			fx, err := bay.Add("tape", "", 0, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range []patchbay.Cable{{From: synth, To: fx}, {From: fx, To: "out"}} {
				if _, err := bay.Connect(c); err != nil {
					t.Fatal(err)
				}
			}
			if got := peak(p, bay.Out(), 10); got != 0 {
				t.Fatalf("sound before a note: %g", got)
			}
			if err := bay.Send(synth, note(48)); err != nil {
				t.Fatal(err)
			}
			if got := peak(p, bay.Out(), 60); got < 0.001 {
				t.Errorf("%s makes no sound: peak %g", name, got)
			}
			if bay.SettingsOf(synth) == nil {
				t.Errorf("%s has no settings", name)
			}
		})
	}
}

// the kinds know of no page: nothing of the panel, an editor, a page or an http server
func TestKindsHaveNoPage(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for _, dep := range strings.Fields(string(out)) {
		for _, bad := range []string{"controls/panel", "net/http", "dxeditor", "shapeview"} {
			if strings.Contains(dep, bad) {
				t.Errorf("kinds depends on %s", dep)
			}
		}
	}
}

// the modulation sources and the mixer need no page: an LFO moves a setting of a synth through a mod cable, and the mixer mixes what is cabled to it
func TestSourcesInABay(t *testing.T) {
	p := psalm.New(nil)
	bay := patchbay.New(p, kinds.Kinds(kinds.Config{Voices: 4}))
	p.Out(bay.Out())
	lfo, err := bay.Add("lfo", "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	synth, err := bay.Add("subtractive", "lead", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	mix, err := bay.Add("mixer", "4 channels", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []patchbay.Cable{
		{From: lfo, Out: 0, To: synth, In: 1, Key: "cutoff", Lo: 0.2, Hi: 0.9}, // the mod input follows the ports of the kind,
		{From: synth, To: mix, In: 0},
		{From: mix, To: "out"},
	} {
		if _, err := bay.Connect(c); err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
	}
	if err := bay.Send(synth, note(48)); err != nil {
		t.Fatal(err)
	}
	if got := peak(p, bay.Out(), 60); got < 0.001 {
		t.Errorf("no sound through the mixer: %g", got)
	}
	n, _ := bay.Node(mix)
	if len(n.Ins) != 4+4+1 || len(n.Outs) != 1+4 { // channels and returns (and the mod input), main and sends
		t.Errorf("mixer ports: %d in, %d out", len(n.Ins), len(n.Outs))
	}
}

// the presets of the synths are sorted into kinds of sound: one kind for each preset
func TestSynthsHaveCategories(t *testing.T) {
	sorted := 0
	for _, k := range kinds.Kinds(kinds.Config{}) {
		if len(k.Categories) == 0 {
			continue
		}
		sorted++
		if len(k.Categories) != len(k.Presets) {
			t.Errorf("%s: %d kinds of sound for %d presets", k.Name, len(k.Categories), len(k.Presets))
		}
		for i, c := range k.Categories {
			if c == "" {
				t.Errorf("%s: no kind for %s", k.Name, k.Presets[i])
			}
		}
	}
	if sorted < 10 {
		t.Errorf("only %d synths have their presets sorted", sorted)
	}
}
