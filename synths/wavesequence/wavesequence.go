// Package wavesequence is a synth whose oscillator plays a sequence of waves: every step has a wave (a table and a position in it), a
// pitch, a level and a length in sixteenths of the tempo, and the steps follow each other, with a crossfade of their own between. See
// docs/synths/wavesequence.md
package wavesequence

import (
	"math"
	"math/rand/v2"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/envelope"
	"github.com/almerlucke/psalm/blocks/expression"
	"github.com/almerlucke/psalm/blocks/filters/svf"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/blocks/sine"
	"github.com/almerlucke/psalm/modules/poly"
	"github.com/almerlucke/psalm/synths/wavetable"
)

// MaxSteps is the most steps of a sequence
const MaxSteps = 32

// MaxUnison is the largest number of unison oscillators
const MaxUnison = 7

// Mode is how the steps follow each other
type Mode int

const (
	Loop     Mode = iota // the last step goes to the first
	OneShot              // the last step is held
	PingPong             // there and back, the ends played once
	numModes
)

// Modes are the names of the modes, by number
var Modes = []string{"loop", "one shot", "ping pong"}

// Step is one wave of the sequence
type Step struct {
	Table     int     // which of Config.Tables
	Position  float64 // 0-1, the frame of that table
	Semitones float64 // from the note
	Level     float64 // 0-1, 0 is a rest
	Length    float64 // in sixteenths of a beat (0 takes 1)
	Fade      float64 // 0-1, the part of the step at its end spent crossing to the next (0 is a hard cut)
	Motion    float64 // 0-1, the value of the source Motion of the matrix while the step sounds (it glides to the next step's over the crossfade)
}

// S makes a step at the level 1
func S(table int, position, semitones, length, fade float64) Step {
	return Step{Table: table, Position: position, Semitones: semitones, Level: 1, Length: length, Fade: fade}
}

// Config describes a voice
type Config struct {
	NumChannels int

	Tables []*wavetable.Table `json:"-"` // (a saved preset keeps them in its own way: see Marshal)
	Steps  []Step             // up to MaxSteps (32); an editor shows (and sends back) the first 16 (EditSteps), so a preset keeps to 16 of the first sequence and 8 of the second
	Count  int                // how many of Steps play (0 is all): what the editor sets, so steps that are not played keep what they were given
	// TableNames name the Tables, for an editor (empty: numbered)
	TableNames []string
	// TableSpecs say where each table came from (see ResolveTable: a generated table, or a wav file), so that a saved preset can name them and not hold
	// them; a table with no spec is saved as its samples
	TableSpecs []string
	Mode       Mode
	Rate       float64 // a factor of the speed of all the steps (0 is 1)

	// A second sequence, played with the first (at its own pace: sequences of different lengths drift against each other, and come back after the
	// least common multiple of the two). It has no steps until StepsB is set; it reads the same Tables, and is mixed in at LevelB
	StepsB []Step
	CountB int // how many of StepsB play (0 is all)
	ModeB  Mode
	RateB  float64 // its speed against the first (0 is 1): 1.5 makes it a fifth faster
	LevelB float64 // 0-1, how much of it is mixed in (0 is none; at 0 it stands still, and starts at its first step when it comes in)

	// Position moves every step through its table (added to the position of the step, 0 to 1 in all)
	Position float64
	// PosEnv is the third envelope: it moves the position as the note goes, by PosEnvAmount (-1 to 1, of the whole table) at its full. It is also the
	// source Position env of the matrix. It runs with every note (one more envelope for each voice), but moves nothing when the amount is 0 and no slot uses it
	PosEnv       adsr.Setting
	PosEnvAmount float64

	// Unison stacks the oscillator in 1-7 (0 is 1), spread over Detune cents, over the stereo width Spread
	Unison int
	Detune float64 // cents between the lowest and highest unison oscillator
	Spread float64 // 0-1, stereo width of the unison oscillators

	// Two LFOs (sines) for the sources LFO 1 and LFO 2 of the matrix; they run only when a slot uses them
	LFO1Rate float64 // Hz (0 is 1 Hz)
	LFO2Rate float64 // Hz (0 is 1 Hz)

	// The matrix: a source to a destination (see Dests) over an amount
	Mods [modmatrix.Slots]modmatrix.Slot
	// Ext are the values 0-1 of the matrix's sources Ext 1 to 4 (cabled in on InExt1...)
	Ext [modmatrix.Exts]float64

	// Filter
	Filter          bool
	Cutoff          float64 // Hz
	Resonance       float64 // 0-1
	FilterEnvAmount float64 // octaves added to the cutoff at full filter envelope
	KeyTrack        float64 // 0-1, how much the cutoff follows the pitch (relative to middle C)

	Level float64 // output level (0 is treated as 1)

	// Envelopes (durations in milliseconds)
	FilterEnv adsr.Setting
	AmpEnv    adsr.Setting
}

