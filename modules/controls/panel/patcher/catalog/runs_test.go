package catalog_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/midi"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher/catalog"
)

// noise is a source of the same samples whatever the lengths of the runs: a burst of noise for a
// third of a second, then nothing, so what an effect has left rings out
type noise struct {
	*psalm.Module
	n uint32
}

func newNoise() *noise {
	m := &noise{Module: psalm.NewModule(nil, []int{psalm.Stereo})}
	m.SetSelf(m)
	return m
}

func (m *noise) Synthesize() {
	for c, ch := range m.Output(0).Channels {
		for i := range ch {
			x := (m.n+uint32(i))*2654435761 + uint32(c)*40503
			x ^= x >> 15
			x *= 2246822519
			x ^= x >> 13
			v := float32(x)/float32(1<<32)*2 - 1
			if m.n+uint32(i) > 15000 {
				v = 0
			}
			ch[i] = 0.3 * v
		}
	}
	m.n += uint32(len(m.Output(0).Channels[0]))
}

// cycle is a cycle of runs of all lengths up to the buffer size, of 2560 frames: the notes come on
// the start of a cycle, so they fall on the same sample in whole buffers
var cycle = []int{256, 1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153}

// renderKind plays a kind for some cycles in runs of the lengths (nil: whole ones): an effect
// hears noise, a synth plays notes
func renderKind(k patcher.Kind, preset string, lengths []int) (out [][]float32, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	psalm.Seed(1)
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	var made *patcher.Made
	p.Within(func() { made, err = k.Make(preset) })
	if err != nil {
		return nil, err
	}
	m := made.Module
	m.AddTo(p)
	for _, e := range made.Extra {
		e.AddTo(p)
	}
	src := newNoise()
	src.AddTo(p)
	for _, in := range k.Ins {
		if in.Type == patcher.Audio {
			src.Connect(0, m, in.Index)
		}
	}
	p.Out(m)
	note := func(on bool, id string, pitch float64) {
		msg := psalm.Message{"command": "trigger", "tick": psalm.CtrlTick{}, "amplitude": 0.8,
			"message": psalm.Message{"pitch": pitch, "velocity": 0.8}}
		if on {
			msg["noteOn"] = id
		} else {
			msg["noteOff"] = id
		}
		m.ReceiveMessage(msg)
	}
	out = make([][]float32, 2)
	for done, i := 0, 0; done < 20*2560; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		if k.Group == "Synths" {
			switch done {
			case 0:
				note(true, "a", 57)
			case 2 * 2560:
				note(true, "b", 64)
			case 8 * 2560:
				note(false, "a", 57)
			}
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		for c := range out {
			ch := p.Output(0).Channels
			out[c] = append(out[c], ch[min(c, len(ch)-1)]...)
		}
		done += n
	}
	return out, nil
}

// every synth and effect of the catalog sounds the same in runs of all lengths as in whole
// buffers (the buffer size is only how a device cuts the sound up)
func TestKindsDoNotDependOnTheRuns(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: sr, BufferSize: 256})
	defer psalm.PopConfig()
	var bad []string
	for _, k := range catalog.Kinds(catalog.Config{Input: midi.NewQueue(), Drums: "../../../../../assets/sounds/drums"}) {
		if k.Group != "Synths" && k.Group != "Effects" || k.Name == "clap" || k.Name == "clap fx" || k.Name == "vst3" || k.Name == "vst3 fx" {
			continue
		}
		preset := ""
		if len(k.Presets) > 0 {
			preset = k.Presets[0]
		}
		whole, err := renderKind(k, preset, nil)
		if err != nil {
			t.Logf("%s: not rendered whole: %v", k.Name, err)
			continue
		}
		short, err := renderKind(k, preset, cycle)
		switch {
		case err != nil:
			bad = append(bad, fmt.Sprintf("%s: %v", k.Name, err))
		case len(short[0]) != len(whole[0]):
			bad = append(bad, fmt.Sprintf("%s: %d samples, not %d", k.Name, len(short[0]), len(whole[0])))
		default:
			worst, at, peak := 0.0, -1, 0.0
			for c := range whole {
				for i := range whole[c] {
					peak = max(peak, math.Abs(float64(whole[c][i])))
					if d := math.Abs(float64(whole[c][i] - short[c][i])); d > worst {
						worst, at = d, i
					}
				}
			}
			if peak < 1e-4 {
				t.Logf("%s: silent in both (peak %g)", k.Name, peak)
			}
			tol := 1e-4
			if k.Name == "piano" { // a voice goes to rest when it is 60 dB under its loudest, judged once per buffer's worth of runs
				tol = 1e-3
			}
			if worst > tol*max(1, peak) {
				bad = append(bad, fmt.Sprintf("%s: differs by %.2g (of a peak of %.2g) first at sample %d", k.Name, worst, peak, at))
			}
		}
	}
	slices.Sort(bad)
	if len(bad) > 0 {
		t.Errorf("%d kinds depend on the length of the runs:\n  %s", len(bad), strings.Join(bad, "\n  "))
	}
}
