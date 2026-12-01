package grains

import (
	"math"
	"math/rand"
	"testing"

	"github.com/almerlucke/psalm"
)

// steps runs the model n grains and returns the gaps and the outputs
func steps(cfg Config, velocity float64, n int, seed int64) (gaps, xs, ys, zs []float64) {
	m := newModel(ModelBounce)
	m.reset(velocity)
	r := rand.New(rand.NewSource(seed))
	for range n {
		m.step(&cfg, r)
		x, y, z := m.out()
		gaps = append(gaps, m.gap())
		xs, ys, zs = append(xs, x), append(ys, y), append(zs, z)
	}
	return
}

// the impacts of a ball come closer in a geometric series, until it is at rest; then a pause, and a new throw
func TestBounceGapsAreGeometric(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelTime, cfg.ModelA = 1, 0.7
	gaps, _, ys, zs := steps(cfg, 1, 60, 1)
	if math.Abs(gaps[0]-1) > 1e-9 {
		t.Fatalf("a throw with the full energy flies for the time of the model: %v", gaps[0])
	}
	// to the last impact before the rest
	n := 0
	for n+1 < len(gaps) && gaps[n+1] < gaps[n] {
		if r := gaps[n+1] / gaps[n]; math.Abs(r-0.7) > 1e-9 && gaps[n+1] > minBounceGap {
			t.Fatalf("bounce %d: the flight went from %v to %v, not by the factor 0.7", n, gaps[n], gaps[n+1])
		}
		n++
	}
	want := int(math.Log(minBounceGap) / math.Log(0.7)) // 15 bounces
	if n < want-1 || n > want+2 {
		t.Fatalf("the ball bounced %d times, expected about %d", n, want)
	}
	// the pause is longer than the last bounces, then the next throw is a new flight
	if gaps[n+1] < 0.3 {
		t.Fatalf("after the last impact the ball rests for a while, not %v s", gaps[n+1])
	}
	if next := gaps[n+2]; next < 0.69 || next > 1.0 {
		t.Fatalf("a new throw of 0.7 to 1 of the time: %v", next)
	}
	// the outputs: y is how hard it hits (1, then less), z how far it has got (0 to 1)
	if ys[0] != 1 || !(ys[1] < ys[0] && ys[5] < ys[1]) {
		t.Fatalf("y goes from 1 down: %v", ys[:6])
	}
	if zs[0] != 0 || zs[n+1] != 1 || !(zs[3] > zs[1]) {
		t.Fatalf("z goes from 0 to 1: %v ... %v", zs[:4], zs[n+1])
	}
}

// the energy of the note is how hard the ball is thrown; the model gives the same for the same random numbers
func TestBounceEnergyAndSeed(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelTime = 1
	soft, _, _, _ := steps(cfg, 0, 3, 1)
	hard, _, _, _ := steps(cfg, 1, 3, 1)
	if math.Abs(soft[0]-0.5) > 1e-9 || math.Abs(hard[0]-1) > 1e-9 {
		t.Fatalf("a soft note is thrown at half, a hard one at the full time: %v %v", soft[0], hard[0])
	}
	a, _, _, _ := steps(cfg, 1, 80, 7)
	b, _, _, _ := steps(cfg, 1, 80, 7)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("the same seed, a different ball at %d", i)
		}
	}
}

// sideways the ball stays between the walls and slows as the bounces do; without the sideways speed it stays in the middle
func TestBounceSideways(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelTime, cfg.ModelA, cfg.ModelB = 2, 0.85, 0.6
	_, xs, _, _ := steps(cfg, 1, 120, 3)
	lo, hi := 1.0, -1.0
	for _, x := range xs {
		if x < -1 || x > 1 {
			t.Fatalf("the ball left the walls: %v", x)
		}
		lo, hi = min(lo, x), max(hi, x)
	}
	if hi-lo < 0.5 {
		t.Fatalf("a ball with a sideways speed travels: %v to %v", lo, hi)
	}
	cfg.ModelB = 0
	_, xs, _, _ = steps(cfg, 1, 30, 3)
	for _, x := range xs {
		if x != 0 {
			t.Fatalf("without a sideways speed the ball stays in the middle: %v", x)
		}
	}
}