// DefaultConfig is a sequence of one step: a plain wave, with a low pass filter
func DefaultConfig() Config {
	return Config{
		NumChannels: psalm.Stereo,
		Tables:      []*wavetable.Table{wavetable.Basic()},
		Steps:       []Step{S(0, 0, 0, 4, 0)},
		Unison:      1,
		Detune:      20,
		Spread:      0.7,
		Filter:      true,
		Cutoff:      8000,
		Resonance:   0.2,
		KeyTrack:    0.5,
		Level:       0.6,
		FilterEnv:   *adsr.NewSetting(1.0, 5.0, 0.3, 300.0, 1.0, 300.0),
		AmpEnv:      *adsr.NewSetting(1.0, 5.0, 0.8, 300.0, 1.0, 300.0),
		PosEnv:      *adsr.NewSetting(1.0, 5.0, 0.5, 600.0, 1.0, 300.0),
	}
}

const middleC = 261.6255653005986

// The destinations of the matrix (see Dests), by number
const (
	dPosition = iota
	dCutoff
	dResonance
	dPitch
	dDetune
	dSpread
	dLevel
	dRate
	dLevelB
	dRateB
	dLFO1Rate
	dLFO2Rate
	numDests
)

// Dests are the settings the matrix of a voice moves ("rate" is the speed of both sequences, "rate b" only the second's, on top of it; the LFO
// rates are moved a sample late, as in the wavetable synth): by their keys, with how far a full source moves them (octaves for the cutoff, semitones for
// the pitch, cents for the detune, octaves of speed for the rate, the setting itself for the rest)
var Dests = []modmatrix.Dest{
	dPosition:  {Key: "position", Label: "position", Span: 1},
	dCutoff:    {Key: "cutoff", Label: "cutoff", Span: 6},
	dResonance: {Key: "resonance", Label: "resonance", Span: 1},
	dPitch:     {Key: "pitch", Label: "pitch", Span: 24},
	dDetune:    {Key: "detune", Label: "detune", Span: 100},
	dSpread:    {Key: "spread", Label: "spread", Span: 1},
	dLevel:     {Key: "level", Label: "level", Span: 1},
	dRate:      {Key: "rate", Label: "rate", Span: 2},
	dLevelB:    {Key: "levelB", Label: "level b", Span: 1},
	dRateB:     {Key: "rateB", Label: "rate b", Span: 2},
	dLFO1Rate:  {Key: "lfo1Rate", Label: "lfo 1 rate", Span: 3},
	dLFO2Rate:  {Key: "lfo2Rate", Label: "lfo 2 rate", Span: 3},
}

// The value inputs of a voice: 1 to 3 set the position, the cutoff and the resonance (the value is taken as it comes, once for a buffer, without a glide: a
// cabled LFO is better on a slot of the matrix, which moves them for each sample), 5 to 8 the values of the matrix (Ext 1 to 4) that a slot
// can move any setting by
const (
	InPosition  = 1
	InCutoff    = 2
	InResonance = 3
	InExt1      = 5 // to InExt1+3
)

// filterUpdate is the interval in samples at which the filter coefficients are recalculated
const filterUpdate = 4

// sourceGlide is how long the sources of the steps (the place in the step, the step number, the motion) take to get where they go, in seconds (a
// third of it): the place in the step falls from 1 to 0 in one sample at the end of every step, and a filter or a pitch moved by that jump
// snaps, and ticks at every step. This turns the jump into a ramp of a few milliseconds, and the pluck it makes is still a pluck
const sourceGlide = 0.004

// declick is the shortest crossfade between two steps, in seconds: a hard cut is this long, which is still a cut to the ear and is no tick
const declick = 0.001

// Voice is one voice: one note at a time
type Voice struct {
	*psalm.Module
	cfg       Config
	ampEnv    *adsr.ADSR
	filterEnv *adsr.ADSR
	posEnv    *adsr.ADSR
	filters   [2]*svf.SVF // two when the unison makes the two channels differ, else the first is copied
	filterOn  bool        // the filter was on in the buffer before
	expr      expression.Expression
	mods      *modmatrix.Matrix

	frequency float64
	a, b      seq        // the first sequence and the second
	sources   [4]float64 // the step position, the step number and the motion of each sequence, as the matrix has them (they glide: see sourceGlide)
	sourcesOn bool       // they have a value from the sample before (a note starts them at where they are)
	twoOn     bool       // the second filter was in use in the buffer before
	randomOn  bool       // a slot used the random source before
	lfo1Phase float64
	lfo2Phase float64
	velocity  float64 // the amplitude of the note
	random    float64 // a random value for the note, -1 to 1
	count     int
	waitSamps int
}

