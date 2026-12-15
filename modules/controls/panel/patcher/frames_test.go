package patcher_test

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
)

// an LFO keeps its rate, and a random source its pace, when runs are shorter than a tick
func TestSourcesKeepTime(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 60, PPQ: 96, SampleRate: 48000, BufferSize: 256}) // a tick is 500 samples
	defer psalm.PopConfig()
	p := psalm.New(nil)
	defer p.Close()
	lfo := patcher.NewLFO(3)
	lfo.Wave = 2 // a saw: the value is the place in the cycle
	lfo.AddTo(p)
	random := patcher.NewRandom(10)
	random.AddTo(p)

	lengths, done := []int{256, 1, 77, 13, 200}, 0
	changes, last := 0, random.Value()
	for i := 0; done < 48000; i++ {
		n := lengths[i%len(lengths)]
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		done += n
		// the value is where the wave is at the end of the run
		want := math.Mod(3*float64(done)/48000, 1)
		if d := math.Abs(lfo.Value() - want); min(d, 1-d) > 1e-6 {
			t.Fatalf("after %d samples the LFO is at %g, want %g", done, lfo.Value(), want)
		}
		if v := random.Value(); v != last {
			changes, last = changes+1, v
		}
	}
	if changes < 9 || changes > 11 {
		t.Errorf("%d new random values in a second at 10 Hz", changes)
	}
}
