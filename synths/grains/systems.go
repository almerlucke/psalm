package grains

import "math"

// ---- the systems of equations

// A system is a set of equations in time that moves on by itself from where it starts (a path that never repeats, a pendulum, a chain of
// springs): the grains sample its path. Where it is gives the three outputs (their range is followed, so they come out about -1 to 1 and 0 to 1
// whatever the setting), how fast it goes gives the time to the next grain
type system struct {
	name string
	dim  int
	// lap is the time (of the equations) of one turn about it, about: the time scale of the model (Config.ModelTime is the seconds of a lap)
	lap float64
	// steps is the number of steps of the integration in a lap (stepsPerLap when 0): the fast and violent ones need more
	steps int
	// floor is the least range (of the equations) of each output the outputs are made from: a system that settles (a low chaos setting) stays a
	// quiet line, it is not blown up to the size of the whole
	floor [3]float64
	// chaos is the setting of the equations for a knob from 0 to 1 (Config.ModelA)
	chaos func(a float64) float64
	// start is where it begins: every energy (the velocity of the note) is a place of its own, and a the knob
	start func(energy, a float64) []float64
	// f is the derivative at s for the setting p
	f func(s []float64, p float64, d []float64)
	// out are the three numbers the outputs are made from (the first three coordinates when nil)
	out func(s []float64, o *[3]float64)
	// speed is how fast it goes now, given the derivative (the length of it when nil)
	speed func(s, d []float64) float64
	// fix puts the coordinates in order after a step (angles to a circle, populations above 0), nil for none
	fix func(s []float64)
}

func wrapPi(a float64) float64 {
	a = math.Mod(a+math.Pi, 2*math.Pi)
	if a < 0 {
		a += 2 * math.Pi
	}
	return a - math.Pi
}