// New makes a voice
func New(cfg Config) *Voice {
	if cfg.NumChannels == 0 {
		cfg.NumChannels = psalm.Stereo
	}
	cfg.Detune, cfg.Spread = max(0, cfg.Detune), max(0, min(cfg.Spread, 1))
	cfg.StepsB = own(cfg.StepsB)
	cfg.Steps = own(cfg.Steps) // its own copy: the voices of a poly do not share what a caller edits
	v := &Voice{
		Module:    psalm.NewModule(nil, []int{cfg.NumChannels}),
		a:         seq{speed: 1, dir: 1},
		b:         seq{speed: 1, dir: 1},
		cfg:       cfg,
		frequency: middleC,
	}
	sr := v.Config().SampleRate
	v.ampEnv = adsr.New(&v.cfg.AmpEnv, adsr.NoteOff, sr)
	v.filterEnv = adsr.New(&v.cfg.FilterEnv, adsr.NoteOff, sr)
	v.posEnv = adsr.New(&v.cfg.PosEnv, adsr.NoteOff, sr)
	for c := range v.filters {
		v.filters[c] = svf.New(cfg.Cutoff, cfg.Resonance, sr)
	}
	v.mods = modmatrix.NewSteps(Dests)
	for i, sl := range cfg.Mods {
		v.mods.Set(i, sl)
	}
	for i, e := range cfg.Ext {
		v.mods.SetExt(i, e)
	}
	v.SetSelf(v)
	return v
}

// SetFrequency sets the pitch of the note in Hz
func (v *Voice) SetFrequency(frequency float64) { v.frequency = frequency }

// SetPitch sets the pitch of the note as a MIDI note
func (v *Voice) SetPitch(pitch float64) { v.SetFrequency(440.0 * math.Pow(2.0, (pitch-69.0)/12.0)) }

// ReceiveMessage changes the settings of the voice (the names are those of the wavetable synth where there is one)
func (v *Voice) ReceiveMessage(msg psalm.Message) {
	v.expr.Receive(msg)
	v.mods.Receive(msg)
	for i := range v.cfg.Mods {
		v.cfg.Mods[i] = v.mods.Slot(i)
	}
	for i := range v.cfg.Ext {
		v.cfg.Ext[i] = v.mods.Ext(i)
	}
	if u := v.mods.Uses(modmatrix.Random); u != v.randomOn { // a slot of the random source came in (or went) while the voice sounds: it has a value at once
		v.randomOn = u
		if u {
			v.random = v.Rand().Float64()*2 - 1
		}
	}
	envelope.Receive(msg, "amp", &v.cfg.AmpEnv)
	envelope.Receive(msg, "filter", &v.cfg.FilterEnv)
	envelope.Receive(msg, "pos", &v.cfg.PosEnv)
	cfg := &v.cfg
	msg.IfIntVal("unison", func(n int) { cfg.Unison = max(1, min(n, MaxUnison)) }) // (first: a sequence that comes in is seeded for it)
	if t, ok := msg["tables"].([]*wavetable.Table); ok && len(t) > 0 {
		cfg.Tables = t
		cfg.TableSpecs = nil // (these tables are not the ones the specs name: a saved preset holds their samples)
		cfg.TableNames = nil // (the old names are of the old tables: the editor numbers the new)
	}
	if s, ok := msg["steps"].([]Step); ok && len(s) > 0 {
		cfg.Steps, cfg.Count = own(s), 0 // its own copy: the voices of a poly do not share what a caller edits
		v.a.idx = min(v.a.idx, len(cfg.Steps)-1)
	}
	if s, ok := msg["stepsB"].([]Step); ok { // none: the second sequence is off
		wasOff := len(cfg.StepsB) == 0
		cfg.StepsB, cfg.CountB = own(s), 0
		if wasOff && len(cfg.StepsB) > 0 { // it comes in while a note sounds: from its first step, not from what it was left at
			v.b.restart(true, max(1, min(cfg.Unison, MaxUnison)), v.Rand)
		}
		v.b.idx = min(v.b.idx, max(0, len(cfg.StepsB)-1))
	}
	v.stepMessages(msg)
	msg.IfIntVal("modeB", func(m int) { cfg.ModeB = Mode(max(0, min(m, int(numModes)-1))) })
	msg.IfFltVal("rateB", func(f float64) { cfg.RateB = max(0, f) })
	msg.IfFltVal("levelB", func(f float64) { cfg.LevelB = max(0, min(f, 1)) })
	msg.IfIntVal("mode", func(m int) { cfg.Mode = Mode(max(0, min(m, int(numModes)-1))) })
	msg.IfFltVal("rate", func(f float64) { cfg.Rate = max(0, f) })
	msg.IfFltVal("position", func(f float64) { cfg.Position = f })
	msg.IfFltVal("detune", func(f float64) { cfg.Detune = max(0, f) })
	msg.IfFltVal("spread", func(f float64) { cfg.Spread = max(0, min(f, 1)) })
	msg.IfFltVal("lfo1Rate", func(f float64) { cfg.LFO1Rate = f })
	msg.IfFltVal("lfo2Rate", func(f float64) { cfg.LFO2Rate = f })
	msg.IfFltVal("filter", func(f float64) { cfg.Filter = f >= 0.5 })
	msg.IfFltVal("cutoff", func(f float64) { cfg.Cutoff = f })
	msg.IfFltVal("resonance", func(f float64) { cfg.Resonance = f })
	msg.IfFltVal("filterEnvAmount", func(f float64) { cfg.FilterEnvAmount = f })
	msg.IfFltVal("posEnvAmount", func(f float64) { cfg.PosEnvAmount = max(-1, min(f, 1)) })
	msg.IfFltVal("keyTrack", func(f float64) { cfg.KeyTrack = f })
	msg.IfFltVal("level", func(f float64) { cfg.Level = f })
	msg.IfFltVal("frequency", v.SetFrequency)
	msg.IfFltVal("pitch", v.SetPitch)
}

