package psalm_test

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/mixer"
)

// lengths are buffers of all sorts, up to the buffer size of 256
var lengths = []int{256, 1, 77, 256, 13, 200, 5, 64, 128, 255}

// count puts out the number of every sample, from 1, while it is on
type count struct {
	*psalm.Module
	n   int
	off bool
}

func newCount() *count {
	c := &count{Module: psalm.NewModule(nil, []int{psalm.Stereo})}
	c.SetSelf(c)
	return c
}

func (c *count) Restart() { c.n = 0 }

func (c *count) Synthesize() {
	out := c.Output(0).Channels
	for i := range out[0] {
		c.n++
		v := float32(c.n) / (1 << 20)
		if c.off {
			v = 0
		}
		out[0][i], out[1][i] = v, -v
	}
}

// through passes its input on, and rests while silent
type through struct{ *psalm.Module }

func newThrough() *through {
	t := &through{psalm.NewModule([]int{psalm.Stereo}, []int{psalm.Stereo})}
	t.SetSelf(t)
	return t
}

func (t *through) Synthesize()   { t.Output(0).Channels.Copy(t.Input(0).Channels) }
func (t *through) Tail() float64 { return 0 }

// ticks keeps when the control ticks come
type ticks struct {
	*psalm.Module
	at      []int64
	outside bool // a tick beyond the buffer
	tempo   bool // every tick tells the tempo and the PPQ
}

func newTicks() *ticks {
	t := &ticks{Module: psalm.NewControl(), tempo: true}
	t.SetSelf(t)
	return t
}

func (t *ticks) CtrlTick(tick psalm.CtrlTick) {
	t.at = append(t.at, tick.SampleTimestamp)
	t.outside = t.outside || tick.SampleOffset >= t.Frames()
	t.tempo = t.tempo && tick.BPM == 60 && tick.PPQ == 96
}

func newFramesPatch() *psalm.Psalm {
	psalm.PushConfig(psalm.Config{BPM: 60, PPQ: 96, SampleRate: 48000, BufferSize: 256}) // a tick is 500 samples
	psalm.Seed(1)
	return psalm.New(nil)
}

// render renders samples of the left channel, in buffers of the lengths in turn (nil: whole ones).
// each is called before every buffer with the samples rendered so far
func render(t *testing.T, p *psalm.Psalm, samples int, sizes []int, each func(done int)) []float32 {
	t.Helper()
	var out []float32
	for i := 0; len(out) < samples; i++ {
		want := 256
		if sizes != nil {
			want = sizes[i%len(sizes)]
			p.SetFrames(want)
		}
		if each != nil {
			each(len(out))
		}
		p.ResetRun()
		p.Run()
		left := p.Output(0).Channels[0]
		if len(left) != want || len(p.Output(0).Channels[1]) != want {
			t.Fatalf("buffer %d: %d frames, want %d", i, len(left), want)
		}
		out = append(out, left...)
	}
	return out[:samples]
}

// compare renders a patch in whole buffers and in buffers of all lengths: the same samples
func compare(t *testing.T, samples int, build func(p *psalm.Psalm)) {
	t.Helper()
	one := func(sizes []int) []float32 {
		p := newFramesPatch()
		defer p.Close()
		build(p)
		return render(t, p, samples, sizes, nil)
	}
	want, got := one(nil), one(lengths)
	if slices.Max(want) == 0 {
		t.Fatal("silence")
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sample %d is %v, in whole buffers %v", i, got[i], want[i])
		}
	}
}

func TestFrames(t *testing.T) {
	compare(t, 4096, func(p *psalm.Psalm) {
		c := newCount()
		c.AddTo(p)
		a := newThrough()
		a.AddTo(p)
		a.In(c)
		p.Out(a)
	})
}

func TestFramesSubPatch(t *testing.T) {
	compare(t, 4096, func(p *psalm.Psalm) {
		sub := p.NewSub()
		sub.Within(func() {
			c := newCount()
			c.AddTo(sub)
			sub.Out(c)
		})
		sub.AddTo(p)
		p.Out(sub)
	})
}

// a fade ends at the same sample
func TestFramesFade(t *testing.T) {
	compare(t, 4096, func(p *psalm.Psalm) {
		c := newCount()
		c.AddTo(p)
		c.FadeOut(0.05, nil)
		p.Out(c)
	})
}