// the systems of the models, in the order of ModelLorenz
var systems = []system{
	// ---- the attractors
	{
		name: "lorenz", dim: 3, lap: 1, floor: [3]float64{15, 21, 20},
		chaos: func(a float64) float64 { return 10 + 30*a }, // rho: 10 settles in a point, 24.7 begins to be chaotic, 28 is the butterfly
		start: func(e, _ float64) []float64 { return []float64{1 + 0.5*e, 1 + 0.3*e, 1 + 0.8*e} },
		f: func(s []float64, rho float64, d []float64) {
			d[0] = 10 * (s[1] - s[0])
			d[1] = s[0]*(rho-s[2]) - s[1]
			d[2] = s[0]*s[1] - 8.0/3.0*s[2]
		},
	},
	{
		name: "rossler", dim: 3, lap: 6, floor: [3]float64{12, 14, 20},
		chaos: func(a float64) float64 { return 3 + 9*a }, // c: 4 turns in a simple loop, 5.7 is chaotic, higher sends it spiking up
		start: func(e, _ float64) []float64 { return []float64{1 + 0.3*e, 1 + 0.3*e, 1 + 0.3*e} },
		f: func(s []float64, c float64, d []float64) {
			d[0] = -s[1] - s[2]
			d[1] = s[0] + 0.2*s[1]
			d[2] = 0.2 + s[2]*(s[0]-c)
		},
	},
	{
		name: "thomas", dim: 3, lap: 15, floor: [3]float64{3.5, 3.5, 3.5},
		chaos: func(a float64) float64 { return 0.32 - 0.22*a }, // b, the friction: 0.32 settles, 0.208 is the edge of chaos, lower wanders further
		start: func(e, _ float64) []float64 { return []float64{0.1 + 0.2*e, 0.1 * e, 0.1 * e} },
		f: func(s []float64, b float64, d []float64) {
			d[0] = math.Sin(s[1]) - b*s[0]
			d[1] = math.Sin(s[2]) - b*s[1]
			d[2] = math.Sin(s[0]) - b*s[2]
		},
	},
	{
		name: "aizawa", dim: 3, lap: 1.8, floor: [3]float64{1, 1, 0.8},
		chaos: func(a float64) float64 { return 0.7 + 0.3*a }, // a: a sphere with a tube through its middle
		start: func(e, _ float64) []float64 { return []float64{0.1 + 0.1*e, 0.1 * e, 0.1 * e} },
		f: func(s []float64, a float64, d []float64) {
			x, y, z := s[0], s[1], s[2]
			d[0] = (z-0.7)*x - 3.5*y
			d[1] = 3.5*x + (z-0.7)*y
			d[2] = 0.6 + a*z - z*z*z/3 - (x*x+y*y)*(1+0.25*z) + 0.1*z*x*x*x
		},
	},
	{
		name: "halvorsen", dim: 3, lap: 1.7, floor: [3]float64{6.5, 6.5, 6.5},
		chaos: func(a float64) float64 { return 1.75 - 0.4*a }, // a: the three arms of a spiral that folds into itself: a plain loop at 1.75, chaotic from 1.5 down
		start: func(e, _ float64) []float64 { return []float64{-1.48 + 0.1*e, -1.51 + 0.1*e, 2.04 + 0.1*e} },
		f: func(s []float64, a float64, d []float64) {
			x, y, z := s[0], s[1], s[2]
			d[0] = -a*x - 4*y - 4*z - y*y
			d[1] = -a*y - 4*z - 4*x - z*z
			d[2] = -a*z - 4*x - 4*y - x*x
		},
	},

	// ---- the double pendulum: two unit rods with unit masses, the angles from the downward vertical. State: angle 1, angle 2, speed 1, speed 2.
	// The knob is the friction: at the bottom the swings die away, at the top they never do (and flip over, and are chaotic)
	{
		name: "pendulum", dim: 4, lap: 2, steps: 400, floor: [3]float64{2.5, 2.5, 6},
		chaos: func(a float64) float64 { return 0.3 * (1 - a) },
		start: func(e, _ float64) []float64 { return []float64{1.2 + 1.6*e, 0.5 + e, 0, 0} },
		f: func(s []float64, c float64, d []float64) {
			const g = 9.81
			t1, t2, w1, w2 := s[0], s[1], s[2], s[3]
			dl := t1 - t2
			den := 3 - math.Cos(2*dl)
			d[0], d[1] = w1, w2
			d[2] = (-g*(3*math.Sin(t1)+math.Sin(t1-2*t2))-2*math.Sin(dl)*(w2*w2+w1*w1*math.Cos(dl)))/den - c*w1
			d[3] = (2*math.Sin(dl)*(2*w1*w1+2*g*math.Cos(t1)+w2*w2*math.Cos(dl)))/den - c*w2
		},
		out:   func(s []float64, o *[3]float64) { *o = [3]float64{wrapPi(s[0]), wrapPi(s[1]), s[2]} },
		speed: func(s, _ []float64) float64 { return math.Hypot(s[2], s[3]) },
		fix:   func(s []float64) { s[0], s[1] = wrapPi(s[0]), wrapPi(s[1]) },
	},

	// ---- three bodies of the same mass that pull each other, softened (so a close pass does not throw one out) and in a weak bowl (so none leaves).
	// They begin on the figure eight, one path that the three follow, a little off it: the knob is how much. State: the positions (x, y) of the three,
	// then their velocities. The outputs are the three distances between them
	{
		name: "threebody", dim: 12, lap: 6.3, steps: 500, floor: [3]float64{1, 1, 1},
		chaos: func(a float64) float64 { return a },
		start: func(e, a float64) []float64 {
			s := []float64{-0.97000436, 0.24308753, 0, 0, 0.97000436, -0.24308753, 0.466203685, 0.43236573, -0.93240737, -0.86473146, 0.466203685, 0.43236573}
			for i := 6; i < 12; i++ {
				s[i] *= 1 + (0.02+0.12*a)*math.Sin(float64(i)*1.7+e*5)
			}
			return s
		},
		f: func(s []float64, _ float64, d []float64) {
			const soft, bowl, drag = 0.01, 0.03, 0.0
			for i := range 3 {
				d[2*i], d[2*i+1] = s[6+2*i], s[7+2*i]
				ax, ay := -bowl*s[2*i], -bowl*s[2*i+1]
				for j := range 3 {
					if j == i {
						continue
					}
					dx, dy := s[2*j]-s[2*i], s[2*j+1]-s[2*i+1]
					r2 := dx*dx + dy*dy + soft
					k := 1 / (r2 * math.Sqrt(r2))
					ax, ay = ax+dx*k, ay+dy*k
				}
				d[6+2*i], d[7+2*i] = ax-drag*s[6+2*i], ay-drag*s[7+2*i]
			}
		},
		out: func(s []float64, o *[3]float64) {
			dist := func(i, j int) float64 { return math.Hypot(s[2*i]-s[2*j], s[2*i+1]-s[2*j+1]) }
			*o = [3]float64{dist(0, 1), dist(1, 2), dist(2, 0)}
		},
		speed: func(_, d []float64) float64 {
			v := 0.0
			for _, x := range d[6:] {
				v += x * x
			}
			return math.Sqrt(v)
		},
	},

	// ---- a chain of six masses on springs between two walls, plucked at one place and let go: the springs get stiffer the more they are
	// stretched (the setting, the beta of the Fermi, Pasta and Ulam chain), so the energy runs between the modes and comes back. State: the
	// positions, then the velocities. The outputs are the first, the third and the fifth mass
	{
		name: "string", dim: 12, lap: 3, floor: [3]float64{0.3, 0.3, 0.3},
		chaos: func(a float64) float64 { return 0.05 + 3*a },
		start: func(e, _ float64) []float64 {
			s := make([]float64, 12)
			at := 1 + int(e*3.99) // where it is plucked
			for i := range 6 {
				s[i] = 1 - math.Abs(float64(i-at))/float64(max(at+1, 6-at))
			}
			return s
		},
		f: func(s []float64, beta float64, d []float64) {
			const k, damp = 4.0, 0.01
			u := func(i int) float64 {
				if i < 0 || i > 5 {
					return 0
				}
				return s[i]
			}
			for i := range 6 {
				l, r := u(i)-u(i-1), u(i+1)-u(i)
				d[i] = s[6+i]
				d[6+i] = k*(r-l) + beta*k*(r*r*r-l*l*l)/4 - damp*s[6+i]
			}
		},
		out: func(s []float64, o *[3]float64) { *o = [3]float64{s[0], s[2], s[4]} },
		speed: func(s, _ []float64) float64 {
			return math.Sqrt(s[6]*s[6] + s[7]*s[7] + s[8]*s[8] + s[9]*s[9] + s[10]*s[10] + s[11]*s[11])
		},
	},

	// ---- eight oscillators with their own speeds, that pull each other (Kuramoto): the knob is the strength of the pull. Weak, they go their
	// own ways; above a point they fall into step, all at once. The outputs are the mean phase, how much they are in step (0 to 1) and where
	// the first one is in relation to the others. The grains come in clusters (a short time to the next) when they are in step
	{
		name: "kuramoto", dim: 8, lap: 6.3, floor: [3]float64{2, 0.5, 2},
		chaos: func(a float64) float64 { return 3 * a },
		start: func(e, _ float64) []float64 {
			s := make([]float64, 8)
			for i := range s {
				s[i] = wrapPi(float64(i)*2*math.Pi/8*1.618 + e*5)
			}
			return s
		},
		f: func(s []float64, k float64, d []float64) {
			for i := range 8 {
				pull := 0.0
				for j := range 8 {
					pull += math.Sin(s[j] - s[i])
				}
				d[i] = 0.6 + 0.8*float64(i)/7 + k*pull/8
			}
		},
		out: func(s []float64, o *[3]float64) {
			var c, sn float64
			for _, th := range s {
				c, sn = c+math.Cos(th), sn+math.Sin(th)
			}
			psi := math.Atan2(sn, c)
			*o = [3]float64{psi, math.Hypot(c, sn) / 8, wrapPi(s[0] - psi)}
		},
		speed: func(s, _ []float64) float64 {
			var c, sn float64
			for _, th := range s {
				c, sn = c+math.Cos(th), sn+math.Sin(th)
			}
			return 0.1 + math.Hypot(c, sn)/8
		},
		fix: func(s []float64) {
			for i := range s {
				s[i] = wrapPi(s[i])
			}
		},
	},

	// ---- prey and predators (Lotka and Volterra): the prey grows and is eaten, the predators grow on the prey and starve without it, round and round
	// in a loop that is the size of where it began. The knob is the speed of the growth of the prey. The outputs are the logarithms of both (so they
	// swing as much up as down) and the one against the other
	{
		name: "lotka", dim: 2, lap: 6, floor: [3]float64{1.5, 1.5, 2},
		chaos: func(a float64) float64 { return 0.8 + 1.2*a },
		start: func(e, a float64) []float64 { return []float64{0.5 + 1.2*e, 0.8 + 1.2*a} },
		f: func(s []float64, a float64, d []float64) {
			d[0] = s[0] * (a - s[1])
			d[1] = s[1] * (s[0] - 1)
		},
		out: func(s []float64, o *[3]float64) {
			// the point where it rests is (1, a): the logarithms are of the distance from it, in proportion
			lx, ly := math.Log(s[0]), math.Log(s[1])
			*o = [3]float64{lx, ly, lx - ly}
		},
		fix: func(s []float64) {
			for i := range s {
				s[i] = max(s[i], 1e-6)
			}
		},
	},
}

