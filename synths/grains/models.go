package grains

import "math"

// ---- models: a system that moves from grain to grain (a ball that bounces, an attractor) and says when the next grain comes and
// what the grain is like

// the models a voice can have (Config.Model)
const (
	ModelOff    = iota
	ModelBounce // a ball that is thrown and bounces to a rest: the grains come at its impacts, faster and faster

	// the systems of equations, one after the other in the table of systems (systems.go): the attractors, paths that go on in a loop that never
	// repeats, and others
	ModelLorenz
	ModelRossler
	ModelThomas
	ModelAizawa
	ModelHalvorsen
	ModelPendulum  // a double pendulum
	ModelThreeBody // three bodies that attract each other in a bowl
	ModelString    // a chain of masses on springs, plucked
	ModelKuramoto  // oscillators that pull each other into step
	ModelLotka     // predators and prey

	// the models of events and maps (processes.go)
	ModelBilliards // balls in a box that hit the walls and each other
	ModelHawkes    // events that make more events, in bursts
	ModelLevy      // a walk of mostly small steps and now and then a jump
	ModelAutomaton // a row of cells that follows a rule
	ModelLife      // the game of life on a small torus
	ModelLogistic  // the logistic map, from a steady beat through doublings to chaos
	ModelCircle    // the circle map, a beat that locks to another
	numModels
)

// firstSystem and lastSystem are the models that are systems of equations
const (
	firstSystem = ModelLorenz
	lastSystem  = ModelLotka
)

// ModelNames are the names of the models, in the order of Config.Model
var ModelNames = []string{"off", "bounce", "lorenz", "rossler", "thomas", "aizawa", "halvorsen", "pendulum", "threebody", "string", "kuramoto", "lotka",
	"billiards", "hawkes", "levy", "automaton", "life", "logistic", "circle"}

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
	case kind >= firstSystem && kind <= lastSystem:
		return &flow{sys: &systems[kind-firstSystem]}
	case kind == ModelBilliards:
		return &billiards{}
	case kind == ModelHawkes:
		return &hawkes{}
	case kind == ModelLevy:
		return &levy{}
	case kind == ModelAutomaton:
		return &automaton{}
	case kind == ModelLife:
		return &life{}
	case kind == ModelLogistic:
		return &logistic{}
	case kind == ModelCircle:
		return &circle{}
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
	floor := max(minBounceGap, cfg.ModelFloor) // the time between impacts at which the ball is at rest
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
	total := math.Log(floor/t) / math.Log(e) // the number of bounces to a rest
	b.oz = max(0, min(float64(b.k)/max(1, total), 1))
	b.g = b.flight
	if b.flight*e < floor {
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