// Receive takes a message, or a value, on an input
func (v *Voice) Receive(value any, index int) {
	if msg, ok := psalm.MsgVal(value); ok {
		v.ReceiveMessage(msg)
		return
	}
	f := psalm.FltVal[float64](value)
	switch index {
	case InPosition:
		v.cfg.Position = f
	case InCutoff:
		v.cfg.Cutoff = f
	case InResonance:
		v.cfg.Resonance = f
	case InExt1, InExt1 + 1, InExt1 + 2, InExt1 + 3:
		v.mods.SetExt(index-InExt1, f)
		v.cfg.Ext[index-InExt1] = v.mods.Ext(index - InExt1)
	}
}

// NoteOn starts a note that lasts until NoteOff
func (v *Voice) NoteOn(amplitude float64, message psalm.Message, tick psalm.CtrlTick, _ psalm.Config) {
	v.note(adsr.NoteOff, 0.0, amplitude, message, tick)
}

// Note starts a note of a duration in seconds
func (v *Voice) Note(duration float64, amplitude float64, message psalm.Message, tick psalm.CtrlTick, _ psalm.Config) {
	v.note(adsr.Duration, duration, amplitude, message, tick)
}

func (v *Voice) note(mode adsr.ReleaseMode, duration float64, amplitude float64, message psalm.Message, tick psalm.CtrlTick) {
	wasActive := v.IsActive()
	v.ReceiveMessage(message)
	v.waitSamps = tick.SampleOffset
	v.velocity = amplitude
	// drawn only when a slot uses it: a voice that doesn't keeps the random stream it had
	if v.mods.Uses(modmatrix.Random) {
		v.random = v.Rand().Float64()*2 - 1
	}
	// a note starts the sequences again, at their first step; the phase goes on only for a voice that still sounds (a restart at 0 would step)
	nu := max(1, min(v.cfg.Unison, MaxUnison))
	v.sourcesOn = false
	v.a.restart(!wasActive, nu, v.Rand)
	if len(v.cfg.StepsB) > 0 { // (a voice without a second sequence draws no more random numbers than it did)
		v.b.restart(!wasActive, nu, v.Rand)
	}
	if !wasActive { // (the motion lane starts at the first step, not at 0)
		if st := playing(v.cfg.Steps, v.cfg.Count); len(st) > 0 {
			v.a.motion = st[0].Motion
		}
		if st := playing(v.cfg.StepsB, v.cfg.CountB); len(st) > 0 {
			v.b.motion = st[0].Motion
		}
		v.lfo1Phase, v.lfo2Phase, v.count = 0, 0, 0
		for _, f := range v.filters {
			f.Clear()
		}
	}
	ms := duration * 1000.0
	v.ampEnv.TriggerFull(ms, amplitude, &v.cfg.AmpEnv, mode)
	v.filterEnv.TriggerFull(ms, 1.0, &v.cfg.FilterEnv, mode)
	v.posEnv.TriggerFull(ms, 1.0, &v.cfg.PosEnv, mode)
}

// NoteOff releases the note
func (v *Voice) NoteOff() {
	v.ampEnv.Release()
	v.filterEnv.Release()
	v.posEnv.Release()
}

