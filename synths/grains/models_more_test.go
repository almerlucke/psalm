package grains

import (
	"math"
	"math/rand"
	"sort"
	"testing"

	"github.com/almerlucke/psalm"
)

// every model, at every setting, keeps its outputs in range and its time to the next grain sensible
func TestEveryModelStaysInRange(t *testing.T) {
	for kind := ModelBounce; kind < numModels; kind++ {
		for _, a := range []float64{0, 0.5, 1} {
			for _, b := range []float64{0, 0.5, 1} {
				for _, e := range []float64{0, 1} {
					cfg := DefaultConfig()
					cfg.ModelA, cfg.ModelB, cfg.ModelTime = a, b, 1.5
					gaps, xs, ys, zs := modelRun(kind, cfg, e, 600)
					for i := range gaps {
						if math.IsNaN(xs[i]+ys[i]+zs[i]+gaps[i]) || xs[i] < -1 || xs[i] > 1 || ys[i] < 0 || ys[i] > 1 || zs[i] < 0 || zs[i] > 1 {
							t.Fatalf("%s a=%v b=%v e=%v step %d: outputs %v %v %v", ModelNames[kind], a, b, e, i, xs[i], ys[i], zs[i])
						}
						if gaps[i] <= 0 || gaps[i] > 60 {
							t.Fatalf("%s a=%v b=%v e=%v step %d: a gap of %v s", ModelNames[kind], a, b, e, i, gaps[i])
						}
					}
				}
			}
		}
	}
}

// the models go about (at a lively setting) and are the same again for the same note and the same random numbers
func TestEveryModelMovesAndRepeats(t *testing.T) {
	for kind := ModelBounce; kind < numModels; kind++ {
		cfg := DefaultConfig()
		cfg.ModelA, cfg.ModelB = 0.8, 0.3
		if kind == ModelLogistic {
			cfg.ModelA = 0.95 // the chaos of the map
		}
		_, xs, ys, zs := modelRun(kind, cfg, 1, 800)
		if span(xs) < 0.15 && span(ys) < 0.1 && span(zs) < 0.1 {
			t.Fatalf("%s hardly moves: ranges %v %v %v", ModelNames[kind], span(xs), span(ys), span(zs))
		}
		// and it is still moving at the end of a long run (a system that has fallen into a point, or a state that has stopped, is not a driver)
		for _, a := range []float64{0.2, 0.5, 0.8} {
			cfg.ModelA = a
			if kind == ModelPendulum {
				a = 1 // the pendulum runs down below the top of the setting: it is friction
				cfg.ModelA = a
			}
			if kind == ModelLogistic {
				a = 0.8 + 0.2*a // the chaotic part of the map only
				cfg.ModelA = a
			}
			_, xl, yl, zl := modelRun(kind, cfg, 0.7, 2400)
			if span(xl[1600:])+span(yl[1600:])+span(zl[1600:]) < 0.1 {
				t.Errorf("%s at %v: it has stopped moving (ranges %v %v %v at the end)", ModelNames[kind], a, span(xl[1600:]), span(yl[1600:]), span(zl[1600:]))
			}
		}
		cfg.ModelA = 0.8
		g1, x1, _, _ := modelRun(kind, cfg, 0.4, 300)
		g2, x2, _, _ := modelRun(kind, cfg, 0.4, 300)
		for i := range x1 {
			if x1[i] != x2[i] || g1[i] != g2[i] {
				t.Fatalf("%s: the same note, another path at %d", ModelNames[kind], i)
			}
		}
	}
}

// the double pendulum without friction keeps its energy; with friction it loses it
func TestPendulumEnergy(t *testing.T) {
	energy := func(s []float64) float64 {
		const g = 9.81
		return s[2]*s[2] + 0.5*s[3]*s[3] + s[2]*s[3]*math.Cos(s[0]-s[1]) - g*(2*math.Cos(s[0])+math.Cos(s[1]))
	}
	for _, a := range []float64{1, 0} {
		cfg := DefaultConfig()
		cfg.ModelA, cfg.ModelB = a, 0.3
		m := &flow{sys: &systems[ModelPendulum-firstSystem]}
		m.reset(0.3)
		m.step(&cfg, rand.New(rand.NewSource(1)))
		e0 := energy(m.s)
		for range 300 {
			m.step(&cfg, rand.New(rand.NewSource(1)))
		}
		e1 := energy(m.s)
		if a == 1 && math.Abs(e1-e0) > 0.002*math.Abs(e0) {
			t.Fatalf("without friction the energy goes from %v to %v", e0, e1)
		}
		if a == 0 && !(e1 < e0-0.3 && e1 > -3*9.81-1e-6) { // it falls, towards the one at rest
			t.Fatalf("with friction the energy goes from %v to %v: it should fall", e0, e1)
		}
	}
}

