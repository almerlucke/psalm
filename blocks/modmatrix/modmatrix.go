// Package modmatrix is a modulation matrix for a voice: a few slots, each taking a source (an
// envelope, an LFO, the velocity, the key, a random value per note, the mod wheel, or a value cabled in
// from outside) to a destination (a setting of the voice, by its key) over an amount. A voice
// fills in the values of its sources every sample, asks for what each destination is moved by, and
// applies that in its own way (octaves for a cutoff, semitones for a pitch, an added level):
//
//	m := modmatrix.New(dests)                      // dests: what the voice can move
//	m.Set(0, modmatrix.Slot{Src: modmatrix.Wheel, Dest: "cutoff", Amount: 0.5})
//	...
//	m.Values[modmatrix.LFO1] = lfo                 // every sample
//	m.Eval()
//	cutoff *= math.Exp2(m.Mod(dCutoff))            // the amount of the slots, times the span of the destination
//
// The settings of the slots are messages ("mod1Src", "mod1Dest", "mod1Amount", "mod1Unipolar") and are described
// for an editor (Describe), so they are saved in a preset and edited like any other setting.
package modmatrix

import (
	"fmt"
	"math"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/params"
)

// Source is where a modulation comes from
type Source int

const (
	None      Source = iota
	FilterEnv        // 0 to 1
	AmpEnv           // 0 to 1
	LFO1             // -1 to 1
	LFO2             // -1 to 1
	Velocity         // 0 to 1
	Key              // -1 to 1: the note, from five octaves below middle C to five above
	Random           // -1 to 1: a new value for every note
	Wheel            // 0 to 1: the mod wheel (and the aftertouch)
	Ext1             // 0 to 1: a value cabled in
	Ext2
	Ext3
	Ext4
	// the sources of the wave sequence synth (a matrix made with NewSteps lists them, the others do not)
	StepPos // 0 to 1: how far the step that sounds has gone
	StepNum // 0 to 1: where that step is in the sequence (the first step 0, the last 1)
	Motion  // 0 to 1: the value of the motion lane at the step
	MotionB // 0 to 1: the value of the motion lane of the second sequence at its step
	PosEnv  // 0 to 1: the envelope of the position (the third envelope)
	NumSources
)

// PlainSources is the number of sources (None included) of a matrix made with New: the sources of the other synths, up to Ext 4
const PlainSources = Ext4 + 1

// Exts is how many values can be cabled in from outside
const Exts = 4

// SourceNames are the names of the sources, by number
var SourceNames = []string{"none", "filter env", "amp env", "lfo 1", "lfo 2", "velocity", "key", "random", "wheel",
	"ext 1", "ext 2", "ext 3", "ext 4", "step position", "step number", "motion", "motion b", "position env"}

// Slots is how many sources and destinations a matrix joins
const Slots = 12

// Slot joins a source to a destination (its key, "" for none)
type Slot struct {
	Src    Source
	Dest   string
	Amount float64 // -1 to 1, of the span of the destination
	// Unipolar takes a source that runs from -1 to 1 (an LFO, the key, a random value) as 0 to 1 (a half of the swing: the lowest of it is
	// no move at all, so the destination is moved one way from where it is set); a source that runs from 0 to 1 is as it was.
	// A source that stands still at 0 (an LFO at rate 0) is the middle of its swing, so a unipolar slot holds half of its amount
	Unipolar bool
}

// Bipolar says whether a source runs from -1 to 1
func Bipolar(s Source) bool { return s == LFO1 || s == LFO2 || s == Key || s == Random }

// Dest is a setting a voice lets the matrix move: its key (as in its params), the label shown for
// it, and its span: how far a full source (1) with a full amount (1) moves it, in the unit the voice
// applies (semitones, octaves, a level)
type Dest struct {
	Key   string
	Label string
	Span  float64
}