// Clear silences the voice
func (v *Voice) Clear() {
	v.ampEnv.Clear()
	v.filterEnv.Clear()
	v.posEnv.Clear()
	v.Output(0).Clear()
}

// IsActive tells whether the voice sounds
func (v *Voice) IsActive() bool { return !v.ampEnv.Done() }

// seq is one sequence of steps: where it is, and the waves it reads
type seq struct {
	idx      int                // the step that sounds
	dir      int                // 1 forward, -1 back (ping pong)
	pos      float64            // samples into the step
	speed    float64            // the speed of the steps at the sample before (the rate of the matrix)
	phases   [MaxUnison]float64 // the wave of the step, an oscillator of the unison each
	phasesN  [MaxUnison]float64 // the wave of the next step, during a crossfade
	fading   bool
	fadeFrom float64 // where in the step the crossfade began, and how long it is (set when it begins, so a rate that moves does not move it)
	fadeLen  float64
	motion   float64 // the value of the motion lane now
	toFirst  bool    // the crossfade that runs goes to the first step (it began with a note on a voice that sounds)
	jump     bool    // a note came to a voice that sounds: the sequence goes to its first step through a short crossfade
	readA    reader  // the wave of the step that sounds
	readB    reader  // the wave of the next step, during a crossfade
}

// restart starts the sequence at its first step; fresh gives the unison oscillators phases of their own (a voice that sounds goes on with the
// phases it has)
func (q *seq) restart(fresh bool, nu int, rnd func() *rand.Rand) {
	if !fresh { // a voice that still sounds does not jump to the first step: it crossfades there (a millisecond), from the wave it is on
		q.jump = true
		return
	}
	q.idx, q.dir, q.pos, q.fading, q.speed, q.jump, q.toFirst = 0, 1, 0, false, 1, false, false
	// unison oscillators start at random phases so they don't start out as one loud wave
	for u := range q.phases {
		q.phases[u] = 0
		if u > 0 && u < nu { // (no random numbers for oscillators that are not there)
			q.phases[u] = rnd().Float64()
		}
	}
	q.phasesN = q.phases
}

// next is the step that follows the one that sounds, and the direction then; ok is false when there is none (the last step of a one shot)
func (q *seq) next(steps []Step, mode Mode) (idx, dir int, ok bool) {
	n := len(steps)
	switch mode {
	case OneShot:
		return q.idx + 1, 1, q.idx+1 < n
	case PingPong:
		if n < 2 { // one step: it plays again, as a loop of one does
			return 0, 1, true
		}
		if q.dir > 0 && q.idx+1 >= n {
			return n - 2, -1, true
		}
		if q.dir < 0 && q.idx-1 < 0 {
			return 1, 1, true
		}
		return q.idx + q.dir, q.dir, true
	}
	return (q.idx + 1) % n, 1, true
}

// reader keeps the place of a table that a wave reads (see wavetable.Reader), found again only when the table, the position or the pitch change
type reader struct {
	table *wavetable.Table
	pos   float64
	inc   float64
	r     wavetable.Reader
}

func (rd *reader) read(t *wavetable.Table, pos, inc, phase float64) float64 {
	if rd.table != t || rd.pos != pos || rd.inc != inc {
		rd.table, rd.pos, rd.inc, rd.r = t, pos, inc, t.Reader(pos, inc)
	}
	return rd.r.Read(phase)
}

// table is the table of a step, nil when there is none to read or the step is a rest
func (v *Voice) table(s *Step) *wavetable.Table {
	if s.Level <= 0 || len(v.cfg.Tables) == 0 {
		return nil
	}
	return v.cfg.Tables[max(0, min(s.Table, len(v.cfg.Tables)-1))]
}

// unison fills the detune ratios and the gains of n unison oscillators, spread evenly: the sum keeps the level of one oscillator
func unison(n int, detune, spread float64, stereo bool, ratios, gainL, gainR *[MaxUnison]float64) {
	norm := 1.0 / math.Sqrt(float64(n))
	for u := range n {
		offset := 0.0
		if n > 1 {
			offset = float64(u)/float64(n-1) - 0.5
		}
		ratios[u] = math.Exp2(offset * detune / 1200.0)
		pan := 0.5 + offset*spread
		gainL[u] = math.Cos(pan*math.Pi/2) * math.Sqrt2 * norm
		gainR[u] = math.Sin(pan*math.Pi/2) * math.Sqrt2 * norm
		if !stereo {
			gainL[u] = norm
		}
	}
}

// bed is what the sequences read in a sample, the same for both: the pitch, the unison and the place in the tables
type bed struct {
	sr, sixteenth, inc0, posOff float64
	nu                          int
	ratios, gainL, gainR        *[MaxUnison]float64
}

