package organ

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
)

// a cycle of runs of all lengths up to 256, of 2560 frames
var cycle = []int{256, 1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153}

// runs renders frames of an organ in a patch, in runs of the lengths in turn (nil: whole ones)
func runs(p *psalm.Psalm, o *Organ, frames int, lengths []int) []float64 {
	var x []float64
	for i := 0; len(x) < frames; i++ {
		n := o.Config().BufferSize
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		for _, s := range o.Output(0).Channels[0] {
			x = append(x, float64(s))
		}
	}
	return x
}

// what sounds is faded out over the run after an adopt, whatever the lengths of the runs, and the
// new organ sounds as it is made
func TestAdoptFadesInRunsOfAnyLength(t *testing.T) {
	for _, tail := range []int{0, 1, 77, 153} { // the length of the last run before the adopt
		p := psalm.New(nil)
		defer p.SetFrames(1 << 20) // the next test finds whole buffers
		a := New(Presets["full"]())
		a.AddTo(p)
		p.Out(a)
		for i, k := range []float64{48, 55, 60, 64} {
			down(a, string(rune('a'+i)), k)
		}
		a.ReceiveMessage(psalm.Message{"sustain": 1.0})
		before := runs(p, a, 2560, cycle)
		if tail > 0 {
			before = append(before, runs(p, a, tail, []int{tail})...)
		}
		last := before[len(before)-1]
		b := New(Presets["flute"]()) // made in the patch of a, as a module is in the patch that is current
		if !a.Adopt(b) {
			t.Fatal("no adopt")
		}
		down(a, "p", 57)
		pw := psalm.New(nil)
		defer pw.SetFrames(1 << 20) // the next test finds whole buffers
		want := New(Presets["flute"]())
		want.AddTo(pw)
		pw.Out(want)
		down(want, "p", 57)
		got, ref := runs(p, a, 2560, cycle), runs(pw, want, 2560, nil)
		n := a.Config().BufferSize + 256 // the old sound fades out over a buffer or a little more
		if peakOf(got[:n]) == 0 {
			t.Errorf("tail %d: what sounded is cut at once", tail)
		}
		if step := math.Abs(got[0] - last); step > 0.2*peakOf(got[:n]) {
			t.Errorf("tail %d: a jump of %v at the adopt", tail, step)
		}
		for i := n; i < 2560; i++ {
			if math.Abs(got[i]-ref[i]) > 1e-6 {
				t.Fatalf("tail %d: sample %d: %v against %v", tail, i, got[i], ref[i])
			}
		}
	}
}

// the fade ends where it is meant to: silent, not cut at the end of a short run
func TestAdoptFadeEndsInRunsOfAnyLength(t *testing.T) {
	for _, tail := range []int{1, 77, 153, 256} { // the length of the last run before the adopt
		p := psalm.New(nil)
		defer p.SetFrames(1 << 20) // the next test finds whole buffers
		a := New(Presets["full"]())
		a.AddTo(p)
		p.Out(a)
		for i, k := range []float64{48, 55, 60, 64} {
			down(a, string(rune('a'+i)), k)
		}
		a.ReceiveMessage(psalm.Message{"sustain": 1.0})
		runs(p, a, 2560, cycle)
		runs(p, a, tail, []int{tail})
		if !a.Adopt(New(Presets["flute"]())) {
			t.Fatal("no adopt")
		}
		got := runs(p, a, 2560, cycle)
		bs := a.Config().BufferSize
		fade := (bs + tail - 1) / tail * tail // as many runs as take a buffer
		peak := peakOf(got[:fade])
		if peak == 0 {
			t.Fatalf("tail %d: what sounded is cut at once", tail)
		}
		if end := math.Abs(got[fade-1]); end > 0.05*peak {
			t.Errorf("tail %d: the fade ends at %v (peak %v)", tail, end, peak)
		}
		if left := peakOf(got[fade:]); left > 1e-9 {
			t.Errorf("tail %d: sound left after the fade: %v", tail, left)
		}
	}
}

// an adopt in a run shorter than the one before (the patch sets the length, then adopts at the start
// of the run) fades what sounded as it does in a patch that was fitted to the run: nothing is left
// of the buffer before
func TestAdoptInAShorterRun(t *testing.T) {
	render := func(fit bool) []float64 {
		p := psalm.New(nil)
		defer p.SetFrames(1 << 20) // the next test finds whole buffers
		a := New(Presets["full"]())
		a.AddTo(p)
		p.Out(a)
		for i, k := range []float64{48, 55, 60, 64} {
			down(a, string(rune('a'+i)), k)
		}
		runs(p, a, 2560, nil) // whole runs
		p.SetFrames(64)
		if fit {
			a.Fit()
		}
		if !a.Adopt(New(Presets["flute"]())) {
			t.Fatal("no adopt")
		}
		return runs(p, a, 2560, []int{64})
	}
	got, want := render(false), render(true)
	if peakOf(want[:256]) == 0 {
		t.Fatal("what sounded is cut at once")
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Fatalf("sample %d: %v against %v", i, got[i], want[i])
		}
	}
}
