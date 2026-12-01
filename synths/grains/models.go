package grains

import "math"

// ---- models: a system that moves from grain to grain (a ball that bounces, an attractor) and says when the next grain comes and
// what the grain is like

// the models a voice can have (Config.Model)
const (
	ModelOff    = iota
	ModelBounce // a ball that is thrown and bounces to a rest: the grains come at its impacts, faster and faster

	// the attractors: systems that move on in a loop that never repeats (see attractors)
	ModelLorenz
	ModelRossler
	ModelThomas
	ModelAizawa
	ModelHalvorsen
	numModels
)

// ModelNames are the names of the models, in the order of Config.Model
var ModelNames = []string{"off", "bounce", "lorenz", "rossler", "thomas", "aizawa", "halvorsen"}

// rng is the part of a random number generator a model needs
type rng interface{ Float64() float64 }

// A model is a system with a state that moves on once for every grain that starts. After step its outputs are those of the grain that
// starts now, and gap is the time from this grain to the next one. A note makes a new model (a new throw, a new orbit), so it
// begins again with every note: the velocity of the note is the energy it begins with. The outputs go to the modulation matrix
// as the sources "model x", "model y" and "model z", and the time between the grains can come from the model too (Config.ModelRhythm)
type model interface {
	// reset starts the system over, with this energy (0 to 1)
	reset(energy float64)
	// vary makes this model a little different from the others of the voices that play together: its time scale is multiplied by
	// time and the setting of its equations moved by set (0 for both is none)
	vary(time, set float64)
	// step moves the system on to the next grain
	step(cfg *Config, r rng)
	// out is x (-1 to 1), y and z (0 to 1) of the grain that starts now
	out() (x, y, z float64)
	// gap is the time in seconds from this grain to the next
	gap() float64
}

func newModel(kind int) model {
	switch {
	case kind == ModelBounce:
		return &bounce{}
	case kind >= ModelLorenz && kind < numModels:
		return &flow{att: &attractors[kind-ModelLorenz]}
	}
	return nil
}

// ---- the bouncing ball

// minBounceGap is the time between impacts at which the ball is at rest: the impacts have run together
const minBounceGap = 0.004

// bounce is a ball that is thrown up and falls back and bounces: the time between its impacts is that of its flight, and every bounce
// is lower and shorter than the one before by a fixed fraction (Config.ModelA, how much of its speed it keeps). The impacts get
// closer in a geometric series (a ratchet that speeds up to a buzz) until the ball is at rest; it waits a moment and is thrown again,
// a little different. Sideways it goes at a speed of its own (Config.ModelB) between two walls.
//
//	x  where the ball is between the walls (-1 to 1), it slows down as the bounces do
//	y  how fast it hits: 1 at the first impact of a throw, less with every bounce, towards 0
//	z  how far the throw has got: 0 at the beginning, 1 when the ball comes to rest
type bounce struct {
	tmul, aadd float64 // another model than the others: the time scale and the keeping of speed
	first      float64 // the energy of the first throw (the velocity of the note)
	started    bool
	restart    bool // the ball is at rest: the next grain is a new throw
	flight     float64
	k          int
	x, dir     float64 // between 0 and 1
	prev       float64 // the gap before this grain
	ox, oy, oz float64
	g          float64
}

func (b *bounce) reset(energy float64) {
	*b = bounce{first: 0.5 + 0.5*max(0, min(energy, 1)), x: 0.5, dir: 1, tmul: 1}
}

func (b *bounce) vary(time, set float64) { b.tmul, b.aadd = time, set }