// the prey and the predators have a quantity that stays: the logarithm of both, taken so that the loop is closed
func TestLotkaConserves(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelA, cfg.ModelB = 0.5, 0.3
	m := &flow{sys: &systems[ModelLotka-firstSystem]}
	m.reset(0.7)
	m.step(&cfg, rand.New(rand.NewSource(1)))
	a := systems[ModelLotka-firstSystem].chaos(0.5)
	h := func() float64 { return m.s[0] - math.Log(m.s[0]) + m.s[1] - a*math.Log(m.s[1]) }
	h0 := h()
	for range 400 {
		m.step(&cfg, rand.New(rand.NewSource(1)))
	}
	if math.Abs(h()-h0) > 0.01 {
		t.Fatalf("the loop of the prey and the predators drifts: %v to %v", h0, h())
	}
}

// the oscillators fall into step with a strong pull, not with a weak one
func TestKuramotoSynchronizes(t *testing.T) {
	order := func(a float64) float64 {
		cfg := DefaultConfig()
		cfg.ModelA, cfg.ModelB = a, 0.3
		m := &flow{sys: &systems[ModelKuramoto-firstSystem]}
		m.reset(0.5)
		sum := 0.0
		for i := range 400 {
			m.step(&cfg, rand.New(rand.NewSource(1)))
			if i >= 200 {
				sum += m.raw()[1]
			}
		}
		return sum / 200
	}
	weak, strong := order(0), order(1)
	if weak > 0.6 || strong < 0.85 {
		t.Fatalf("without a pull the oscillators are not in step (%v) and with one they are (%v)", weak, strong)
	}
}

// three bodies in the bowl stay in it, on the figure eight or off it
func TestThreeBodyStays(t *testing.T) {
	for _, a := range []float64{0, 1} {
		cfg := DefaultConfig()
		cfg.ModelA = a
		m := &flow{sys: &systems[ModelThreeBody-firstSystem]}
		m.reset(0.4)
		for range 400 {
			m.step(&cfg, rand.New(rand.NewSource(1)))
			for _, v := range m.s[:6] {
				if math.Abs(v) > 15 {
					t.Fatalf("a body left the bowl: %v", v)
				}
			}
		}
	}
}

// the hits of the balls keep the energy of the balls, and the balls the box
func TestBilliards(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelA, cfg.ModelB, cfg.ModelTime = 0.6, 0.5, 1
	b := &billiards{}
	b.reset(0.6)
	r := rand.New(rand.NewSource(3))
	b.step(&cfg, r)
	kinetic := func() float64 {
		e := 0.0
		for i := range b.vx {
			e += b.vx[i]*b.vx[i] + b.vy[i]*b.vy[i]
		}
		return e
	}
	e0, hits := kinetic(), map[int]int{}
	for range 800 {
		b.step(&cfg, r)
		hits[b.kind]++
		if math.Abs(kinetic()-e0) > 1e-9*e0 {
			t.Fatalf("the balls lose energy at a hit: %v to %v", e0, kinetic())
		}
		for i := range b.px {
			if b.px[i] < b.rad-1e-6 || b.px[i] > 1-b.rad+1e-6 || b.py[i] < b.rad-1e-6 || b.py[i] > 1-b.rad+1e-6 {
				t.Fatalf("a ball is out of the box: %v %v", b.px[i], b.py[i])
			}
		}
	}
	if len(b.px) != 2+int(math.Round(6*0.6)) || hits[0] < 100 || hits[1] < 10 {
		t.Fatalf("%d balls, %d hits of walls and %d hits of balls", len(b.px), hits[0], hits[1])
	}
}

// the events that make events come in bursts (and not when none is made)
func TestHawkesBursts(t *testing.T) {
	stats := func(a float64) (mean, cv float64) {
		cfg := DefaultConfig()
		cfg.ModelA, cfg.ModelTime = a, 1
		gaps, _, _, _ := modelRun(ModelHawkes, cfg, 0.5, 4000)
		var sum, sq float64
		for _, g := range gaps {
			sum, sq = sum+g, sq+g*g
		}
		mean = sum / float64(len(gaps))
		return mean, math.Sqrt(sq/float64(len(gaps))-mean*mean) / mean
	}
	mean0, cv0 := stats(0)
	mean9, cv9 := stats(1)
	if math.Abs(cv0-1) > 0.15 || math.Abs(mean0-1) > 0.15 {
		t.Fatalf("with no events made it is a Poisson process, mean gap 1 and a spread of 1: %v %v", mean0, cv0)
	}
	if cv9 < 1.5 || mean9 > 0.4 {
		t.Fatalf("with events that make events the gaps are in bursts (spread %v) and the mean is shorter (%v)", cv9, mean9)
	}
}