// stepLength is how many samples a step lasts at a speed
func (b *bed) stepLength(s *Step, speed float64) float64 {
	l := s.Length
	if l <= 0 { // not set: a sixteenth
		l = 1
	}
	return max(1, l*b.sixteenth/speed)
}

// run plays a sample of a sequence (at a speed: 1 is as written) and returns the left and right of it
func (v *Voice) run(q *seq, steps []Step, mode Mode, b *bed, speed float64) (xl, xr float64) {
	if q.idx >= len(steps) {
		q.idx = 0
	}
	var (
		nu     = b.nu
		ratios = b.ratios
		gainL  = b.gainL
		gainR  = b.gainR
		step   = &steps[q.idx]
		n      = b.stepLength(step, speed)
		sr     = b.sr
	)
	q.speed = speed
	q.motion = step.Motion

	// the wave of the step, through the unison
	tbl := v.table(step)
	ratioA := math.Exp2(step.Semitones / 12) // the pitch of the step
	if tbl != nil {
		posA := max(0, min(step.Position+b.posOff, 1))
		incTop := b.inc0 * ratios[nu-1] * ratioA // the highest unison oscillator picks the band limited level for all
		for u := range nu {
			x := step.Level * q.readA.read(tbl, posA, incTop, q.phases[u])
			xl += x * gainL[u]
			xr += x * gainR[u]
		}
	}
	for u := range nu {
		q.phases[u] += b.inc0 * ratios[u] * ratioA
		q.phases[u] -= math.Floor(q.phases[u])
	}

	// the end of a step is a crossfade of at least a millisecond, so a cut (and a rest, a step at the level 0) cannot tick
	nidx, ndir, more := q.next(steps, mode)
	if q.toFirst || (q.jump && !q.fading) { // the first step is next, whatever the mode (a crossfade that runs goes on to its step first: a new one begins after it)
		nidx, ndir, more = 0, 1, true
	}
	// a crossfade begins when the step is its fade from its end, and is never shorter than a millisecond (the shortest a step of its own length
	// allows). A rate that rises in the step may put the end before the place it is at: the crossfade then begins at once, and runs its
	// length. Once it began the rate does not move it
	end := n
	if more && !q.fading {
		m := min(declick*sr, n/2)
		end = max(n, q.pos+m)
		if q.jump || q.pos >= end-max(min(step.Fade, 1)*end, min(declick*sr, end/2)) {
			q.fading, q.fadeFrom, q.fadeLen = true, q.pos, max(end-q.pos, 1)
			if q.jump {
				q.fadeLen = max(declick*sr, 1)
				q.toFirst, q.jump = true, false
			}
			q.phasesN = q.phases
			for u := range nu { // (the phases moved on by a sample just above)
				q.phasesN[u] -= b.inc0 * ratios[u] * ratioA
				q.phasesN[u] -= math.Floor(q.phasesN[u])
			}
		}
	}
	if q.fading && !more { // the mode changed to a one shot in the crossfade out of the last step: there is no step to fade to
		q.fading = false
	}
	if q.fading {
		end = q.fadeFrom + q.fadeLen
		next := &steps[nidx]
		ratioB := math.Exp2(next.Semitones / 12)
		var yl, yr float64
		if tb := v.table(next); tb != nil {
			posB := max(0, min(next.Position+b.posOff, 1))
			incTop := b.inc0 * ratios[nu-1] * ratioB
			for u := range nu {
				y := next.Level * q.readB.read(tb, posB, incTop, q.phasesN[u])
				yl += y * gainL[u]
				yr += y * gainR[u]
			}
		}
		for u := range nu {
			q.phasesN[u] += b.inc0 * ratios[u] * ratioB
			q.phasesN[u] -= math.Floor(q.phasesN[u])
		}
		p := min(1, (q.pos-q.fadeFrom)/q.fadeLen)
		q.motion += (next.Motion - step.Motion) * p
		if step.Table == next.Table && step.Semitones == next.Semitones {
			xl += (yl - xl) * p // one wave at one pitch, two positions of it: the two are alike, and a linear fade keeps the level
			xr += (yr - xr) * p
		} else {
			c, s := math.Cos(p*math.Pi/2), math.Sin(p*math.Pi/2) // unlike waves: equal power
			xl, xr = xl*c+yl*s, xr*c+yr*s
		}
	}
	q.pos++
	if q.pos >= end {
		if more {
			if q.fading { // (a step too short for the crossfade to begin has no next wave to take the phases from)
				q.phases = q.phasesN
			}
			// the leftover of the step goes on into the next; a leftover longer than that (the tempo rose sharply in a long step) starts the
			// next step at its beginning, and does not eat steps a sample each
			left := q.pos - end
			if left >= b.stepLength(&steps[nidx], speed) || q.toFirst {
				left = 0
			}
			q.toFirst = false
			q.idx, q.dir, q.pos, q.fading = nidx, ndir, left, false
		} else {
			q.pos = n // the last step of a one shot is held
		}
	}
	return
}

