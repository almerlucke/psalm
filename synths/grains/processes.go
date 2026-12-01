package grains

import "math"

// ---- the models of events and maps: where a system of equations goes on in time, these jump from one event to the next (a ball that hits a
// wall, an event that makes more events, a step of a map, a generation of an automaton). The grains are the events

// proc is what the models of events have in common: the time scale and the setting of this voice, the energy of the note, the outputs
type proc struct {
	tmul, aadd, energy float64
	started            bool
	ox, oy, oz, g      float64
}

func (p *proc) init(energy float64) { *p = proc{tmul: 1, energy: max(0, min(energy, 1))} }

func (p *proc) vary(time, set float64) { p.tmul, p.aadd = time, set }

func (p *proc) out() (x, y, z float64) { return p.ox, p.oy, p.oz }
func (p *proc) gap() float64           { return p.g }

// time is the seconds the time scale of the model is, a is the setting (0 to 1)
func (p *proc) time(cfg *Config) float64 { return max(0.02, cfg.ModelTime*p.tmul) }
func (p *proc) a(cfg *Config) float64    { return max(0, min(cfg.ModelA+p.aadd, 1)) }
func (p *proc) b(cfg *Config) float64    { return max(0, min(cfg.ModelB, 1)) }

// set puts the outputs: x from -1 to 1, y and z from 0 to 1
func (p *proc) set(x, y, z float64) {
	p.ox, p.oy, p.oz = max(-1, min(x, 1)), max(0, min(y, 1)), max(0, min(z, 1))
}

// golden is the n-th number of the sequence that goes on in steps of the golden ratio: 0 to 1, never twice the same, and as even as it can
// be (the numbers of a random generator come in clumps)
func golden(n float64) float64 {
	_, f := math.Modf(0.5 + n*0.6180339887498949)
	return f
}

// ---- billiards

// billiards are balls in a box (a unit square) that move straight until they hit a wall or each other (hard, of the same mass, without
// loss): every hit is a grain. The setting is the number of the balls (2 to 8) and ModelB their size (the bigger, the more they hit each
// other). ModelTime is the seconds a ball takes to cross the box at the usual speed. The outputs are where the hit is (x and y, the box
// as the stereo field and the other direction) and how hard it is
type billiards struct {
	proc
	n          int
	rad        float64
	px, py     []float64
	vx, vy     []float64
	next       float64 // the time (in the box) to the next hit
	kind       int     // 0 a wall (i, axis), 1 two balls (i, j)
	i, j, axis int
}

func (b *billiards) reset(energy float64) { *b = billiards{}; b.proc.init(energy) }

const billiardSpeed = 1.4 // the speed (of the box in a time) that counts as the hardest hit

func (b *billiards) step(cfg *Config, r rng) {
	t0 := b.time(cfg)
	if !b.started {
		b.started = true
		b.n = 2 + int(math.Round(6*b.a(cfg)))
		b.rad = 0.02 + 0.08*b.b(cfg)
		for len(b.px) < b.n {
			x, y := b.rad+(1-2*b.rad)*r.Float64(), b.rad+(1-2*b.rad)*r.Float64()
			free := true
			for k := range b.px {
				free = free && math.Hypot(x-b.px[k], y-b.py[k]) > 2.2*b.rad
			}
			if free || len(b.px) == 0 || r.Float64() < 0.02 { // a crowded box takes the next place there is
				b.px, b.py = append(b.px, x), append(b.py, y)
			}
		}
		for range b.n {
			sp, an := (0.4+0.6*b.energy)*(0.7+0.5*r.Float64()), 2*math.Pi*r.Float64()
			b.vx, b.vy = append(b.vx, sp*math.Cos(an)), append(b.vy, sp*math.Sin(an))
		}
		b.set(2*b.px[0]-1, b.py[0], 0.3)
	} else {
		b.advance(b.next)
		b.hit()
	}
	b.find()
	b.g = max(0.004, b.next*t0)
}

func (b *billiards) advance(t float64) {
	for k := range b.px {
		b.px[k] += b.vx[k] * t
		b.py[k] += b.vy[k] * t
	}
}