// the heavier the tail, the more steps are many times the least
func TestLevyTail(t *testing.T) {
	far := func(a float64) float64 {
		cfg := DefaultConfig()
		cfg.ModelA, cfg.ModelB = a, 0.3
		_, _, _, zs := modelRun(ModelLevy, cfg, 0.5, 3000)
		minStep := 0.03 + 0.2*0.3
		n := 0
		for _, z := range zs[1:] {
			if z > 5*minStep {
				n++
			}
		}
		return float64(n) / float64(len(zs)-1)
	}
	light, heavy := far(0), far(1)
	if light > 0.03 || heavy < 0.1 {
		t.Fatalf("steps of 5 times the least: %v of them at the light tail and %v at the heavy", light, heavy)
	}
}

// rule 30 from a single cell: its first rows are the ones of the rule
func TestAutomatonRule30(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelA = 1 // the last rule: 30
	c := &automaton{}
	c.reset(0)
	r := rand.New(rand.NewSource(1))
	c.step(&cfg, r)
	mid := automatonWidth / 2
	for i, on := range c.row {
		if on != (i == mid) {
			t.Fatalf("the first row is a single cell: %v", c.row)
		}
	}
	c.step(&cfg, r)
	for i := range c.row {
		if c.row[i] != (i >= mid-1 && i <= mid+1) {
			t.Fatalf("rule 30 turns one cell into three: %v", c.row)
		}
	}
	c.step(&cfg, r)
	// the third row of rule 30 from one cell is 11001
	third := []bool{true, true, false, false, true}
	for i, w := range third {
		if c.row[mid-2+i] != w {
			t.Fatalf("the third row of rule 30 is 11001: %v", c.row)
		}
	}
	// a rule that mixes order and chaos does not stand still or die
	cfg.ModelA = 0.4 // 110
	rows := map[[automatonWidth]bool]bool{}
	c.reset(0.3)
	for range 200 {
		c.step(&cfg, r)
		rows[c.row] = true
	}
	if len(rows) < 30 {
		t.Fatalf("rule 110 gave only %d different rows in 200", len(rows))
	}
}

// the rules of life: a blinker turns, a block stays
func TestLifeRules(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelA = 0.5
	l := &life{}
	l.reset(0)
	l.started = true
	for _, i := range []int{3*8 + 2, 3*8 + 3, 3*8 + 4} { // a blinker, three in a row
		l.cells[i] = true
	}
	l.step(&cfg, rand.New(rand.NewSource(1)))
	for _, i := range []int{2*8 + 3, 3*8 + 3, 4*8 + 3} {
		if !l.cells[i] {
			t.Fatalf("the blinker did not turn: %v", l.cells)
		}
	}
	if n, _ := l.pop(); n != 3 {
		t.Fatalf("the blinker has %d cells", n)
	}
}

// the logistic map: a point, then two values, then four, then chaos
func TestLogisticDoubles(t *testing.T) {
	distinct := func(r float64) int {
		cfg := DefaultConfig()
		cfg.ModelA = (r - 2.9) / 1.1
		_, _, ys, _ := modelRun(ModelLogistic, cfg, 0.5, 80)
		seen := map[int]bool{}
		for _, y := range ys[40:] {
			seen[int(math.Round(y*1e4))] = true
		}
		return len(seen)
	}
	if n := distinct(2.9); n != 1 {
		t.Fatalf("r 2.9: a fixed point, %d values", n)
	}
	if n := distinct(3.2); n != 2 {
		t.Fatalf("r 3.2: two values, %d", n)
	}
	if n := distinct(3.5); n != 4 {
		t.Fatalf("r 3.5: four values, %d", n)
	}
	if n := distinct(3.9); n < 20 {
		t.Fatalf("r 3.9: chaos, %d values", n)
	}
}

// the circle map: a steady beat without a push, and a beat that repeats with a strong one
func TestCircleLocks(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ModelB, cfg.ModelA = 0.5, 0
	gaps, _, _, _ := modelRun(ModelCircle, cfg, 0.2, 60)
	for _, g := range gaps[10:] {
		if math.Abs(g-gaps[10]) > 1e-9 {
			t.Fatalf("without a push the steps are the same: %v %v", g, gaps[10])
		}
	}
	cfg.ModelA = 0.5 // a push of 0.8, in the tongue of one to two
	gaps, _, _, _ = modelRun(ModelCircle, cfg, 0.2, 120)
	for i := 60; i < 100; i++ {
		if math.Abs(gaps[i]-gaps[i+2]) > 1e-6 {
			t.Fatalf("with a strong push the beat repeats after two: %v %v", gaps[i], gaps[i+2])
		}
	}
}