func (b *bounce) step(cfg *Config, r rng) {
	t := max(0.02, cfg.ModelTime*b.tmul)
	e := max(0.2, min(cfg.ModelA+b.aadd, 0.99))
	if !b.started || b.restart {
		energy := 0.7 + 0.3*r.Float64()
		if !b.started {
			energy = b.first
		}
		b.started, b.restart = true, false
		b.flight, b.k = t*energy, 0
		if r.Float64() < 0.5 {
			b.dir = -b.dir // thrown to the other side
		}
	} else {
		b.flight *= e
		b.k++
	}
	// sideways: the ball has gone on during the flight before this impact, and turns back at the walls
	b.x += b.dir * b.prev * 2 * max(0, min(cfg.ModelB, 1))
	for b.x < 0 || b.x > 1 {
		if b.x < 0 {
			b.x, b.dir = -b.x, 1
		} else {
			b.x, b.dir = 2-b.x, -1
		}
	}
	b.ox = 2*b.x - 1
	b.oy = max(0, min(b.flight/t, 1))
	total := math.Log(minBounceGap/t) / math.Log(e) // the number of bounces to a rest
	b.oz = max(0, min(float64(b.k)/max(1, total), 1))
	b.g = b.flight
	if b.flight*e < minBounceGap {
		// the last impact of this throw: a pause, and then it is thrown again
		b.g = t * (0.4 + 0.4*r.Float64())
		b.restart = true
		b.oz = 1
	}
	b.prev = b.g
}

func (b *bounce) out() (x, y, z float64) { return b.ox, b.oy, b.oz }
func (b *bounce) gap() float64           { return b.g }

// ---- the model of a voice

// stepModel moves the model of the voice on to the grain that starts (made new, with the energy of the note, when the voice has none)
func (v *Voice) stepModel() {
	cfg := &v.cfg
	if cfg.Model <= ModelOff || cfg.Model >= numModels {
		v.mdl = nil
		return
	}
	if v.mdl == nil || v.mdlKind != cfg.Model {
		v.mdl, v.mdlKind = newModel(cfg.Model), cfg.Model
		energy := v.velocity
		if sp := cfg.ModelSpread; sp > 0 {
			// the voices of a chord are not the same ball: the time scale (up to a third more or less), the setting (up to 0.1) and the start are
			// a little different for each of them
			r := v.Rand()
			energy = max(0, min(energy+sp*(r.Float64()-0.5), 1))
			v.mdl.reset(energy)
			v.mdl.vary(1+sp*(r.Float64()-0.5)*0.66, sp*(r.Float64()-0.5)*0.2)
		} else {
			v.mdl.reset(energy)
		}
	}
	v.mdl.step(cfg, v.Rand())
}

// modelOut is the outputs of the model of the voice (all 0 when it has none)
func (v *Voice) modelOut() (x, y, z float64) {
	if v.mdl == nil {
		return 0, 0, 0
	}
	return v.mdl.out()
}

// ---- the attractors

// An attractor is a system of three equations that moves on in a loop that never repeats and never leaves a region (a chaotic flow).
// The grains sample its path: where it is gives the outputs, how fast it goes gives the time to the next grain
type attractor struct {
	name string
	// lap is the time (of the equations) of one turn about it, about: the time scale of the model (Config.ModelTime is the seconds of a lap)
	lap float64
	// start is where it begins, and move how far the energy of the note moves it (the start of a note is its own orbit)
	start, move [3]float64
	// floor is the least range (of the equations) of each axis the outputs are made from: a system that settles (a low chaos setting) stays a quiet line,
	// it is not blown up to the size of the whole
	floor [3]float64
	// chaos is the setting of the equations for a knob from 0 to 1 (Config.ModelA)
	chaos func(a float64) float64
	// f is the derivative at s for the setting p
	f func(s *[3]float64, p float64, d *[3]float64)
}