// the ticks come at the same samples, within their buffer, however many buffers go without one
func TestFramesTicks(t *testing.T) {
	at := func(sizes []int) []int64 {
		p := newFramesPatch()
		defer p.Close()
		c := newTicks()
		c.AddTo(p)
		render(t, p, 48000, sizes, nil)
		if !c.tempo {
			t.Error("a tick without the tempo")
		}
		if c.outside {
			t.Error("a tick beyond its buffer")
		}
		return c.at
	}
	want, got := at(nil), at(lengths)
	n := min(len(want), len(got))
	if n < 90 || !slices.Equal(got[:n], want[:n]) {
		t.Fatalf("%d ticks at other samples than the %d of whole buffers", len(got), len(want))
	}
}

// a module at rest puts out silence at every length, none of what it played before
func TestFramesResting(t *testing.T) {
	p := newFramesPatch()
	defer p.Close()
	c := newCount()
	c.AddTo(p)
	a := newThrough()
	a.AddTo(p)
	a.In(c)
	p.Out(a)
	render(t, p, 512, []int{256}, nil)
	render(t, p, 16, []int{16}, nil) // sound in the last whole buffer lies beyond this one
	c.off = true
	for _, n := range []int{16, 16, 16, 256, 40, 256} {
		if got := render(t, p, n, []int{n}, nil); slices.ContainsFunc(got, func(v float32) bool { return v != 0 }) {
			t.Fatalf("sound in a buffer of %d frames", n)
		}
	}
}

// the channels of a mixer on several threads, in buffers of all lengths
func TestFramesParallel(t *testing.T) {
	runtime.GOMAXPROCS(max(8, runtime.GOMAXPROCS(0)))
	for _, threads := range []int{0, 1, 4} {
		compare(t, 4096, func(p *psalm.Psalm) {
			mix := mixer.New(p)
			for i := range 6 {
				c := newCount()
				c.n = i * 1000
				c.AddTo(p)
				mix.Channel(fmt.Sprintf("count %d", i), c, mixer.StripConfig{Volume: -12})
			}
			p.Out(mix.Master())
			if threads > 0 {
				p.Parallel(threads, mix)
			}
		})
	}
}

func TestFramesAllocateNothing(t *testing.T) {
	p := newFramesPatch()
	defer p.Close()
	c := newCount()
	c.AddTo(p)
	p.Out(c)
	i := 0
	if n := testing.AllocsPerRun(100, func() {
		p.SetFrames(lengths[i%len(lengths)])
		i++
		p.ResetRun()
		p.Run()
	}); n != 0 {
		t.Errorf("%g allocations a buffer", n)
	}
}

// device is an audio engine the test calls itself
type device struct {
	callback func(in, out [][]float32)
}

func (d *device) Init() error                             { return nil }
func (d *device) Start() error                            { return nil }
func (d *device) Stop() error                             { return nil }
func (d *device) Close() error                            { return nil }
func (d *device) SetCallback(f func(in, out [][]float32)) { d.callback = f }
func (d *device) GetSampleRate() float64                  { return 48000 }
func (d *device) GetBufferSize() int                      { return 256 }

// a module connected but never added to the patch is not reset with it: its length still follows
func TestFramesNotAdded(t *testing.T) {
	p := newFramesPatch()
	defer p.Close()
	a := newThrough()
	a.AddTo(p)
	a.In(newCount())
	p.Out(a)
	render(t, p, 13, []int{13}, nil) // its one run
	render(t, p, 768, []int{256, 7, 256}, nil)
}

// after playing, the patch renders whole buffers again
func TestFramesAfterStop(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 96, SampleRate: 48000, BufferSize: 256})
	d := &device{}
	p := psalm.New(d)
	defer p.Close()
	if err := p.AudioStart(); err != nil {
		t.Fatal(err)
	}
	buf := [][]float32{make([]float32, 100), make([]float32, 100)}
	d.callback(buf, buf)
	if err := p.AudioStop(); err != nil {
		t.Fatal(err)
	}
	if p.Frames() != 256 {
		t.Fatalf("%d frames after stopping", p.Frames())
	}
}

