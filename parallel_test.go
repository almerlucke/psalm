package psalm_test

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/score"
	"github.com/almerlucke/psalm/modules/effects/fdnreverb"
	"github.com/almerlucke/psalm/modules/mixer"
	"github.com/almerlucke/psalm/modules/oscillators/lfo"
	"github.com/almerlucke/psalm/modules/playlist"
	"github.com/almerlucke/psalm/synths/drumsynth"
	"github.com/almerlucke/psalm/synths/dx"
	"github.com/almerlucke/psalm/synths/grains"
	"github.com/almerlucke/psalm/synths/modal"
	"github.com/almerlucke/psalm/synths/piano"
	"github.com/almerlucke/psalm/synths/pulsar"
	"github.com/almerlucke/psalm/synths/shaper"
	"github.com/almerlucke/psalm/synths/subtractive"
	"github.com/almerlucke/psalm/synths/supersaw"
	"github.com/almerlucke/psalm/synths/vocal"
	"github.com/almerlucke/psalm/synths/waveguide"
)

type synthMaker func() psalm.Modular

func subtractiveSynth() psalm.Modular {
	cfg := subtractive.PluckPreset()
	cfg.Drift = 5 // random while playing
	return subtractive.NewPoly(cfg, 4)
}

// track adds a synth playing a loop of its own, and a channel for it
func track(p *psalm.Psalm, mix *mixer.Mixer, i int, synth psalm.Modular, sends map[string]float64) *mixer.Strip {
	synth.AddTo(p)
	var notes []score.Note
	for _, step := range []float64{0, 3, 7, 10} {
		notes = append(notes, score.Note{Pitches: []float64{40 + float64(i%12) + step}, Beats: 0.25})
	}
	synth.ValueIn(score.NewSequencer(notes, score.Config{Amp: 0.3, Loop: true}).AddTo(p))
	cfg := mixer.StripConfig{Volume: -12, Sends: map[string]float64{}}
	for k, v := range sends {
		cfg.Sends[k] = v
	}
	return mix.Channel(fmt.Sprintf("track %d", i), synth, cfg)
}

type rig struct {
	p      *psalm.Psalm
	mix    *mixer.Mixer
	strips []*mixer.Strip
	synths []psalm.Modular
}

// newRig builds a track per maker, through a mixer with a reverb bus
func newRig(makers []synthMaker) *rig {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 96, SampleRate: 48000, BufferSize: 256})
	psalm.Seed(1)
	p := psalm.New(nil)
	mix := mixer.New(p)
	mix.Bus("reverb", mixer.StripConfig{Volume: -12}, fdnreverb.New(fdnreverb.DefaultConfig()).AddTo(p))
	r := &rig{p: p, mix: mix}
	for i, make := range makers {
		s := make()
		r.synths = append(r.synths, s)
		r.strips = append(r.strips, track(p, mix, i, s, map[string]float64{"reverb": 0.3}))
	}
	p.Out(mix.Master())
	return r
}

func subtractiveRig(n int) *rig {
	var makers []synthMaker
	for range n {
		makers = append(makers, subtractiveSynth)
	}
	return newRig(makers)
}

func (r *rig) render(buffers int, at map[int]func()) []float32 {
	var out []float32
	for i := range buffers {
		if f := at[i]; f != nil {
			r.p.Do(f)
		}
		r.p.ResetRun()
		r.p.Run()
		for _, ch := range r.p.Output(0).Channels {
			out = append(out, ch...)
		}
	}
	return out
}

// same renders a patch with threads and without, and compares every sample
func same(t *testing.T, build func() (*rig, map[int]func()), buffers int, threads ...int) {
	t.Helper()
	runtime.GOMAXPROCS(max(8, runtime.GOMAXPROCS(0)))
	render := func(n int) []float32 {
		r, at := build()
		defer r.p.Close()
		r.p.Parallel(n, r.mix)
		return r.render(buffers, at)
	}
	ref := render(1)
	if slices.Max(ref) < 0.01 {
		t.Fatal("silence")
	}
	for _, n := range threads {
		got := render(n)
		for i := range ref {
			if math.Float32bits(ref[i]) != math.Float32bits(got[i]) {
				t.Fatalf("%d threads: sample %d is %v, one thread gives %v", n, i, got[i], ref[i])
			}
		}
	}
}