// the attractors of the models, in the order of ModelLorenz
var attractors = []attractor{
	{
		name: "lorenz", lap: 1, start: [3]float64{1, 1, 1}, move: [3]float64{0.5, 0.3, 0.8}, floor: [3]float64{15, 21, 20},
		chaos: func(a float64) float64 { return 10 + 30*a }, // rho: 10 settles in a point, 24.7 begins to be chaotic, 28 is the butterfly
		f: func(s *[3]float64, rho float64, d *[3]float64) {
			d[0] = 10 * (s[1] - s[0])
			d[1] = s[0]*(rho-s[2]) - s[1]
			d[2] = s[0]*s[1] - 8.0/3.0*s[2]
		},
	},
	{
		name: "rossler", lap: 6, start: [3]float64{1, 1, 1}, move: [3]float64{0.3, 0.3, 0.3}, floor: [3]float64{12, 14, 20},
		chaos: func(a float64) float64 { return 3 + 9*a }, // c: 4 turns in a simple loop, 5.7 is chaotic, higher sends it spiking up
		f: func(s *[3]float64, c float64, d *[3]float64) {
			d[0] = -s[1] - s[2]
			d[1] = s[0] + 0.2*s[1]
			d[2] = 0.2 + s[2]*(s[0]-c)
		},
	},
	{
		name: "thomas", lap: 15, start: [3]float64{0.1, 0, 0}, move: [3]float64{0.2, 0.1, 0.1}, floor: [3]float64{3.5, 3.5, 3.5},
		chaos: func(a float64) float64 { return 0.32 - 0.22*a }, // b, the friction: 0.32 settles, 0.208 is the edge of chaos, lower wanders further
		f: func(s *[3]float64, b float64, d *[3]float64) {
			d[0] = math.Sin(s[1]) - b*s[0]
			d[1] = math.Sin(s[2]) - b*s[1]
			d[2] = math.Sin(s[0]) - b*s[2]
		},
	},
	{
		name: "aizawa", lap: 1.8, start: [3]float64{0.1, 0, 0}, move: [3]float64{0.1, 0.1, 0.1}, floor: [3]float64{1, 1, 0.8},
		chaos: func(a float64) float64 { return 0.7 + 0.3*a }, // a: a sphere with a tube through its middle
		f: func(s *[3]float64, a float64, d *[3]float64) {
			x, y, z := s[0], s[1], s[2]
			d[0] = (z-0.7)*x - 3.5*y
			d[1] = 3.5*x + (z-0.7)*y
			d[2] = 0.6 + a*z - z*z*z/3 - (x*x+y*y)*(1+0.25*z) + 0.1*z*x*x*x
		},
	},
	{
		name: "halvorsen", lap: 1.7, start: [3]float64{-1.48, -1.51, 2.04}, move: [3]float64{0.1, 0.1, 0.1}, floor: [3]float64{6.5, 6.5, 6.5},
		chaos: func(a float64) float64 { return 1.75 - 0.4*a }, // a: the three arms of a spiral that folds into itself: a plain loop at 1.75, chaotic from 1.5 down
		f: func(s *[3]float64, a float64, d *[3]float64) {
			x, y, z := s[0], s[1], s[2]
			d[0] = -a*x - 4*y - 4*z - y*y
			d[1] = -a*y - 4*z - 4*x - z*z
			d[2] = -a*z - 4*x - 4*y - x*x
		},
	},
}

// stepsPerLap is how many steps (fourth order Runge Kutta) the integration takes to go a lap about the attractor
const stepsPerLap = 80

// flow is a model of an attractor: the three outputs are where it is (the range of each axis is followed, so they are about -1 to 1 and 0 to 1
// whatever the setting), and the time to the next grain is shorter when it goes fast (the sharp turns) and longer when it goes slowly.
// The grains are a little apart in its path: ModelB is how far (0.02 of a lap to 0.32), ModelTime the seconds of a lap, ModelA the setting of the
// equations (from steady to wild)
type flow struct {
	att        *attractor
	tmul, aadd float64 // another model than the others: the time scale and the setting
	energy     float64
	started    bool
	s          [3]float64
	lo, hi     [3]float64 // the range each axis has been in, that relaxes towards where it is now
	smax       float64    // the highest speed, that relaxes too
	ox, oy, oz float64
	g          float64
}