// whatever number of frames a device delivers, more than the buffer size too, is rendered
func TestFramesOfADevice(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 96, SampleRate: 48000, BufferSize: 256})
	d := &device{}
	p := psalm.New(d)
	defer p.Close()
	a := newThrough()
	a.AddTo(p)
	a.In(p.PatchInput(0))
	p.Out(a)
	given := 0
	for _, frames := range []int{256, 100, 1000, 7, 512} {
		in := [][]float32{make([]float32, frames), make([]float32, frames)}
		out := [][]float32{make([]float32, frames), make([]float32, frames)}
		for i := range frames {
			given++
			in[0][i], in[1][i] = float32(given), float32(-given)
		}
		d.callback(in, out)
		if !slices.Equal(out[0], in[0]) || !slices.Equal(out[1], in[1]) {
			t.Fatalf("a buffer of %d frames did not come through", frames)
		}
	}
}

// runs keeps the runs a module hears of, and its ticks
type runs struct {
	*psalm.Module
	starts          []int64
	ticks, tickless int
	ticked          bool
	bad             []psalm.CtrlTick // ticks that are not of the run started last
	position        float64          // of the run started last, in ticks
	positions       []float64        // of every run
	drift           float64          // the most a tick was off the place its run gave it, in ticks
}

func newRuns() *runs {
	r := &runs{Module: psalm.NewControl(), ticked: true}
	r.SetSelf(r)
	return r
}

func (r *runs) StartRun(run psalm.RunStart) {
	if !r.ticked {
		r.tickless++
	}
	r.ticked = false
	r.starts = append(r.starts, run.SampleTimestamp)
	r.position = run.TickPosition
	r.positions = append(r.positions, run.TickPosition)
}

func (r *runs) CtrlTick(tick psalm.CtrlTick) {
	r.ticks++
	r.ticked = true
	if len(r.starts) == 0 || tick.SampleTimestamp-int64(tick.SampleOffset) != r.starts[len(r.starts)-1] {
		r.bad = append(r.bad, tick)
	}
	if r.position > 0 { // a tick is 500 samples
		r.drift = max(r.drift, math.Abs(r.position+float64(tick.SampleOffset)/500-float64(tick.TickTimestamp)))
	}
}

// every run reaches a module once, before its ticks, with a tick or without one, within a sub
// patch too
func TestFramesStartRun(t *testing.T) {
	p := newFramesPatch() // a tick is 500 samples
	defer p.Close()
	r := newRuns()
	r.AddTo(p)
	group := psalm.NewPatch(nil, nil)
	inner := newRuns()
	group.Add(inner)
	p.Add(group)
	var want []int64
	render(t, p, 4096, lengths, func(done int) { want = append(want, int64(done)) })
	for name, got := range map[string]*runs{"the patch": r, "a patch in it": inner} {
		if !slices.Equal(got.starts, want) || got.ticks == 0 || got.tickless == 0 || len(got.bad) != 0 || got.drift > 0.01 {
			t.Errorf("%s: %d runs heard of %d, %d ticks, %d runs without one, %d ticks out of their run, %g ticks off",
				name, len(got.starts), len(want), got.ticks, got.tickless, len(got.bad), got.drift)
		}
	}
}

// the position of a run is never behind the one before, when the clock is made to wait (DelayStart)
func TestTickPositionNeverGoesBack(t *testing.T) {
	p := newFramesPatch()
	defer p.Close()
	r := newRuns()
	r.AddTo(p)
	render(t, p, 8192, lengths, func(done int) {
		if done%1700 < 256 { // in the middle of ticks, of all lengths
			p.DelayStart(float64(100 + done%900))
		}
	})
	if !slices.IsSorted(r.positions) || r.positions[len(r.positions)-1] < 5 {
		t.Errorf("positions %v", r.positions)
	}
}