// stepsPerLap is how many steps (fourth order Runge Kutta) the integration takes to go a lap
const stepsPerLap = 80

// flow is a model of a system: the three outputs are where it is (the range of each is followed, so they are about -1 to 1 and 0 to 1 whatever
// the setting), and the time to the next grain is shorter when it goes fast and longer when it is slow.
// The grains are a little apart in its path: ModelB is how far (0.02 of a lap to 0.32), ModelTime the seconds of a lap, ModelA the setting
// of the equations (from steady to wild)
type flow struct {
	sys        *system
	tmul, aadd float64 // another model than the others: the time scale and the setting
	energy     float64
	started    bool
	s          []float64
	k1, k2, k3 []float64 // the steps of the integration, kept so nothing is made for every grain
	k4, t, d   []float64
	lo, hi     [3]float64 // the range each output has been in, that relaxes towards where it is now
	smax       float64    // the highest speed, that relaxes too
	ox, oy, oz float64
	g          float64
}

func (m *flow) reset(energy float64) {
	*m = flow{sys: m.sys, energy: max(0, min(energy, 1)), tmul: 1}
}

func (m *flow) vary(time, set float64) { m.tmul, m.aadd = time, set }

// begin puts the system at the start of the note (every energy is a place of its own)
func (m *flow) begin(a float64) {
	m.s = m.sys.start(m.energy, a)
	if m.k1 == nil {
		n := m.sys.dim
		m.k1, m.k2, m.k3, m.k4, m.t, m.d = make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)
	}
}