// own is a copy of the steps with room for all of MaxSteps, so that the voices of a poly do not share what a caller edits, and a step that comes in by a
// field message fits (it allocates once for a "steps" message, not for each step edited)
func own(steps []Step) []Step {
	return append(make([]Step, 0, MaxSteps), steps[:min(len(steps), MaxSteps)]...)
}

// playing is the steps that play: the first count of them (all when count is 0)
func playing(steps []Step, count int) []Step {
	if count > 0 && count < len(steps) {
		return steps[:count]
	}
	return steps
}

// Synthesize renders a buffer
func (v *Voice) Synthesize() {
	outSocket := v.Output(0)
	outSocket.Clear()
	stepsA, stepsB := playing(v.cfg.Steps, v.cfg.Count), playing(v.cfg.StepsB, v.cfg.CountB)
	if v.ampEnv.Done() || len(stepsA) == 0 {
		return
	}
	var (
		cfg     = &v.cfg
		sr      = v.Config().SampleRate
		outs    = outSocket.Channels
		bufSize = v.Frames()
		stereo  = len(outs) > 1
		level   = cfg.Level
		bpm     = v.BPM() // the tempo of the patch now, not when the voice was made
		rate    = cfg.Rate
		rateB   = cfg.RateB
		res     = max(0, min(cfg.Resonance, 1))
		mods    = v.mods
		modded  = mods.Active()
		nu      = max(1, min(cfg.Unison, MaxUnison))
		hasB    = len(stepsB) > 0
	)
	if rate <= 0 {
		rate = 1
	}
	if rateB <= 0 {
		rateB = 1
	}
	if level == 0 {
		level = 1
	}
	if bpm <= 0 {
		bpm = 120
	}
	var ratios, gainL, gainR [MaxUnison]float64
	bd := bed{sr: sr, sixteenth: 60 / bpm / 4 * sr / rate, nu: nu, ratios: &ratios, gainL: &gainL, gainR: &gainR}
	unison(nu, cfg.Detune, cfg.Spread, stereo, &ratios, &gainL, &gainR)
	unisonModded := modded && (mods.Targets(dDetune) || mods.Targets(dSpread))
	rateModded := modded && mods.Targets(dRate)
	rateBModded := modded && mods.Targets(dRateB)
	levelBModded := modded && mods.Targets(dLevelB)
	lfo1Active := mods.Uses(modmatrix.LFO1) || mods.Targets(dLFO1Rate)
	lfo2Active := mods.Uses(modmatrix.LFO2) || mods.Targets(dLFO2Rate)
	lfo1Rate, lfo2Rate := orOneF(cfg.LFO1Rate), orOneF(cfg.LFO2Rate)
	if modded {
		mods.Values[modmatrix.Velocity] = v.velocity
		mods.Values[modmatrix.Random] = v.random
	}
	keyUsed := mods.Uses(modmatrix.Key)
	keyFreq := 0.0 // the pitch the Key source was worked out for
	twoFilters := stereo && nu > 1
	glideCoef := 1 - math.Exp(-1/(sourceGlide*sr))
	if !modded {
		v.sourcesOn = false // a slot that is switched on later starts the sources where they are
	}
	if v.a.idx >= len(stepsA) {
		v.a.idx = 0
	}

	for i := range bufSize {
		if i < v.waitSamps {
			continue
		}
		amp := v.ampEnv.Generate()
		fenv := v.filterEnv.Generate()
		penv := v.posEnv.Generate() // (it always runs: an amount that comes in while a note sounds meets the envelope the note is in, not a new attack)

		// the matrix: the sources of this sample, and what each destination is moved by
		speed, speedB := 1.0, rateB
		if modded {
			var l1, l2 float64
			if lfo1Active {
				l1 = sine.Cycle(v.lfo1Phase)
				v.lfo1Phase += lfo1Rate * math.Exp2(mods.Mod(dLFO1Rate)) / sr
				v.lfo1Phase -= math.Floor(v.lfo1Phase)
			}
			if lfo2Active {
				l2 = sine.Cycle(v.lfo2Phase)
				v.lfo2Phase += lfo2Rate * math.Exp2(mods.Mod(dLFO2Rate)) / sr
				v.lfo2Phase -= math.Floor(v.lfo2Phase)
			}
			mv := &mods.Values
			mv[modmatrix.FilterEnv], mv[modmatrix.AmpEnv] = fenv, amp
			mv[modmatrix.LFO1], mv[modmatrix.LFO2] = l1, l2
			mv[modmatrix.Wheel] = v.expr.Wheel()
			if keyUsed && v.frequency != keyFreq {
				keyFreq = v.frequency
				mv[modmatrix.Key] = max(-1, min(math.Log2(keyFreq/middleC)/5, 1))
			}
			// the place in the first sequence, glided
			raw := [4]float64{min(1, v.a.pos/bd.stepLength(&stepsA[v.a.idx], v.a.speed)), 0, v.a.motion, 0}
			if n := len(stepsA); n > 1 {
				raw[1] = float64(v.a.idx) / float64(n-1)
			}
			if hasB {
				raw[3] = v.b.motion
			}
			if !v.sourcesOn {
				v.sources, v.sourcesOn = raw, true
			}
			for k := range raw {
				v.sources[k] += (raw[k] - v.sources[k]) * glideCoef
			}
			mv[modmatrix.StepPos], mv[modmatrix.StepNum], mv[modmatrix.Motion], mv[modmatrix.MotionB] = v.sources[0], v.sources[1], v.sources[2], v.sources[3]
			mv[modmatrix.PosEnv] = penv
			mods.Eval(sr)
			if rateModded {
				speed = math.Exp2(mods.Mod(dRate))
				speedB *= speed
			}
			if rateBModded {
				speedB *= math.Exp2(mods.Mod(dRateB))
			}
		}

		// pitch: the note, the bend, the matrix
		v.expr.Tick(sr)
		freq := v.frequency * v.expr.Ratio()
		if modded {
			if m := mods.Mod(dPitch); m != 0 {
				freq *= math.Exp2(m / 12)
			}
		}
		bd.inc0 = freq / sr
		if unisonModded {
			unison(nu, max(0, cfg.Detune+mods.Mod(dDetune)), max(0, min(cfg.Spread+mods.Mod(dSpread), 1)), stereo, &ratios, &gainL, &gainR)
		}
		bd.posOff = cfg.Position + mods.Mod(dPosition) + 0.6*v.expr.Wheel() + cfg.PosEnvAmount*penv

		xl, xr := v.run(&v.a, stepsA, cfg.Mode, &bd, speed)
		if hasB {
			lb := cfg.LevelB
			if levelBModded {
				lb += mods.Mod(dLevelB)
			}
			// it runs while it is silent when the matrix moves its level (it keeps its place: it comes back where it would be)
			if lb = max(0, min(lb, 1)); lb > 0 || levelBModded {
				bl, br := v.run(&v.b, stepsB, cfg.ModeB, &bd, speedB)
				xl += bl * lb
				xr += br * lb
			}
		}

		if cfg.Filter {
			if !v.filterOn { // switched on while the voice sounds: from clean filters, with the coefficients at once
				for _, f := range v.filters {
					f.Clear()
				}
				v.count, v.filterOn = 0, true
			}
			if twoFilters && !v.twoOn { // the second filter comes in (a unison switched on in a stereo voice): from clean, with its coefficients at once
				v.filters[1].Clear()
				v.count = 0
			}
			v.twoOn = twoFilters
			if v.count == 0 {
				fc := cfg.Cutoff * math.Pow(v.frequency/middleC, cfg.KeyTrack) * math.Exp2(cfg.FilterEnvAmount*fenv+1.5*v.expr.Wheel()+mods.Mod(dCutoff))
				fc = max(20, min(fc, sr*0.45))
				rr := max(0, min(res+mods.Mod(dResonance), 1))
				v.filters[0].Set(fc, rr)
				if twoFilters {
					v.filters[1].Set(fc, rr)
				}
			}
			v.count = (v.count + 1) % filterUpdate
			xl = v.filters[0].Process(xl, svf.LowPass)
			if twoFilters {
				xr = v.filters[1].Process(xr, svf.LowPass)
			} else {
				xr = xl
			}
		} else {
			v.filterOn, v.twoOn = false, false
		}
		g := amp * max(0, level+mods.Mod(dLevel))
		outs[0][i] = float32(xl * g)
		if stereo {
			outs[1][i] = float32(xr * g)
		}
	}
	v.waitSamps = 0
}

func orOneF(f float64) float64 {
	if f <= 0 {
		return 1
	}
	return f
}

// NewPoly makes a polyphonic synth of voices
func NewPoly(cfg Config, numVoices int) *poly.Poly[*Voice] {
	if cfg.NumChannels == 0 {
		cfg.NumChannels = psalm.Stereo
	}
	voices := make([]*Voice, numVoices)
	for i := range voices {
		voices[i] = New(cfg)
	}
	return poly.New[*Voice](cfg.NumChannels, voices)
}