// a glide takes a buffer in runs of any length, and a run that goes past its end holds
func TestGlide(t *testing.T) {
	for _, runs := range [][]int{{256}, {64}, {1}, {77, 13, 200}, {255, 255, 2}} {
		var g psalm.Glide
		pos, travelled := 0.0, 0.0 // of the distance left, as a part of the whole
		frames := 0
		for i := 0; frames < 600; i++ {
			n := runs[i%len(runs)]
			frac, ramp := g.Step(n, 256)
			if ramp < 1 || ramp > n {
				t.Fatalf("runs %v: a ramp of %d in a run of %d", runs, ramp, n)
			}
			// the ramp is a straight line: the part of the way gone is the part of the frames
			travelled += (1 - travelled) * frac
			pos = float64(min(frames+ramp, 256)) / 256
			if frames < 256 && frames+n >= 256 && math.Abs(travelled-1) > 1e-9 {
				t.Fatalf("runs %v: %v of the way at the end of the buffer", runs, travelled)
			}
			if frac < 1 && math.Abs(travelled-pos) > 1e-9 {
				t.Fatalf("runs %v: %v of the way at frame %d, want %v", runs, travelled, frames+ramp, pos)
			}
			frames += n
			if travelled >= 1 {
				g.Done()
				travelled = 0
				break
			}
		}
	}
}

// scale passes its input on, times a gain (no tail: it goes on in a loop)
type scale struct {
	*psalm.Module
	gain float32
}

func newScale(gain float32) *scale {
	s := &scale{Module: psalm.NewModule([]int{psalm.Stereo}, []int{psalm.Stereo}), gain: gain}
	s.SetSelf(s)
	return s
}

func (s *scale) Synthesize() {
	for c, ch := range s.Output(0).Channels {
		for i, x := range s.Input(0).Channels[c] {
			ch[i] = x * s.gain
		}
	}
}

// feedback loop: a connection that closes a loop brings in what the module gave a buffer ago (the
// buffer size, 256 frames), whatever the lengths of the runs
func TestFramesFeedback(t *testing.T) {
	build := func(p *psalm.Psalm) {
		c := newCount()
		c.AddTo(p)
		sum := newScale(1)
		sum.AddTo(p)
		echo := newScale(0.5)
		echo.AddTo(p)
		sum.In(c)
		sum.In(echo)
		echo.In(sum)
		p.Out(sum)
	}
	compare(t, 4096, build)
	p := newFramesPatch()
	defer p.Close()
	build(p)
	out := render(t, p, 1024, lengths, nil)
	// sample n of the count is n+1 (from 1): the loop adds half of what was there 256 frames before
	for _, i := range []int{300, 700, 1000} {
		want := float32(i+1)/(1<<20) + 0.5*out[i-256]
		if math.Abs(float64(out[i]-want)) > 1e-7 {
			t.Fatalf("sample %d is %v, want %v: the loop is not 256 frames", i, out[i], want)
		}
	}
}

// a loop is the same entered from the other side, and from a module into itself; and one that is
// taken apart goes on without it
func TestFramesFeedbackShapes(t *testing.T) {
	compare(t, 4096, func(p *psalm.Psalm) { // entered at the echo
		c := newCount()
		c.AddTo(p)
		sum := newScale(1)
		sum.AddTo(p)
		echo := newScale(0.5)
		echo.AddTo(p)
		sum.In(c)
		sum.In(echo)
		echo.In(sum)
		p.Out(echo)
	})
	compare(t, 4096, func(p *psalm.Psalm) { // into itself
		c := newCount()
		c.AddTo(p)
		s := newScale(0.5)
		s.AddTo(p)
		s.In(c, 0, 0, s, 0, 0)
		p.Out(s)
	})
	compare(t, 4096, func(p *psalm.Psalm) { // a loop through a patch
		c := newCount()
		c.AddTo(p)
		sum := newScale(1)
		sum.AddTo(p)
		inner := psalm.NewPatch([]int{psalm.Stereo}, []int{psalm.Stereo})
		echo := newScale(0.5)
		echo.AddTo(inner)
		echo.In(inner.PatchInput(0))
		inner.Out(echo)
		inner.AddTo(p)
		inner.In(sum)
		sum.In(c, 0, 0, inner, 0, 0)
		p.Out(sum)
	})
	// a loop through a patch, entered at the patch: the echo comes back after 256 frames
	{
		p := newFramesPatch()
		defer p.Close()
		c := newCount()
		c.AddTo(p)
		sum := newScale(1)
		sum.AddTo(p)
		inner := psalm.NewPatch([]int{psalm.Stereo}, []int{psalm.Stereo})
		echo := newScale(0.5)
		echo.AddTo(inner)
		echo.In(inner.PatchInput(0))
		inner.Out(echo)
		inner.AddTo(p)
		inner.In(sum)
		sum.In(c, 0, 0, inner, 0, 0)
		p.Out(inner)
		out := render(t, p, 1024, lengths, nil)
		for _, i := range []int{300, 700, 1000} {
			if want := 0.5 * (float32(i+1)/(1<<20) + out[i-256]); math.Abs(float64(out[i]-want)) > 1e-7 {
				t.Fatalf("patch loop: sample %d is %v, want %v", i, out[i], want)
			}
		}
	}
	p := newFramesPatch()
	defer p.Close()
	c := newCount()
	c.AddTo(p)
	sum := newScale(1)
	sum.AddTo(p)
	echo := newScale(0.5)
	echo.AddTo(p)
	sum.In(c)
	sum.In(echo)
	echo.In(sum)
	p.Out(sum)
	before := render(t, p, 1024, lengths, nil)
	p.Do(func() {
		if !echo.Disconnect(0, sum, 0) {
			t.Fatal("not disconnected")
		}
	})
	after := render(t, p, 2048, lengths, nil)
	if before[1000] == 0 {
		t.Fatal("silence")
	}
	// without the echo what is heard is the count alone, going up by a step a sample
	if d := after[1500] - after[1499]; math.Abs(float64(d-1.0/(1<<20))) > 1e-9 {
		t.Fatalf("the count goes up by %v a sample without the loop, want one step", d)
	}
}