// without random numbers taken while playing, Parallel sounds as the patch without it
func TestParallelSameAsWithout(t *testing.T) {
	build := func() *rig {
		var makers []synthMaker
		for range 6 {
			makers = append(makers, func() psalm.Modular { return subtractive.NewPoly(subtractive.BassPreset(), 4) })
		}
		return newRig(makers)
	}
	want := build().render(200, nil)
	r := build()
	defer r.p.Close()
	r.p.Parallel(4, r.mix)
	if got := r.render(200, nil); !slices.Equal(got, want) {
		t.Fatal("Parallel changed the sound")
	}
	if n := r.p.ParallelJobs(); n != 6 {
		t.Fatalf("%d jobs, want 6", n)
	}
}

// every synth, two of each: run with -race
func TestParallelSynths(t *testing.T) {
	makers := []synthMaker{
		subtractiveSynth,
		func() psalm.Modular { return drumsynth.NewPoly(drumsynth.DefaultConfig(), 4) },
		func() psalm.Modular { return dx.NewPoly(dx.BellPreset(), 4, 2) },
		func() psalm.Modular {
			cfg := grains.DefaultConfig()
			cfg.Source = grains.NewOscillator()
			return grains.NewPoly(cfg, 4)
		},
		func() psalm.Modular { return modal.NewPoly(modal.DefaultConfig(), 4) },
		func() psalm.Modular { return piano.NewPoly(piano.DefaultConfig(), 4) },
		func() psalm.Modular { return pulsar.NewPoly(pulsar.CracklePreset(), 4) },
		func() psalm.Modular { return shaper.NewPoly(shaper.DefaultConfig(), 4) },
		func() psalm.Modular { return supersaw.NewPoly(supersaw.DefaultConfig(), 4) },
		func() psalm.Modular { return vocal.NewPoly(vocal.DefaultConfig(), 4) },
		func() psalm.Modular { return waveguide.NewPoly(waveguide.DefaultConfig(), 4) },
	}
	same(t, func() (*rig, map[int]func()) { return newRig(append(slices.Clone(makers), makers...)), nil }, 100, 4, 8)
}

// changes while playing: a track faded away (mixer and source), one added, one removed at once
func TestParallelChanges(t *testing.T) {
	same(t, func() (*rig, map[int]func()) {
		r := subtractiveRig(8)
		return r, map[int]func(){
			20: func() {
				if err := r.mix.Remove("track 2", 0.05); err != nil {
					t.Error(err)
				}
				r.p.FadeRemove(r.synths[3], 0.05)
			},
			60:  func() { track(r.p, r.mix, 9, subtractiveSynth(), nil) },
			90:  func() { r.p.Remove(r.synths[5]) },
			100: func() { r.strips[0].SetSolo(true) },
		}
	}, 140, 4, 8)
}

// tap outputs what comes in, late by a delay it reports
type late struct{ *psalm.Module }

func newLate() *late {
	l := &late{Module: psalm.NewModule([]int{2}, []int{2})}
	l.SetSelf(l)
	return l
}

func (l *late) SignalLatency() int { return 100 }
func (l *late) Synthesize()        { l.Output(0).Channels.Copy(l.Input(0).Channels) }

// the strips are lined up before the split (run with -race)
func TestParallelAlign(t *testing.T) {
	same(t, func() (*rig, map[int]func()) {
		r := subtractiveRig(6)
		insert := newLate()
		insert.AddTo(r.p)
		synth := subtractiveSynth().AddTo(r.p)
		insert.In(synth)
		r.mix.Channel("late", insert, mixer.StripConfig{})
		return r, nil
	}, 60, 4, 8)
}

// however the strips are named, their mixer is lined up before the split (run with -race)
func TestParallelAlignNamed(t *testing.T) {
	runtime.GOMAXPROCS(max(8, runtime.GOMAXPROCS(0)))
	build := func() *rig {
		r := subtractiveRig(6)
		insert := newLate()
		insert.AddTo(r.p)
		insert.In(subtractiveSynth().AddTo(r.p))
		r.strips = append(r.strips, r.mix.Channel("late", insert, mixer.StripConfig{}))
		return r
	}
	ref := build()
	defer ref.p.Close()
	want := ref.render(60, nil)

	r := build()
	defer r.p.Close()
	var strips []psalm.Modular
	for _, s := range r.strips {
		strips = append(strips, s)
	}
	r.p.Parallel(8, psalm.Each(strips...))
	if got := r.render(60, nil); !slices.Equal(got, want) {
		t.Fatal("sounds different with the strips named one by one")
	}
}

