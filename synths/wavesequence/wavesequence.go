// Package wavesequence is a synth whose oscillator plays a sequence of waves: every step has a wave (a table and a position in it), a
// pitch, a level and a length in sixteenths of the tempo, and the steps follow each other, with a crossfade of their own between. See
// docs/synths/wavesequence.md
package wavesequence

import (
	"math"
	"slices"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/envelope"
	"github.com/almerlucke/psalm/blocks/filters/svf"
	"github.com/almerlucke/psalm/modules/poly"
	"github.com/almerlucke/psalm/synths/wavetable"
)

// MaxSteps is the most steps of a sequence
const MaxSteps = 32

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
}

// S makes a step at the level 1
func S(table int, position, semitones, length, fade float64) Step {
	return Step{Table: table, Position: position, Semitones: semitones, Level: 1, Length: length, Fade: fade}
}

// Config describes a voice
type Config struct {
	NumChannels int

	Tables []*wavetable.Table
	Steps  []Step
	Mode   Mode
	Rate   float64 // a factor of the speed of all the steps (0 is 1)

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
		Filter:      true,
		Cutoff:      8000,
		Resonance:   0.2,
		KeyTrack:    0.5,
		Level:       0.6,
		FilterEnv:   *adsr.NewSetting(1.0, 5.0, 0.3, 300.0, 1.0, 300.0),
		AmpEnv:      *adsr.NewSetting(1.0, 5.0, 0.8, 300.0, 1.0, 300.0),
	}
}

const middleC = 261.6255653005986

// declick is the shortest crossfade between two steps, in seconds: a hard cut is this long, which is still a cut to the ear and is no tick
const declick = 0.001

// filterUpdate is the interval in samples at which the filter coefficients are recalculated
const filterUpdate = 4

// Voice is one voice: one note at a time
type Voice struct {
	*psalm.Module
	cfg       Config
	ampEnv    *adsr.ADSR
	filterEnv *adsr.ADSR
	filter    *svf.SVF // the signal is mono: one filter, copied to both channels
	filterOn  bool     // the filter was on in the buffer before

	frequency float64
	idx       int     // the step that sounds
	dir       int     // 1 forward, -1 back (ping pong)
	pos       float64 // samples into the step
	phase     float64 // the wave of the step
	phaseN    float64 // the wave of the next step, during a crossfade
	fading    bool
	count     int
	waitSamps int
}

// New makes a voice
func New(cfg Config) *Voice {
	if cfg.NumChannels == 0 {
		cfg.NumChannels = psalm.Stereo
	}
	cfg.Steps = slices.Clone(cfg.Steps[:min(len(cfg.Steps), MaxSteps)]) // its own copy: the voices of a poly do not share what a caller edits
	v := &Voice{
		Module:    psalm.NewModule(nil, []int{cfg.NumChannels}),
		cfg:       cfg,
		frequency: middleC,
		dir:       1,
	}
	sr := v.Config().SampleRate
	v.ampEnv = adsr.New(&v.cfg.AmpEnv, adsr.NoteOff, sr)
	v.filterEnv = adsr.New(&v.cfg.FilterEnv, adsr.NoteOff, sr)
	v.filter = svf.New(cfg.Cutoff, cfg.Resonance, sr)
	v.SetSelf(v)
	return v
}

// SetFrequency sets the pitch of the note in Hz
func (v *Voice) SetFrequency(frequency float64) { v.frequency = frequency }

// SetPitch sets the pitch of the note as a MIDI note
func (v *Voice) SetPitch(pitch float64) { v.SetFrequency(440.0 * math.Pow(2.0, (pitch-69.0)/12.0)) }