// find looks for the next hit: a ball at a wall, or two balls at the sum of their radii
func (b *billiards) find() {
	best := math.Inf(1)
	for k := range b.px {
		for axis := range 2 {
			p, v := b.px[k], b.vx[k]
			if axis == 1 {
				p, v = b.py[k], b.vy[k]
			}
			var t float64
			switch {
			case v > 1e-12:
				t = (1 - b.rad - p) / v
			case v < -1e-12:
				t = (b.rad - p) / v
			default:
				continue
			}
			if t >= 0 && t < best {
				best, b.kind, b.i, b.axis = t, 0, k, axis
			}
		}
		for l := k + 1; l < len(b.px); l++ {
			dx, dy := b.px[l]-b.px[k], b.py[l]-b.py[k]
			dvx, dvy := b.vx[l]-b.vx[k], b.vy[l]-b.vy[k]
			a, bb, c := dvx*dvx+dvy*dvy, dx*dvx+dy*dvy, dx*dx+dy*dy-4*b.rad*b.rad
			if a < 1e-12 || bb >= 0 {
				continue
			}
			disc := bb*bb - a*c
			if disc < 0 {
				continue
			}
			t := (-bb - math.Sqrt(disc)) / a
			if t >= 0 && t < best {
				best, b.kind, b.i, b.j = t, 1, k, l
			}
		}
	}
	if math.IsInf(best, 1) || best < 1e-9 {
		best = 1e-3
	}
	b.next = best
}

// hit turns the balls at the hit that was found and says where it was and how hard
func (b *billiards) hit() {
	if b.kind == 0 {
		k := b.i
		speed := 0.0
		if b.axis == 0 {
			speed = math.Abs(b.vx[k])
			b.vx[k] = -b.vx[k]
			b.px[k] = max(b.rad, min(b.px[k], 1-b.rad))
		} else {
			speed = math.Abs(b.vy[k])
			b.vy[k] = -b.vy[k]
			b.py[k] = max(b.rad, min(b.py[k], 1-b.rad))
		}
		b.set(2*b.px[k]-1, b.py[k], speed/billiardSpeed)
		return
	}
	k, l := b.i, b.j
	dx, dy := b.px[l]-b.px[k], b.py[l]-b.py[k]
	d := math.Hypot(dx, dy)
	if d == 0 {
		return
	}
	nx, ny := dx/d, dy/d
	rel := (b.vx[l]-b.vx[k])*nx + (b.vy[l]-b.vy[k])*ny // the speed they come at each other, negative
	b.vx[k], b.vy[k] = b.vx[k]+rel*nx, b.vy[k]+rel*ny
	b.vx[l], b.vy[l] = b.vx[l]-rel*nx, b.vy[l]-rel*ny
	b.set(b.px[k]+b.px[l]-1, (b.py[k]+b.py[l])/2, math.Abs(rel)/(2*billiardSpeed))
}

// ---- a process in which every event makes more of them (Hawkes)

// hawkes is a point process in which every event raises the chance of the next ones, and the rise dies away: events come alone, or in a burst
// that begins by itself and gets longer the more each makes (the setting, 0 to 0.95 events made by an event: the nearer to 1, the longer the
// bursts). ModelTime is the mean time between the events of the background. The outputs are the chance now (y: high in a burst), how long the
// burst is (z) and the place of the event (x, a sequence that is as even as it can be)
type hawkes struct {
	proc
	e     float64 // the rise by the events that have been, now
	count float64 // events in this burst
	n     float64 // events in all
}

func (h *hawkes) reset(energy float64) { *h = hawkes{}; h.proc.init(energy) }

func (h *hawkes) step(cfg *Config, r rng) {
	t0 := h.time(cfg)
	branch := 0.95 * h.a(cfg)
	mu, beta := 1/t0, 6/t0
	alpha := branch * beta
	if !h.started {
		h.started = true
		h.n = h.energy * 7
	} else {
		h.e += alpha // the event that was waited for
	}
	// the event is the one that begins now; wait for the next one (by thinning: a time is drawn at the highest chance there is, and kept with the chance it has then)
	w := 0.0
	for range 1000 {
		lam := mu + h.e*math.Exp(-beta*w)
		w += -math.Log(max(1e-12, 1-r.Float64())) / lam
		if r.Float64()*lam <= mu+h.e*math.Exp(-beta*w) {
			break
		}
	}
	if w < 1.0/mu*0.2 {
		h.count++
	} else {
		h.count = 0
	}
	h.n++
	lam := mu + h.e
	h.set(2*golden(h.n)-1, 1-1/(1+(lam/mu-1)/4), h.count/10)
	h.e *= math.Exp(-beta * w)
	h.g = max(0.004, w)
}

// ---- a flight of mostly short steps and now and then a very long one (Levy)