// grainOnsets renders a note and returns the times (seconds) and the peaks of the grains, found where the sound comes after a silence
func grainOnsets(cfg Config, msg psalm.Message, seconds float64) (times, peaks []float64) {
	v := New(cfg)
	v.NoteOn(0.5, msg, psalm.CtrlTick{}, v.Config())
	sr := psalm.SampleRate()
	var x []float64
	for float64(len(x)) < seconds*sr {
		v.Synthesize()
		for _, s := range v.Output(0).Channels[0] {
			x = append(x, float64(s))
		}
	}
	silent := int(0.004 * sr)
	quiet, peak := silent, 0.0
	for i, s := range x {
		if math.Abs(s) > 0.005 {
			if quiet >= silent {
				if len(times) > 0 {
					peaks = append(peaks, peak)
				}
				times, peak = append(times, float64(i)/sr), 0
			}
			quiet = 0
			peak = max(peak, math.Abs(s))
		} else {
			quiet++
		}
	}
	return times, append(peaks, peak)
}

// the grains of a voice with a bouncing ball come at its impacts, with the model's rhythm and not the density
func TestBounceTimesTheGrains(t *testing.T) {
	cfg := base()
	cfg.Sample = sine(1000, 2)
	cfg.RootNote = 69
	cfg.GrainSize = 8
	cfg.Density = 3 // not what is heard
	cfg.Jitter = 0
	cfg.AmpEnv.AttackDuration = 1
	times, _ := grainOnsets(cfg, psalm.Message{"pitch": 69.0, "model": 1.0, "modelTime": 0.6, "modelA": 0.6, "modelB": 0.0}, 3)
	if len(times) < 8 {
		t.Fatalf("only %d grains", len(times))
	}
	var gaps []float64
	for i := 1; i < len(times); i++ {
		gaps = append(gaps, times[i]-times[i-1])
	}
	for i := 1; i < 6; i++ {
		if r := gaps[i] / gaps[i-1]; math.Abs(r-0.6) > 0.05 {
			t.Fatalf("gap %d: the ratio to the one before is %v, not 0.6 (%v)", i, r, gaps[:7])
		}
	}
	if math.Abs(gaps[0]-0.6) > 0.02 {
		t.Fatalf("the first flight is the time of the model: %v", gaps[0])
	}
	// the rhythm of the model is off: the density says when the next grain comes
	times, _ = grainOnsets(cfg, psalm.Message{"pitch": 69.0, "model": 1.0, "modelRhythm": 0.0}, 3)
	if len(times) > 10 {
		t.Fatalf("a density of 3 gives about 9 grains in 3 s, not %d", len(times))
	}
}

// the outputs of the model are sources of the modulation matrix: how hard the ball hits (y, 1 down to 0) turns the level of the grains up
func TestBounceModulates(t *testing.T) {
	cfg := base()
	cfg.Sample = sine(1000, 2)
	cfg.RootNote = 69
	cfg.GrainSize = 8
	cfg.Jitter = 0
	cfg.AmpEnv.AttackDuration = 1
	msg := psalm.Message{"pitch": 69.0, "model": 1.0, "modelTime": 0.6, "modelA": 0.6, "modelB": 0.0,
		"mod1Source": float64(ModModelY), "mod1Dest": float64(ModAmp), "mod1Amount": -0.9}
	_, peaks := grainOnsets(cfg, msg, 3)
	if len(peaks) < 8 || !(peaks[6] > 2*peaks[1]) {
		t.Fatalf("the softer the impact, the louder the grain: %v", peaks)
	}
}

// modelRun steps a model of any kind n grains
func modelRun(kind int, cfg Config, energy float64, n int) (gaps, xs, ys, zs []float64) {
	m := newModel(kind)
	m.reset(energy)
	r := rand.New(rand.NewSource(1))
	for range n {
		m.step(&cfg, r)
		x, y, z := m.out()
		gaps, xs, ys, zs = append(gaps, m.gap()), append(xs, x), append(ys, y), append(zs, z)
	}
	return
}

func span(v []float64) float64 {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, x := range v {
		lo, hi = min(lo, x), max(hi, x)
	}
	return hi - lo
}