type slot struct {
	src    Source
	dest   int // -1 for none
	amount float64
	uni    bool // a bipolar source taken as 0 to 1 (kept as set, whatever the source, so a message can come in any order)
}

// Matrix holds the slots of a voice
type Matrix struct {
	limit Source // the sources a slot of this matrix can have: up to Ext 4, or all of them (NewSteps)
	dests []Dest
	slots [Slots]slot
	used  [NumSources]bool
	out   []float64
	// Values are the sources, set by the voice before Eval (the Ext sources are taken from SetExt)
	Values [NumSources]float64
	ext    [Exts]float64 // where the cabled values are moved to
	extNow [Exts]float64 // where they are
	coef   float64       // the glide of the cabled values per sample
	sr     float64
	active bool
}

// New returns a matrix for the destinations a voice has, with every slot empty
func New(dests []Dest) *Matrix {
	m := &Matrix{limit: Ext4 + 1, dests: dests, out: make([]float64, len(dests))}
	for i := range m.slots {
		m.slots[i].dest = -1
	}
	return m
}

// NewSteps returns a matrix that also has the sources of the wave sequence synth (the position in the step, the number of the step, the motion lane)
func NewSteps(dests []Dest) *Matrix {
	m := New(dests)
	m.limit = NumSources
	return m
}

// Index returns the number of a destination by its key (-1 for none)
func (m *Matrix) Index(key string) int {
	for i, d := range m.dests {
		if d.Key == key {
			return i
		}
	}
	return -1
}

// Set fills a slot (a destination that doesn't exist leaves it empty)
func (m *Matrix) Set(i int, s Slot) {
	if i < 0 || i >= Slots {
		return
	}
	if s.Src < None || s.Src >= m.limit { // a source this matrix does not have
		s.Src = None
	}
	d := -1
	if s.Dest != "" {
		d = m.Index(s.Dest)
	}
	m.slots[i] = slot{src: s.Src, dest: d, amount: max(-1, min(s.Amount, 1)), uni: s.Unipolar}
	m.refresh()
}

// Slot returns a slot
func (m *Matrix) Slot(i int) Slot {
	s := m.slots[i]
	out := Slot{Src: s.src, Amount: s.amount, Unipolar: s.uni}
	if s.dest >= 0 {
		out.Dest = m.dests[s.dest].Key
	}
	return out
}

// refresh sees what is in use
func (m *Matrix) refresh() {
	m.used = [NumSources]bool{}
	m.active = false
	for _, s := range m.slots {
		if s.src != None && s.dest >= 0 && s.amount != 0 {
			m.used[s.src] = true
			m.active = true
		}
	}
}

// Active says whether any slot does anything
func (m *Matrix) Active() bool { return m.active }

// Uses says whether a source is joined to a destination
func (m *Matrix) Uses(src Source) bool { return m.used[src] }

// Targets says whether any slot moves a destination
func (m *Matrix) Targets(dest int) bool {
	for _, s := range m.slots {
		if s.dest == dest && s.src != None && s.amount != 0 {
			return true
		}
	}
	return false
}

// SetExt sets a value cabled in from outside (0 to 1), n from 0
func (m *Matrix) SetExt(n int, v float64) {
	if n >= 0 && n < Exts {
		m.ext[n] = max(0, min(v, 1))
	}
}

// Ext returns where a cabled value is moved to
func (m *Matrix) Ext(n int) float64 { return m.ext[n] }

// glide is how long a cabled value takes to get where it is moved to (a third of it)
const glide = 0.004