// branches with something in common share a job
func TestParallelShared(t *testing.T) {
	jobs := func(want int, link func(r *rig)) {
		t.Helper()
		same(t, func() (*rig, map[int]func()) {
			r := subtractiveRig(4)
			link(r)
			return r, nil
		}, 40, 4)
		r := subtractiveRig(4)
		defer r.p.Close()
		link(r)
		r.p.Parallel(4, r.mix)
		r.render(2, nil)
		if got := r.p.ParallelJobs(); got != want {
			t.Fatalf("%d jobs, want %d", got, want)
		}
	}
	// a side chain: the sound of one synth into the insert of another
	jobs(3, func(r *rig) {
		insert := newLate()
		insert.AddTo(r.p)
		insert.In(r.synths[0])
		insert.In(r.synths[1])
		r.mix.Channel("chain", insert, mixer.StripConfig{})
		// the insert joins the first two
	})
	// feedback from the master into a strip: all strips are upstream of themselves, none goes early
	jobs(0, func(r *rig) {
		insert := newLate()
		insert.AddTo(r.p)
		insert.In(r.mix.Master())
		r.mix.Channel("feedback", insert, mixer.StripConfig{Volume: -30})
	})
	// a value connection from one branch to another
	jobs(3, func(r *rig) { r.synths[1].ValueConnect(0, r.synths[2], 0) })
}

func TestParallelTogether(t *testing.T) {
	r := subtractiveRig(4)
	defer r.p.Close()
	r.p.Parallel(4, r.mix)
	r.p.Together(r.synths[0], r.synths[3])
	r.render(2, nil)
	if got := r.p.ParallelJobs(); got != 3 {
		t.Fatalf("%d jobs, want 3", got)
	}
}

// random streams taken while playing don't depend on which thread asks first
type noise struct {
	*psalm.Module
	after int // buffers of silence before it draws
}

func newNoise() psalm.Modular {
	n := &noise{Module: psalm.NewModule(nil, []int{2})}
	n.SetSelf(n)
	return n
}

func (n *noise) Synthesize() {
	if n.after > 0 {
		n.after--
		return
	}
	for _, ch := range n.Output(0).Channels {
		for i := range ch {
			ch[i] = float32(n.Rand().Float64() - 0.5)
		}
	}
}

func TestParallelRandom(t *testing.T) {
	build := func() (*rig, map[int]func()) {
		r := newRig(nil)
		for i := range 8 {
			n := newNoise()
			n.AddTo(r.p)
			r.mix.Channel(fmt.Sprintf("noise %d", i), n, mixer.StripConfig{Volume: -18})
		}
		return r, nil
	}
	for range 20 { // the order threads ask in differs from run to run
		same(t, build, 2, 8)
	}
}

// handing the jobs to the workers allocates nothing
func TestParallelAllocations(t *testing.T) {
	measure := func(threads int) float64 {
		r := newRig(nil)
		defer r.p.Close()
		for i := range 8 {
			n := newNoise()
			n.AddTo(r.p)
			r.mix.Channel(fmt.Sprintf("noise %d", i), n, mixer.StripConfig{})
		}
		if threads > 0 {
			r.p.Parallel(threads, r.mix)
		}
		step := func() { r.p.ResetRun(); r.p.Run() }
		for range 50 {
			step()
		}
		return testing.AllocsPerRun(200, step)
	}
	runtime.GOMAXPROCS(max(8, runtime.GOMAXPROCS(0)))
	if without, with := measure(0), measure(4); with > without {
		t.Fatalf("%v allocations per buffer, %v without Parallel", with, without)
	}
}

func BenchmarkParallel(b *testing.B) {
	for _, threads := range []int{1, 2, 4, 8} {
		b.Run(fmt.Sprint(threads), func(b *testing.B) {
			r := subtractiveRig(16)
			defer r.p.Close()
			r.p.Parallel(threads, r.mix)
			r.render(10, nil)
			b.ResetTimer()
			for range b.N {
				r.p.ResetRun()
				r.p.Run()
			}
		})
	}
}

// random LFOs at audio rate draw from streams of their own on several threads
func TestParallelLFO(t *testing.T) {
	build := func() (*rig, map[int]func()) {
		r := newRig(nil)
		for i := range 8 {
			l := lfo.New(false, 400, -0.5, 0.5, lfo.Rand)
			l.AddTo(r.p)
			r.mix.Channel(fmt.Sprintf("lfo %d", i), l, mixer.StripConfig{Volume: -18})
		}
		return r, nil
	}
	for range 20 {
		same(t, build, 4, 8)
	}
}

