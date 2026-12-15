// Package sweep plays every preset of every synth in whole runs and in runs of all lengths: they must
// not panic and must sound the same
package sweep

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/synths/dx"
	"github.com/almerlucke/psalm/synths/modal"
	"github.com/almerlucke/psalm/synths/organ"
	"github.com/almerlucke/psalm/synths/piano"
	"github.com/almerlucke/psalm/synths/pulsar"
	"github.com/almerlucke/psalm/synths/shaper"
	"github.com/almerlucke/psalm/synths/subtractive"
	"github.com/almerlucke/psalm/synths/supersaw"
	"github.com/almerlucke/psalm/synths/vocal"
	"github.com/almerlucke/psalm/synths/waveguide"
	"github.com/almerlucke/psalm/synths/wavetable"
	"github.com/almerlucke/psalm/synths/wavetable/gen"
)

var cycle = []int{1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153, 256}

type synth struct {
	name  string
	build func() psalm.Modular
}

func names[V any](m map[string]V) []string {
	var out []string
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func synths() []synth {
	var all []synth
	for _, n := range names(subtractive.Presets) {
		f := subtractive.Presets[n]
		all = append(all, synth{"subtractive/" + n, func() psalm.Modular { return subtractive.NewPoly(f(), 4) }})
	}
	for _, n := range names(waveguide.Presets) {
		f := waveguide.Presets[n]
		all = append(all, synth{"waveguide/" + n, func() psalm.Modular { return waveguide.NewPoly(f(), 4) }})
	}
	for _, n := range names(shaper.Presets) {
		f := shaper.Presets[n]
		all = append(all, synth{"shaper/" + n, func() psalm.Modular { return shaper.NewPoly(f(), 4) }})
	}
	for _, n := range names(pulsar.Presets) {
		f := pulsar.Presets[n]
		all = append(all, synth{"pulsar/" + n, func() psalm.Modular { return pulsar.NewPoly(f(), 4) }})
	}
	for _, n := range names(dx.Presets) {
		f := dx.Presets[n]
		all = append(all, synth{"dx/" + n, func() psalm.Modular { return dx.NewPoly(f(), 4, 2) }})
	}
	table := gen.Brightness(32)
	for _, n := range names(wavetable.Presets) {
		f := wavetable.Presets[n]
		all = append(all, synth{"wavetable/" + n, func() psalm.Modular { return wavetable.NewPoly(f(table), 4) }})
	}
	for _, n := range names(modal.Presets) {
		f := modal.Presets[n]
		all = append(all, synth{"modal/" + n, func() psalm.Modular { return modal.NewPoly(f(), 4) }})
	}
	for _, n := range names(vocal.Presets) {
		f := vocal.Presets[n]
		all = append(all, synth{"vocal/" + n, func() psalm.Modular { return vocal.NewPoly(f(), 4) }})
	}
	for _, n := range names(supersaw.Presets) {
		f := supersaw.Presets[n]
		all = append(all, synth{"supersaw/" + n, func() psalm.Modular { return supersaw.NewPoly(f(), 4) }})
	}
	for _, n := range names(organ.Presets) {
		f := organ.Presets[n]
		all = append(all, synth{"organ/" + n, func() psalm.Modular { return organ.New(f()) }})
	}
	for _, n := range names(piano.Presets) {
		f := piano.Presets[n]
		all = append(all, synth{"piano/" + n, func() psalm.Modular { return piano.NewPoly(f(), 4) }})
	}
	return all
}

func render(s synth, lengths []int) (out []float32, panicked any) {
	defer func() { panicked = recover() }()
	psalm.Seed(11)
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	m := s.build()
	m.AddTo(p)
	p.Out(m)
	for i, pitch := range []float64{48, 55, 64} {
		m.ReceiveMessage(psalm.Message{"command": "trigger", "tick": psalm.CtrlTick{}, "noteOn": string(rune('a' + i)), "amplitude": 0.8,
			"message": psalm.Message{"pitch": pitch}})
	}
	moved := false
	for i := 0; len(out) < 5120; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		if !moved && len(out) >= 2560 {
			moved = true // a note let go and one more, where whole runs and the cycle meet
			m.ReceiveMessage(psalm.Message{"command": "trigger", "tick": psalm.CtrlTick{}, "noteOff": "a"})
			m.ReceiveMessage(psalm.Message{"command": "trigger", "tick": psalm.CtrlTick{}, "noteOn": "z", "amplitude": 0.8,
				"message": psalm.Message{"pitch": 60.0}})
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		out = append(out, m.Output(0).Channels[0]...)
	}
	return out, nil
}

// invalid is the start of what check says of a config that goes out of range (a choice past the last one) the same in every run: not a setting that works. A test bounds how many
const invalid = "invalid: "

// check plays a synth in whole runs and in the cycle of run lengths, and says what differs ("" when it sounds the same)
func check(s synth) string {
	whole, pw := render(s, nil)
	short, ps := render(s, cycle)
	if pw != nil && fmt.Sprint(pw) == fmt.Sprint(ps) && strings.Contains(fmt.Sprint(pw), "index out of range") {
		return fmt.Sprintf("%spanics (%v)", invalid, pw)
	}
	if pw != nil || ps != nil {
		return fmt.Sprintf("panic (whole %v, short %v)", pw, ps)
	}
	peak, worst, at := 0.0, 0.0, 0
	for i := range min(len(whole), len(short)) {
		x := float64(whole[i])
		if math.IsNaN(x) || math.IsNaN(float64(short[i])) {
			return fmt.Sprintf("NaN at %d", i)
		}
		peak = max(peak, math.Abs(x))
		if d := math.Abs(x - float64(short[i])); d > worst {
			worst, at = d, i
		}
	}
	if worst > 2e-3*max(1, peak) {
		return fmt.Sprintf("differs by %.3g (peak %.3g), first worst at %d", worst, peak, at)
	}
	return ""
}

func TestEveryPresetDoesNotDependOnTheRuns(t *testing.T) {
	for _, s := range synths() {
		if msg := check(s); msg != "" {
			t.Errorf("%s: %s", s.name, msg)
		}
	}
}