// firstRunAllocs builds a patch and counts the allocations of its first run: the least of a few
// tries, since the count is of the whole program (a goroutine of the test runner may add one)
func firstRunAllocs(build func(p *psalm.Psalm)) uint64 {
	least := ^uint64(0)
	for range 5 {
		p := newFramesPatch()
		build(p)
		var before, after runtime.MemStats
		p.SetFrames(100)
		runtime.ReadMemStats(&before)
		p.ResetRun()
		p.Run()
		runtime.ReadMemStats(&after)
		p.Close()
		least = min(least, after.Mallocs-before.Mallocs)
	}
	return least
}

// the rings of a loop are made when it is connected, not in the first run: nothing is allocated
// on the audio thread
func TestFramesFeedbackAllocatesWhenConnected(t *testing.T) {
	for _, entry := range []string{"sum", "echo"} {
		n := firstRunAllocs(func(p *psalm.Psalm) {
			c := newCount()
			c.AddTo(p)
			sum := newScale(1)
			sum.AddTo(p)
			echo := newScale(0.5)
			echo.AddTo(p)
			sum.In(c)
			sum.In(echo)
			echo.In(sum)
			if entry == "sum" {
				p.Out(sum)
			} else {
				p.Out(echo)
			}
		})
		if n > 0 {
			t.Errorf("entered at the %s: %d allocations in the first run", entry, n)
		}
	}
}

// a loop of several ways round has a ring on every one of them, from the connection
func TestFramesFeedbackDiamond(t *testing.T) {
	build := func(p *psalm.Psalm) {
		c := newCount()
		c.AddTo(p)
		x, y, z, w := newScale(1), newScale(0.5), newScale(0.25), newScale(1)
		for _, m := range []*scale{x, y, z, w} {
			m.AddTo(p)
		}
		x.In(c)
		y.In(x)
		z.In(x)
		w.In(y, 0, 0, z, 0, 0)
		x.In(w) // closes the loop
		p.Out(x)
	}
	compare(t, 4096, build)
	if n := firstRunAllocs(build); n > 0 {
		t.Errorf("%d allocations in the first run: a way round had no ring", n)
	}
}

// a restart starts the loop over: nothing of what went round before comes back
func TestFramesFeedbackRestart(t *testing.T) {
	p := newFramesPatch()
	defer p.Close()
	c := newCount()
	c.AddTo(p)
	sum := newScale(1)
	sum.AddTo(p)
	echo := newScale(0.5)
	echo.AddTo(p)
	sum.In(c)
	sum.In(echo)
	echo.In(sum)
	p.Out(sum)
	first := render(t, p, 1024, nil, nil)
	p.Restart()
	c.Restart() // the count starts from 1 again
	again := render(t, p, 1024, nil, nil)
	for i := range first {
		if first[i] != again[i] {
			t.Fatalf("sample %d is %v after a restart, %v the first time", i, again[i], first[i])
		}
	}
}