// every attractor, at every setting, stays in its range, with outputs in range and a time to the next grain that makes sense
func TestAttractorsStayBounded(t *testing.T) {
	for kind := ModelLorenz; kind <= ModelHalvorsen; kind++ {
		for _, a := range []float64{0, 0.5, 1} {
			for _, b := range []float64{0, 1} {
				for _, e := range []float64{0, 1} {
					cfg := DefaultConfig()
					cfg.ModelA, cfg.ModelB, cfg.ModelTime = a, b, 2
					gaps, xs, ys, zs := modelRun(kind, cfg, e, 800)
					laps := 0.02 + 0.3*b
					for i := range gaps {
						if math.IsNaN(xs[i]+ys[i]+zs[i]) || xs[i] < -1 || xs[i] > 1 || ys[i] < 0 || ys[i] > 1 || zs[i] < 0 || zs[i] > 1 {
							t.Fatalf("%s a=%v b=%v e=%v step %d: outputs %v %v %v", ModelNames[kind], a, b, e, i, xs[i], ys[i], zs[i])
						}
						if gaps[i] < laps*2*0.29 || gaps[i] > laps*2*1.71 {
							t.Fatalf("%s a=%v b=%v step %d: a gap of %v s for laps of %v", ModelNames[kind], a, b, i, gaps[i], laps)
						}
					}
				}
			}
		}
	}
}

// at a chaotic setting every attractor goes about: every output moves through a good part of its range
func TestAttractorsMove(t *testing.T) {
	for kind := ModelLorenz; kind <= ModelHalvorsen; kind++ {
		cfg := DefaultConfig()
		cfg.ModelA, cfg.ModelB = 0.8, 0.3
		_, xs, ys, zs := modelRun(kind, cfg, 1, 1500)
		if span(xs) < 0.7 || span(ys) < 0.3 || span(zs) < 0.3 {
			t.Fatalf("%s hardly moves: ranges %v %v %v", ModelNames[kind], span(xs), span(ys), span(zs))
		}
		// the time to the next grain follows the speed: over a long run the shortest is a good deal shorter than the longest
		gaps, _, _, _ := modelRun(kind, cfg, 1, 1500)
		lo, hi := math.Inf(1), 0.0
		for _, g := range gaps[100:] {
			lo, hi = min(lo, g), max(hi, g)
		}
		if hi/lo < 2.5 {
			t.Fatalf("%s: the gaps are %v to %v, not following the speed", ModelNames[kind], lo, hi)
		}
	}
}

// the setting of the Lorenz system: low it settles in a point (a steady line), high it is the butterfly
func TestLorenzSettingSettles(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelA = 0
	_, xs, _, _ := modelRun(ModelLorenz, cfg, 1, 1500)
	settled := span(xs[500:])
	cfg.ModelA = 1
	_, xs, _, _ = modelRun(ModelLorenz, cfg, 1, 1500)
	wild := span(xs[500:])
	if settled > 0.1 || wild < 1.4 {
		t.Fatalf("a rho of 10 settles in a point and 40 is chaotic: ranges %v and %v", settled, wild)
	}
}

// every note is its own orbit: the same energy, the same path, another energy, another one
func TestAttractorsAreDeterministic(t *testing.T) {
	for kind := ModelLorenz; kind <= ModelHalvorsen; kind++ {
		cfg := DefaultConfig()
		_, a, _, _ := modelRun(kind, cfg, 0.5, 300)
		_, b, _, _ := modelRun(kind, cfg, 0.5, 300)
		_, c, _, _ := modelRun(kind, cfg, 1, 300)
		same, differ := true, false
		for i := range a {
			same = same && a[i] == b[i]
			differ = differ || math.Abs(a[i]-c[i]) > 0.1
		}
		if !same {
			t.Fatalf("%s: the same note, another path", ModelNames[kind])
		}
		if !differ {
			t.Fatalf("%s: another energy, the same path", ModelNames[kind])
		}
	}
}