// ReceiveMessage changes the settings of the voice (the names are those of the wavetable synth where there is one)
func (v *Voice) ReceiveMessage(msg psalm.Message) {
	envelope.Receive(msg, "amp", &v.cfg.AmpEnv)
	envelope.Receive(msg, "filter", &v.cfg.FilterEnv)
	cfg := &v.cfg
	if t, ok := msg["tables"].([]*wavetable.Table); ok && len(t) > 0 {
		cfg.Tables = t
	}
	if s, ok := msg["steps"].([]Step); ok && len(s) > 0 {
		cfg.Steps = slices.Clone(s[:min(len(s), MaxSteps)]) // its own copy: the voices of a poly do not share what a caller edits
		v.idx = min(v.idx, len(cfg.Steps)-1)
	}
	msg.IfIntVal("mode", func(m int) { cfg.Mode = Mode(max(0, min(m, int(numModes)-1))) })
	msg.IfFltVal("rate", func(f float64) { cfg.Rate = max(0, f) })
	msg.IfFltVal("filter", func(f float64) { cfg.Filter = f >= 0.5 })
	msg.IfFltVal("cutoff", func(f float64) { cfg.Cutoff = f })
	msg.IfFltVal("resonance", func(f float64) { cfg.Resonance = f })
	msg.IfFltVal("filterEnvAmount", func(f float64) { cfg.FilterEnvAmount = f })
	msg.IfFltVal("keyTrack", func(f float64) { cfg.KeyTrack = f })
	msg.IfFltVal("level", func(f float64) { cfg.Level = f })
	msg.IfFltVal("frequency", v.SetFrequency)
	msg.IfFltVal("pitch", v.SetPitch)
}