// levy is a walk in a square (the stereo field and the other direction) whose steps are of any length, and the long ones come much more often than in
// a walk of chance: a cloud of small moves, and a jump from time to time to another place. The setting is how heavy the tail is (from the
// steps of a walk of chance to a jump of nearly every size), ModelB the size of the small steps; after a long step it is quiet for longer
type levy struct {
	proc
	px, py float64
}

func (l *levy) reset(energy float64) { *l = levy{}; l.proc.init(energy) }

func (l *levy) step(cfg *Config, r rng) {
	t0 := l.time(cfg)
	if !l.started {
		l.started = true
		l.px, l.py = 2*l.energy-1, 0
		l.set(l.px, 0.5, 0)
		l.g = t0 * 0.3
		return
	}
	alpha := 1.1 + 2*(1-l.a(cfg)) // the tail: 3.1 at the bottom, 1.1 at the top
	minStep := 0.03 + 0.2*l.b(cfg)
	step := min(2.5, minStep*math.Pow(1-r.Float64()*0.999, -1/alpha))
	an := 2 * math.Pi * r.Float64()
	l.px, l.py = fold(l.px+step*math.Cos(an)), fold(l.py+step*math.Sin(an))
	l.set(l.px, 0.5+0.5*l.py, step)
	l.g = t0 * (0.15 + 0.85*min(1, step/0.6))
}

// fold keeps a position between -1 and 1: what goes over a wall comes back
func fold(x float64) float64 {
	x = math.Mod(x+1, 4)
	if x < 0 {
		x += 4
	}
	if x > 2 {
		x = 4 - x
	}
	return x - 1
}

// ---- the cellular automaton

// the rules of the automaton the setting picks between (Wolfram's numbers): 30 and 45 (chaos), 90 (a pattern in triangles), 110 (a mix of order and chaos),
// 150, 54 (a turmoil of waves), 73 and 22
var automatonRules = []int{90, 150, 22, 110, 54, 73, 45, 30}

// width of the row of cells of the automaton
const automatonWidth = 16

// automaton is a row of sixteen cells in a ring that, in every grain, becomes the row that follows from a rule (a cell is on or off by what it and
// its two neighbours were). The setting picks the rule, from the orderly (the first, 90) to the chaotic (the last, 30). The outputs are the numbers of the
// two halves of the row (written as bits: x the left, y the right) and how many cells are on (z); a row that is full of cells is quick, an empty one slow
type automaton struct {
	proc
	row, prev, prev2 [automatonWidth]bool
	still            int
}

func (c *automaton) reset(energy float64) { *c = automaton{}; c.proc.init(energy) }

func (c *automaton) step(cfg *Config, r rng) {
	t0 := c.time(cfg)
	rule := automatonRules[max(0, min(int(c.a(cfg)*float64(len(automatonRules))), len(automatonRules)-1))]
	if !c.started {
		c.started = true
		seed := int(c.energy * 65535)
		for i := range c.row {
			c.row[i] = seed>>uint(i)&1 == 1
		}
		c.row[automatonWidth/2] = true
	} else {
		next := c.row
		for i := range next {
			l, m, rr := c.row[(i+automatonWidth-1)%automatonWidth], c.row[i], c.row[(i+1)%automatonWidth]
			idx := 0
			for k, b := range [3]bool{l, m, rr} {
				if b {
					idx |= 4 >> uint(k)
				}
			}
			next[i] = rule>>uint(idx)&1 == 1
		}
		c.prev2, c.prev, c.row = c.prev, c.row, next
		// a row that has died or gone into a loop of one or two rows is lit again at a place (the automaton does not end)
		if c.row == c.prev || c.row == c.prev2 || c.count() == 0 {
			c.still++
		} else {
			c.still = 0
		}
		if c.still >= 3 {
			c.row[int(r.Float64()*automatonWidth)%automatonWidth] = true
			c.still = 0
		}
	}
	var left, right uint
	for i := range 8 {
		if c.row[i] {
			left |= 1 << uint(i)
		}
		if c.row[8+i] {
			right |= 1 << uint(i)
		}
	}
	z := float64(c.count()) / automatonWidth
	c.set(2*float64(left)/255-1, float64(right)/255, z)
	c.g = max(0.004, t0*0.12*(1.6-1.2*z))
}

func (c *automaton) count() int {
	n := 0
	for _, b := range c.row {
		if b {
			n++
		}
	}
	return n
}

// ---- the game of life

// life is the game of life on a torus of eight by eight cells: a cell is born with three neighbours, stays with two or three and dies of any other number.
// The grains are the generations. When it has died, or is a still pattern or a blinker, it is sown again (the setting is how thickly). The outputs are how
// the living are divided over the left and the right (x), how many there are (y) and how many are born in this generation (z)
type life struct {
	proc
	cells, prev, prev2 [64]bool
	still              int
}