// advance integrates the path by laps (of the system): the number of laps, a lap is sys.lap in time
func (m *flow) advance(p, a, laps float64) {
	sy := m.sys
	sps := float64(stepsPerLap)
	if sy.steps > 0 {
		sps = float64(sy.steps)
	}
	h := sy.lap / sps
	n := max(1, int(math.Ceil(laps*sps-1e-9)))
	for range n {
		sy.f(m.s, p, m.k1)
		for i := range m.s {
			m.t[i] = m.s[i] + h/2*m.k1[i]
		}
		sy.f(m.t, p, m.k2)
		for i := range m.s {
			m.t[i] = m.s[i] + h/2*m.k2[i]
		}
		sy.f(m.t, p, m.k3)
		for i := range m.s {
			m.t[i] = m.s[i] + h*m.k3[i]
		}
		sy.f(m.t, p, m.k4)
		for i := range m.s {
			m.s[i] += h / 6 * (m.k1[i] + 2*m.k2[i] + 2*m.k3[i] + m.k4[i])
		}
		if sy.fix != nil {
			sy.fix(m.s)
		}
		if !finiteSlice(m.s) {
			m.begin(a)
		}
	}
}

func finiteSlice(s []float64) bool {
	for _, v := range s {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
			return false
		}
	}
	return true
}

// raw are the three numbers the outputs are made from
func (m *flow) raw() (o [3]float64) {
	if m.sys.out != nil {
		m.sys.out(m.s, &o)
		return o
	}
	return [3]float64{m.s[0], m.s[1], m.s[2]}
}

// speed is how fast the path goes now
func (m *flow) speed(p float64) float64 {
	m.sys.f(m.s, p, m.d)
	if m.sys.speed != nil {
		return m.sys.speed(m.s, m.d)
	}
	v := 0.0
	for _, x := range m.d {
		v += x * x
	}
	return math.Sqrt(v)
}

func (m *flow) step(cfg *Config, _ rng) {
	sy := m.sys
	a := max(0, min(cfg.ModelA+m.aadd, 1))
	p := sy.chaos(a)
	if !m.started {
		// onto the attractor: six laps from where the note begins, and the ranges it has been in
		m.started = true
		m.begin(a)
		for i := range m.lo {
			m.lo[i], m.hi[i] = math.Inf(1), math.Inf(-1)
		}
		for range 6 * stepsPerLap / 4 {
			m.advance(p, a, 4.0/stepsPerLap)
			for i, v := range m.raw() {
				m.lo[i], m.hi[i] = min(m.lo[i], v), max(m.hi[i], v)
			}
			m.smax = max(m.smax, m.speed(p))
		}
	}
	laps := 0.02 + 0.3*max(0, min(cfg.ModelB, 1))
	m.advance(p, a, laps)
	// the ranges: wider at once when the path goes out of them, back in slowly
	raw := m.raw()
	var n [3]float64
	for i, v := range raw {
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
		span := max(m.hi[i]-m.lo[i], sy.floor[i])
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

func (m *flow) out() (x, y, z float64) { return m.ox, m.oy, m.oz }
func (m *flow) gap() float64           { return m.g }