// the strips of a mixer within a patch within the patch run after that patch ticked, not before;
// the patch as a whole can be a branch
func TestParallelSubPatch(t *testing.T) {
	runtime.GOMAXPROCS(max(8, runtime.GOMAXPROCS(0)))
	render := func(branches func(sub *psalm.Psalm, songMix *mixer.Mixer) psalm.Brancher) ([]float32, int) {
		r := newRig(nil)
		defer r.p.Close()
		sub := r.p.NewSub()
		var songMix *mixer.Mixer
		sub.Within(func() {
			songMix = mixer.New(sub)
			for i := range 4 {
				track(sub, songMix, i, subtractive.NewPoly(subtractive.BassPreset(), 4), nil)
			}
			sub.Out(songMix.Master())
		})
		sub.AddTo(r.p)
		r.p.Out(sub)
		if branches != nil {
			r.p.Parallel(4, branches(sub, songMix))
		}
		out := r.render(60, nil)
		return out, r.p.ParallelJobs()
	}
	want, _ := render(nil)
	if slices.Max(want) < 0.01 {
		t.Fatal("silence")
	}
	got, jobs := render(func(_ *psalm.Psalm, songMix *mixer.Mixer) psalm.Brancher { return songMix })
	if !slices.Equal(got, want) || jobs != 0 {
		t.Fatalf("the mixer of the sub patch: %d jobs, same sound %v", jobs, slices.Equal(got, want))
	}
	got, jobs = render(func(sub *psalm.Psalm, _ *mixer.Mixer) psalm.Brancher { return psalm.Each(sub) })
	if !slices.Equal(got, want) || jobs != 1 {
		t.Fatalf("the sub patch: %d jobs, same sound %v", jobs, slices.Equal(got, want))
	}
}

// a connection into a patch within the patch, made without Do, groups the branches again
func TestParallelConnectIntoSub(t *testing.T) {
	r := newRig(nil)
	defer r.p.Close()
	host := newNoise()
	host.AddTo(r.p)
	strip := r.mix.Channel("host", host, mixer.StripConfig{})
	sub := r.p.NewSub()
	var insert *late
	sub.Within(func() {
		insert = newLate()
		insert.AddTo(sub)
		sub.Out(insert)
	})
	sub.AddTo(r.p)
	r.p.Out(sub)
	r.p.Parallel(4, psalm.Each(strip, sub))
	r.render(2, nil)
	if n := r.p.ParallelJobs(); n != 2 {
		t.Fatalf("%d jobs, want 2", n)
	}
	insert.In(host)
	r.render(1, nil)
	if n := r.p.ParallelJobs(); n != 1 {
		t.Fatalf("%d jobs after connecting, want 1", n)
	}
}

// a playlist runs its songs within it, so it stays on the audio thread
var _ psalm.AudioThreadOnly = (*playlist.Playlist)(nil)

// values sent into the master join the strips sending, not every strip the master hears
func TestParallelValueToMaster(t *testing.T) {
	r := subtractiveRig(4)
	defer r.p.Close()
	r.synths[0].ValueConnect(0, r.mix.Master(), 1)
	r.synths[1].ValueConnect(0, r.mix.Master(), 1)
	r.p.Parallel(4, r.mix)
	r.render(2, nil)
	if n := r.p.ParallelJobs(); n != 3 {
		t.Fatalf("%d jobs, want 3", n)
	}
}

// seeding the next patch leaves one that plays on several threads alone
func TestParallelSeed(t *testing.T) {
	render := func(seedNext bool) []float32 {
		r := newRig(nil)
		defer r.p.Close()
		for i := range 2 {
			n := newNoise().(*noise)
			n.after = i * 3 // the second takes its stream later
			n.AddTo(r.p)
			r.mix.Channel(fmt.Sprintf("noise %d", i), n, mixer.StripConfig{})
		}
		r.p.Parallel(2, r.mix)
		out := r.render(1, nil)
		if seedNext {
			psalm.Seed(2)
		}
		return append(out, r.render(8, nil)...)
	}
	if !slices.Equal(render(false), render(true)) {
		t.Fatal("the patch was seeded again")
	}
}

// an engine that only starts and stops
type idleEngine struct{}

func (idleEngine) GetSampleRate() float64                { return 48000 }
func (idleEngine) GetBufferSize() int                    { return 256 }
func (idleEngine) SetCallback(func(in, out [][]float32)) {}
func (idleEngine) Init() error                           { return nil }
func (idleEngine) Start() error                          { return nil }
func (idleEngine) Stop() error                           { return nil }
func (idleEngine) Close() error                          { return nil }

// Close stops the workers, also those of a Parallel still waiting for a buffer
func TestParallelClose(t *testing.T) {
	runtime.GOMAXPROCS(max(8, runtime.GOMAXPROCS(0)))
	before := runtime.NumGoroutine()
	p := psalm.New(idleEngine{})
	if err := p.AudioStart(); err != nil {
		t.Fatal(err)
	}
	p.Parallel(4, mixer.New(p))
	p.Close()
	for range 200 {
		if runtime.NumGoroutine() <= before {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("%d goroutines, %d before", runtime.NumGoroutine(), before)
}
