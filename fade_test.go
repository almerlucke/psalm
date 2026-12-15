package psalm

import "testing"

// a fade is heard to its end, the same whatever the lengths of the runs after it
func TestFadeIsTheSameInAnyRuns(t *testing.T) {
	const buffer = 64
	render := func(runs []int) []float32 {
		f := NewFade(1, buffer)
		f.Cut(buffer, runs[0], func() Channels {
			c := NewChannels(1, runs[0])
			for i := range c[0] {
				c[0][i] = 1
			}
			return c
		})
		var heard []float32
		for i := 0; f.Active() && i < 1000; i++ {
			run := runs[i%len(runs)]
			out := NewChannels(1, run)
			f.AddTo(out, run)
			heard = append(heard, out[0]...)
		}
		return heard
	}
	whole := render([]int{buffer})
	sum := func(x []float32) (s float64) {
		for _, v := range x {
			s += float64(v)
		}
		return
	}
	// a ramp from 1 down over the buffer: its sum is about half the buffer
	if s := sum(whole); s < buffer/2-1 || s > buffer/2+1 {
		t.Fatalf("a ramp of %d frames sums to %v", buffer, s)
	}
	for _, runs := range [][]int{{16}, {7}, {1}, {64, 5, 31}} {
		got := render(runs)
		if len(got) < buffer {
			t.Fatalf("runs %v: heard %d frames, want at least %d", runs, len(got), buffer)
		}
		// the ramp is over the whole runs it was rendered in: the sum is about the same
		if s := sum(got); s < buffer/2-4 || s > buffer/2+4 {
			t.Errorf("runs %v: sums to %v", runs, s)
		}
	}
}

// what was left of an earlier fade goes on under a new one
func TestFadeGoesOnUnderANewOne(t *testing.T) {
	const buffer = 32
	f := NewFade(1, buffer)
	one := func() Channels {
		c := NewChannels(1, buffer)
		for i := range c[0] {
			c[0][i] = 1
		}
		return c
	}
	f.Cut(buffer, buffer, one)
	f.AddTo(NewChannels(1, 8), 8) // 8 heard, 24 left
	f.Cut(buffer, buffer, one)
	if f.len != buffer || f.pos != 0 {
		t.Fatalf("len %d pos %d", f.len, f.pos)
	}
	// the first frame: the old fade's frame 8 (1-8/32) and the new one's start (1)
	out := NewChannels(1, 1)
	f.AddTo(out, 1)
	if want := float32(1 + 1 - 8.0/32); out[0][0] != want {
		t.Errorf("first frame %v, want %v", out[0][0], want)
	}
}

func TestFadeResets(t *testing.T) {
	f := NewFade(2, 16)
	f.Cut(16, 16, func() Channels { return NewChannels(2, 16) })
	if !f.Active() {
		t.Fatal("not active after a cut")
	}
	f.Reset()
	if f.Active() {
		t.Fatal("active after a reset")
	}
}