// Eval works out what each destination is moved by: call it every sample after setting Values
func (m *Matrix) Eval(sr float64) {
	if !m.active {
		return
	}
	if sr != m.sr {
		m.sr, m.coef = sr, 1-math.Exp(-1/(glide*sr))
	}
	for i := range m.ext {
		if m.extNow[i] != m.ext[i] {
			m.extNow[i] += (m.ext[i] - m.extNow[i]) * m.coef
			if math.Abs(m.ext[i]-m.extNow[i]) < 1e-6 {
				m.extNow[i] = m.ext[i]
			}
		}
		m.Values[Ext1+Source(i)] = m.extNow[i]
	}
	clear(m.out)
	for _, s := range m.slots {
		if s.src == None || s.dest < 0 || s.amount == 0 {
			continue
		}
		v := m.Values[s.src]
		if s.uni && Bipolar(s.src) {
			v = (v + 1) / 2
		}
		m.out[s.dest] += v * s.amount * m.dests[s.dest].Span
	}
}

// Mod returns what a destination is moved by, in its unit (0 when no slot moves it)
func (m *Matrix) Mod(dest int) float64 {
	if !m.active {
		return 0
	}
	return m.out[dest]
}

// the message keys of the slots and externals, made once: Receive runs on the audio thread and must not allocate
var (
	slotKeys [Slots]struct{ src, dest, amount, uni string }
	extKeys  [Exts]string
)

func init() {
	for i := range Slots {
		p := fmt.Sprintf("mod%d", i+1)
		slotKeys[i].src, slotKeys[i].dest, slotKeys[i].amount, slotKeys[i].uni = p+"Src", p+"Dest", p+"Amount", p+"Unipolar"
	}
	for i := range Exts {
		extKeys[i] = fmt.Sprintf("ext%d", i+1)
	}
}

// Receive takes "mod<n>Src", "mod<n>Dest" (0 for none, then the destinations in order), "mod<n>Amount",
// "mod<n>Unipolar" (0 or 1) and "ext<n>" (0 to 1) from a message, n from 1
func (m *Matrix) Receive(msg psalm.Message) {
	for i := range Slots {
		k := &slotKeys[i]
		s := m.Slot(i)
		set := false
		msg.IfIntVal(k.src, func(v int) { s.Src, set = Source(max(0, min(v, int(m.limit)-1))), true }) // (as it always was: the last source a matrix has)
		msg.IfIntVal(k.dest, func(v int) {
			s.Dest, set = "", true
			if v > 0 && v <= len(m.dests) {
				s.Dest = m.dests[v-1].Key
			}
		})
		msg.IfFltVal(k.amount, func(v float64) { s.Amount, set = v, true })
		msg.IfBoolVal(k.uni, func(v bool) { s.Unipolar, set = v, true })
		if set {
			m.Set(i, s)
		}
	}
	for i := range Exts {
		msg.IfFltVal(extKeys[i], func(v float64) { m.SetExt(i, v) })
	}
}

// Describe describes the slots, and the cabled values, as the settings of a voice (see params)
func (m *Matrix) Describe(group string) []params.Param {
	dests := []string{"none"}
	for _, d := range m.dests {
		dests = append(dests, d.Label)
	}
	var ps []params.Param
	for i := range Slots {
		s, p := m.Slot(i), fmt.Sprintf("mod%d", i+1)
		d := 0
		if k := m.Index(s.Dest); k >= 0 {
			d = k + 1
		}
		ps = append(ps,
			params.C(group, p+"Src", SourceNames[:m.limit], int(s.Src), params.Label(fmt.Sprintf("%d source", i+1))),
			params.C(group, p+"Dest", dests, d, params.Label(fmt.Sprintf("%d to", i+1))),
			params.K(group, p+"Amount", -1, 1, s.Amount, params.Label(fmt.Sprintf("%d amount", i+1))),
			params.S(group, p+"Unipolar", s.Unipolar, params.Label(fmt.Sprintf("%d unipolar", i+1)), params.Hint("a source that swings both ways (an LFO, the key, a random value) as 0 to 1: it moves the setting one way from where it is set")),
		)
	}
	for i := range Exts {
		ps = append(ps, params.K(group, fmt.Sprintf("ext%d", i+1), 0, 1, m.ext[i], params.Label(fmt.Sprintf("ext %d", i+1))))
	}
	return ps
}