func (l *life) reset(energy float64) { *l = life{}; l.proc.init(energy) }

func (l *life) sow(r rng, density float64) {
	for i := range l.cells {
		l.cells[i] = r.Float64() < density
	}
}

func (l *life) pop() (n, left int) {
	for i, c := range l.cells {
		if c {
			n++
			if i%8 < 4 {
				left++
			}
		}
	}
	return
}

func (l *life) step(cfg *Config, r rng) {
	t0 := l.time(cfg)
	density := 0.15 + 0.3*l.a(cfg)
	births := 0
	if !l.started {
		l.started = true
		l.sow(r, density)
	} else {
		next := [64]bool{}
		for i := range next {
			x, y, n := i%8, i/8, 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if (dx != 0 || dy != 0) && l.cells[((y+dy+8)%8)*8+(x+dx+8)%8] {
						n++
					}
				}
			}
			next[i] = n == 3 || (n == 2 && l.cells[i])
			if next[i] && !l.cells[i] {
				births++
			}
		}
		l.prev2, l.prev, l.cells = l.prev, l.cells, next
		if n, _ := l.pop(); n == 0 || l.cells == l.prev || l.cells == l.prev2 {
			l.still++
		} else {
			l.still = 0
		}
		if l.still >= 3 {
			l.sow(r, density)
			l.still = 0
		}
	}
	n, left := l.pop()
	x := 0.0
	if n > 0 {
		x = float64(2*left-n) / float64(n)
	}
	y := min(1, float64(n)/32)
	l.set(x, y, min(1, float64(births)/8))
	l.g = max(0.004, t0*0.12*(1.6-1.2*y))
}

// ---- maps

// logistic is the map x -> r x (1 - x): a number that is kept between 0 and 1 and moves from grain to grain. The setting is r (from 2.9 to 4):
// at the bottom it settles in a point (an even beat), a little higher it goes between two values (a beat that is long and short), then four,
// then eight, and from about 0.61 on it is chaos, with windows of order in it. The time to the next grain follows the number, so the rhythm
// of the map is heard: a steady beat, a limp, a gallop, a tumble. The outputs are the number (y, and x as -1 to 1) and how far it moved (z)
type logistic struct {
	proc
	x, prev float64
}

func (m *logistic) reset(energy float64) { *m = logistic{}; m.proc.init(energy) }

func (m *logistic) step(cfg *Config, _ rng) {
	t0 := m.time(cfg)
	if !m.started {
		m.started = true
		m.x = 0.2 + 0.6*m.energy
		m.prev = m.x
		// onto the orbit: a hundred steps
		for range 100 {
			m.x = (2.9 + 1.1*m.a(cfg)) * m.x * (1 - m.x)
		}
	}
	m.prev, m.x = m.x, (2.9+1.1*m.a(cfg))*m.x*(1-m.x)
	m.x = max(1e-6, min(m.x, 1-1e-6))
	m.set(2*m.x-1, m.x, 2*math.Abs(m.x-m.prev))
	m.g = max(0.004, t0*0.25*(0.4+1.2*m.x))
}

// circle is the map of a circle: a position on it that moves by a step (ModelB sets the step, 0.1 to 0.9 of a turn) and is pushed by a sine of itself (the
// setting is the push, 0 to 1.6): at no push the beats are at an even distance and never repeat, and with a push they lock to a rhythm that repeats
// after a few steps (one of the tongues of Arnold: 1 to 1, 1 to 2, 2 to 3...), and at 1 it is critical. The time to the next grain is the step. The
// outputs are the place on the circle (x as -1 to 1 and y as 0 to 1) and the size of the step (z)
type circle struct {
	proc
	th float64
}

func (m *circle) reset(energy float64) { *m = circle{}; m.proc.init(energy) }

func (m *circle) step(cfg *Config, _ rng) {
	t0 := m.time(cfg)
	if !m.started {
		m.started = true
		m.th = m.energy
	}
	omega := 0.1 + 0.8*m.b(cfg)
	k := 1.6 * m.a(cfg)
	step := omega - k/(2*math.Pi)*math.Sin(2*math.Pi*m.th)
	m.th = math.Mod(m.th+step+10, 1)
	z := max(0, min(step, 1.2)) / 1.2
	m.set(2*m.th-1, m.th, z)
	m.g = max(0.004, t0*0.1*(0.3+max(0.05, step)*2.5))
}