// Receive takes a message on the input
func (v *Voice) Receive(value any, _ int) {
	if msg, ok := psalm.MsgVal(value); ok {
		v.ReceiveMessage(msg)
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
	// a note starts the sequence again, at its first step; the phase goes on only for a voice that still sounds (a restart at 0 would step)
	v.idx, v.dir, v.pos, v.fading = 0, 1, 0, false
	if !wasActive {
		v.phase, v.phaseN, v.count = 0, 0, 0
		v.filter.Clear()
	}
	ms := duration * 1000.0
	v.ampEnv.TriggerFull(ms, amplitude, &v.cfg.AmpEnv, mode)
	v.filterEnv.TriggerFull(ms, 1.0, &v.cfg.FilterEnv, mode)
}

// NoteOff releases the note
func (v *Voice) NoteOff() {
	v.ampEnv.Release()
	v.filterEnv.Release()
}

// Clear silences the voice
func (v *Voice) Clear() {
	v.ampEnv.Clear()
	v.filterEnv.Clear()
	v.Output(0).Clear()
}

// IsActive tells whether the voice sounds
func (v *Voice) IsActive() bool { return !v.ampEnv.Done() }

// next is the step that follows the one that sounds, and the direction then; ok is false when there is none (the last step of a one shot)
func (v *Voice) next() (idx, dir int, ok bool) {
	n := len(v.cfg.Steps)
	switch v.cfg.Mode {
	case OneShot:
		return v.idx + 1, 1, v.idx+1 < n
	case PingPong:
		if n < 2 {
			return 0, 1, false
		}
		if v.dir > 0 && v.idx+1 >= n {
			return n - 2, -1, true
		}
		if v.dir < 0 && v.idx-1 < 0 {
			return 1, 1, true
		}
		return v.idx + v.dir, v.dir, true
	}
	return (v.idx + 1) % n, 1, true
}

// wave reads the wave of a step at a phase; inc is the phase increment of the step (its own pitch)
func (v *Voice) wave(s *Step, phase, inc float64) float64 {
	if s.Level <= 0 || len(v.cfg.Tables) == 0 {
		return 0
	}
	t := v.cfg.Tables[max(0, min(s.Table, len(v.cfg.Tables)-1))]
	return s.Level * t.Sample(phase, s.Position, inc)
}

// Synthesize renders a buffer
func (v *Voice) Synthesize() {
	outSocket := v.Output(0)
	outSocket.Clear()
	if v.ampEnv.Done() || len(v.cfg.Steps) == 0 {
		return
	}
	var (
		cfg     = &v.cfg
		sr      = v.Config().SampleRate
		outs    = outSocket.Channels
		bufSize = v.Frames()
		stereo  = len(outs) > 1
		level   = cfg.Level
		inc     = v.frequency / sr
		bpm     = v.BPM() // the tempo of the patch now, not when the voice was made
		rate    = cfg.Rate
		res     = max(0, min(cfg.Resonance, 1))
	)
	if rate <= 0 {
		rate = 1
	}
	if level == 0 {
		level = 1
	}
	if bpm <= 0 {
		bpm = 120
	}
	sixteenth := 60 / bpm / 4 * sr / rate // samples
	length := func(s *Step) float64 {
		l := s.Length
		if l <= 0 { // not set: a sixteenth
			l = 1
		}
		return max(1, l*sixteenth)
	}
	if v.idx >= len(cfg.Steps) {
		v.idx = 0
	}

	for i := range bufSize {
		if i < v.waitSamps {
			continue
		}
		amp := v.ampEnv.Generate()
		fenv := v.filterEnv.Generate()
		step := &cfg.Steps[v.idx]
		n := length(step)

		incA := inc * math.Exp2(step.Semitones/12) // the pitch of the step
		x := v.wave(step, v.phase, incA)
		nidx, ndir, more := v.next()
		// the end of a step is a crossfade of at least a millisecond, so a cut (and a rest, a step at the level 0) cannot tick
		fadeLen := max(min(step.Fade, 1)*n, min(declick*sr, n/2))
		if more && v.pos >= n-fadeLen {
			if !v.fading { // the next wave starts where this one is
				v.fading, v.phaseN = true, v.phase
			}
			p := (v.pos - (n - fadeLen)) / fadeLen
			incB := inc * math.Exp2(cfg.Steps[nidx].Semitones/12)
			y := v.wave(&cfg.Steps[nidx], v.phaseN, incB)
			if step.Table == cfg.Steps[nidx].Table && step.Semitones == cfg.Steps[nidx].Semitones {
				x += (y - x) * p // one wave at one pitch, two positions of it: the two are alike, and a linear fade keeps the level
			} else {
				x = x*math.Cos(p*math.Pi/2) + y*math.Sin(p*math.Pi/2) // unlike waves: equal power
			}
			v.phaseN += incB
			v.phaseN -= math.Floor(v.phaseN)
		}
		v.phase += incA
		v.phase -= math.Floor(v.phase)
		v.pos++
		if v.pos >= n {
			if more {
				if v.fading {
					v.phase = v.phaseN
				}
				// the leftover of the step goes on into the next; a leftover longer than that (the tempo rose sharply in a long step) starts the
				// next step at its beginning, and does not eat steps a sample each
				left := v.pos - n
				if left >= length(&cfg.Steps[nidx]) {
					left = 0
				}
				v.idx, v.dir, v.pos, v.fading = nidx, ndir, left, false
			} else {
				v.pos = n // the last step of a one shot is held
			}
		}

		if cfg.Filter {
			if !v.filterOn { // switched on while the voice sounds: from a clean filter, with its coefficients at once
				v.filter.Clear()
				v.count, v.filterOn = 0, true
			}
			if v.count == 0 {
				fc := cfg.Cutoff * math.Pow(v.frequency/middleC, cfg.KeyTrack) * math.Exp2(cfg.FilterEnvAmount*fenv)
				v.filter.Set(max(20, min(fc, sr*0.45)), res)
			}
			v.count = (v.count + 1) % filterUpdate
			x = v.filter.Process(x, svf.LowPass)
		} else {
			v.filterOn = false
		}
		g := float32(x * amp * level)
		outs[0][i] = g
		if stereo {
			outs[1][i] = g
		}
	}
	v.waitSamps = 0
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