func (m *flow) reset(energy float64) { *m = flow{att: m.att, energy: max(0, min(energy, 1)), tmul: 1} }

func (m *flow) vary(time, set float64) { m.tmul, m.aadd = time, set }

// advance integrates the path by laps (of the attractor): the number of laps, a lap is att.lap in time
func (m *flow) advance(p, laps float64) {
	a := m.att
	h := a.lap / stepsPerLap
	n := max(1, int(math.Ceil(laps*stepsPerLap)))
	var k1, k2, k3, k4 [3]float64
	for range n {
		a.f(&m.s, p, &k1)
		t := [3]float64{m.s[0] + h/2*k1[0], m.s[1] + h/2*k1[1], m.s[2] + h/2*k1[2]}
		a.f(&t, p, &k2)
		t = [3]float64{m.s[0] + h/2*k2[0], m.s[1] + h/2*k2[1], m.s[2] + h/2*k2[2]}
		a.f(&t, p, &k3)
		t = [3]float64{m.s[0] + h*k3[0], m.s[1] + h*k3[1], m.s[2] + h*k3[2]}
		a.f(&t, p, &k4)
		for i := range m.s {
			m.s[i] += h / 6 * (k1[i] + 2*k2[i] + 2*k3[i] + k4[i])
		}
		if !finite3(m.s) {
			m.begin()
		}
	}
}

func finite3(s [3]float64) bool {
	for _, v := range s {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
			return false
		}
	}
	return true
}

// begin puts the system at the start of the note (every energy is a place of its own)
func (m *flow) begin() {
	for i := range m.s {
		m.s[i] = m.att.start[i] + m.energy*m.att.move[i]
	}
}

func (m *flow) step(cfg *Config, _ rng) {
	a := m.att
	p := a.chaos(max(0, min(cfg.ModelA+m.aadd, 1)))
	if !m.started {
		// onto the attractor: six laps from where the note begins, and the ranges it has been in
		m.started = true
		m.begin()
		for i := range m.lo {
			m.lo[i], m.hi[i] = math.Inf(1), math.Inf(-1)
		}
		for range 6 * stepsPerLap / 4 {
			m.advance(p, 4.0/stepsPerLap)
			for i, v := range m.s {
				m.lo[i], m.hi[i] = min(m.lo[i], v), max(m.hi[i], v)
			}
			m.smax = max(m.smax, m.speed(p))
		}
	}
	laps := 0.02 + 0.3*max(0, min(cfg.ModelB, 1))
	m.advance(p, laps)
	// the ranges: wider at once when the path goes out of them, back in slowly
	for i, v := range m.s {
		if v < m.lo[i] {
			m.lo[i] = v
		} else {
			m.lo[i] += (v - m.lo[i]) * 0.0005
		}
		if v > m.hi[i] {
			m.hi[i] = v
		} else {
			m.hi[i] -= (m.hi[i] - v) * 0.0005
		}
	}
	var n [3]float64
	for i, v := range m.s {
		span := max(m.hi[i]-m.lo[i], a.floor[i])
		n[i] = max(-1, min((v-(m.hi[i]+m.lo[i])/2)/(span/2), 1))
	}
	m.ox, m.oy, m.oz = n[0], 0.5+0.5*n[1], 0.5+0.5*n[2]
	sp := m.speed(p)
	m.smax = max(sp, m.smax*0.9995)
	fast := 0.0
	if m.smax > 0 {
		fast = max(0, min(sp/(0.45*m.smax), 1)) // the highest speed is far above the usual one
	}
	m.g = laps * max(0.02, cfg.ModelTime*m.tmul) * (1.7 - 1.4*fast)
}

// speed is how fast the path goes now
func (m *flow) speed(p float64) float64 {
	var d [3]float64
	m.att.f(&m.s, p, &d)
	return math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
}

func (m *flow) out() (x, y, z float64) { return m.ox, m.oy, m.oz }
func (m *flow) gap() float64           { return m.g }