// the grains of a voice with an attractor come at the speed it goes: a few a second, not evenly
func TestAttractorTimesTheGrains(t *testing.T) {
	cfg := base()
	cfg.Sample = sine(1000, 2)
	cfg.RootNote = 69
	cfg.GrainSize = 6
	cfg.Jitter = 0
	cfg.AmpEnv.AttackDuration = 1
	times, _ := grainOnsets(cfg, psalm.Message{"pitch": 69.0, "model": float64(ModelLorenz), "modelTime": 1.0, "modelA": 0.8, "modelB": 0.3}, 4)
	if len(times) < 20 || len(times) > 60 {
		t.Fatalf("a lap a second, 0.11 of a lap between the grains: about 36 grains in 4 s, not %d", len(times))
	}
	lo, hi := math.Inf(1), 0.0
	for i := 1; i < len(times); i++ {
		g := times[i] - times[i-1]
		lo, hi = min(lo, g), max(hi, g)
	}
	if hi/lo < 1.2 {
		t.Fatalf("the gaps follow the speed of the path, they are not even: %v to %v", lo, hi)
	}
}

// the voices of a chord are the same ball without a spread, and each its own with it
func TestModelSpreadMakesAFlock(t *testing.T) {
	cfg := base()
	cfg.Sample = sine(1000, 2)
	cfg.RootNote = 69
	cfg.GrainSize = 6
	cfg.Jitter = 0
	cfg.AmpEnv.AttackDuration = 1
	first := func(spread float64) []float64 {
		var gaps []float64
		for range 6 {
			times, _ := grainOnsets(cfg, psalm.Message{"pitch": 69.0, "model": 1.0, "modelTime": 0.6, "modelA": 0.6, "modelB": 0.0, "modelSpread": spread}, 1.5)
			if len(times) < 3 {
				t.Fatalf("only %d grains", len(times))
			}
			gaps = append(gaps, times[2]-times[1]) // the second flight (the first grain of the note is under the attack)
		}
		return gaps
	}
	same, flock := first(0), first(0.9)
	if span(same) > 0.005 {
		t.Fatalf("without a spread every ball is the same: %v", same)
	}
	if span(flock) < 0.03 {
		t.Fatalf("with a spread every ball is its own: %v", flock)
	}
}

// the floor ends the roll of a ball before it is a buzz: no grain comes sooner after another than that
func TestBounceFloor(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelTime, cfg.ModelA = 1, 0.7
	gaps, _, _, _ := modelRun(ModelBounce, cfg, 1, 80)
	n1 := 0
	for _, g := range gaps[:40] {
		if g < 0.05 {
			n1++
		}
	}
	cfg.ModelFloor = 0.08
	gaps, _, _, _ = modelRun(ModelBounce, cfg, 1, 80)
	for i, g := range gaps {
		if g < 0.08-1e-9 {
			t.Fatalf("gap %d is %v s, under the floor of 0.08", i, g)
		}
	}
	if n1 < 5 {
		t.Fatalf("without a floor the roll runs into a buzz: %d gaps under 50 ms", n1)
	}
}

// a glide: every grain begins above its pitch (a bubble below it, when negative) and settles on it in the first third of its length
func TestGlide(t *testing.T) {
	cfg := base()
	cfg.RootNote = 69
	cfg.GrainSize = 300
	cfg.Density = 1
	cfg.Jitter = 0
	cfg.AmpEnv.AttackDuration = 1
	freq := func(glide float64) (early, late float64) {
		v := New(cfg)
		v.NoteOn(0.5, psalm.Message{"pitch": 69.0, "glide": glide}, psalm.CtrlTick{}, v.Config())
		var x []float64
		for len(x) < int(0.3*psalm.SampleRate()) {
			v.Synthesize()
			for _, s := range v.Output(0).Channels[0] {
				x = append(x, float64(s))
			}
		}
		rate := func(a, b float64) float64 {
			lo, hi, n := int(a*psalm.SampleRate()), int(b*psalm.SampleRate()), 0
			for i := lo + 1; i < hi; i++ {
				if x[i-1] < 0 && x[i] >= 0 {
					n++
				}
			}
			return float64(n) / (b - a)
		}
		return rate(0.008, 0.035), rate(0.19, 0.27)
	}
	early, late := freq(12)
	if late < 400 || late > 480 || early < 600 {
		t.Fatalf("a glide of an octave down: %v Hz at the start, %v Hz after", early, late)
	}
	early, late = freq(-12)
	if late < 400 || late > 480 || early > 330 {
		t.Fatalf("a glide of an octave up from below: %v Hz at the start, %v Hz after", early, late)
	}
	early, late = freq(0)
	if math.Abs(early-late) > 40 || late < 400 {
		t.Fatalf("without a glide the pitch is the same: %v %v", early, late)
	}
}