// modulated is a voice with one slot of the matrix, and what the slot says to the destination for every grain
func modulated(src, dest int, rate float64, grains int, each func(i int, v *Voice)) *Voice {
	cfg := base()
	cfg.Mods[0] = Mod{Source: src, Dest: dest, Amount: 1, Rate: rate}
	v := New(cfg)
	for i := range grains {
		v.stepMods()
		each(i, v)
	}
	return v
}

// the golden source: numbers that never come twice and fill the range as evenly as they can (the biggest gap between 100 of them is small)
func TestGoldenScatter(t *testing.T) {
	var vals []float64
	modulated(ModGolden, ModPosition, 1, 100, func(_ int, v *Voice) { vals = append(vals, v.modValue(ModPosition)) })
	sort.Float64s(vals)
	biggest := 0.0
	for i := 1; i < len(vals); i++ {
		biggest = max(biggest, vals[i]-vals[i-1])
		if vals[i] == vals[i-1] {
			t.Fatalf("a number twice: %v", vals[i])
		}
	}
	if vals[0] < -1 || vals[len(vals)-1] > 1 || biggest > 0.045 {
		t.Fatalf("from %v to %v with a gap of %v (chance leaves gaps of 0.09)", vals[0], vals[len(vals)-1], biggest)
	}
}

// the noise source: smooth (no jumps) and going about the range
func TestSmoothNoise(t *testing.T) {
	lo, hi, step := 1.0, -1.0, 0.0
	prev := valueNoise(0, 7)
	for x := 0.01; x < 60; x += 0.01 {
		n := valueNoise(x, 7)
		lo, hi, step = min(lo, n), max(hi, n), max(step, math.Abs(n-prev))
		prev = n
	}
	if step > 0.04 {
		t.Fatalf("it jumps by %v in 0.01", step)
	}
	if lo > -0.6 || hi < 0.6 {
		t.Fatalf("it stays between %v and %v", lo, hi)
	}
	if valueNoise(3.3, 7) != valueNoise(3.3, 7) || valueNoise(3.3, 7) == valueNoise(3.3, 8) {
		t.Fatalf("the same seed is the same noise, and another seed another noise")
	}
	// as a source of a voice: the numbers go from -1 to 1 and are not all the same
	var vals []float64
	modulated(ModNoise, ModPan, 2, 300, func(_ int, v *Voice) { vals = append(vals, v.modValue(ModPan)); v.age += 0.05 })
	if span(vals) < 0.5 {
		t.Fatalf("the noise of the voice moves by %v", span(vals))
	}
}

// the follower: the level and the brightness of the sound of a grain buffer, as sources of the matrix
func TestFollowsABuffer(t *testing.T) {
	r := NewRecorder(1)
	r.SetName("followed")
	defer recorders.Delete("followed")
	fill := func(freq, amp float64) {
		for i := range r.ring {
			r.ring[i] = amp * math.Sin(2*math.Pi*freq*float64(i)/psalm.SampleRate())
		}
		r.count, r.head = len(r.ring), 0
	}
	measure := func(src int) float64 {
		cfg := base()
		cfg.Follow = "followed"
		cfg.Mods[0] = Mod{Source: src, Dest: ModAmp, Amount: 1, Rate: 1}
		v := New(cfg)
		v.stepMods()
		return v.modValue(ModAmp)
	}
	fill(1000, 0.3)
	loud, bright := measure(ModFollowLevel), measure(ModFollowBright)
	fill(1000, 0.003)
	soft := measure(ModFollowLevel)
	fill(200, 0.3)
	dark := measure(ModFollowBright)
	if loud < 0.7 || loud > 0.85 || soft > 0.4 || !(loud > soft+0.3) {
		t.Fatalf("a sine of 0.3 is at %v and one of 0.003 at %v", loud, soft)
	}
	if bright < 0.58 || bright > 0.75 || dark > 0.25 || !(bright > dark+0.3) {
		t.Fatalf("a sine of 1000 Hz is bright by %v and one of 200 Hz by %v", bright, dark)
	}
	// a buffer that is not there says nothing
	cfg := base()
	cfg.Follow = "nowhere"
	cfg.Mods[0] = Mod{Source: ModFollowLevel, Dest: ModAmp, Amount: 1, Rate: 1}
	v := New(cfg)
	v.stepMods()
	if v.modValue(ModAmp) != 0 {
		t.Fatalf("a buffer that is not there is heard: %v", v.modValue(ModAmp))
	}
}
