package wavesequence

import (
	"fmt"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/params"
)

// EditSteps and EditStepsB are how many steps of each sequence an editor shows and the messages "step1Level"... reach (the voice plays up to
// MaxSteps of a list it is given whole)
const (
	EditSteps  = 16
	EditStepsB = 8
)

// the fields of a step a message sets: "step<n><Field>" for the first sequence, "stepB<n><Field>" for the second, n from 1
const (
	fTable = iota
	fPosition
	fSemitones
	fLevel
	fLength
	fFade
	fMotion
	numFields
)

var fieldNames = [numFields]string{"Table", "Position", "Semitones", "Level", "Length", "Fade", "Motion"}

// the keys of those messages, made once (Receive runs on the audio thread and must not allocate)
var stepKeys, stepKeysB [][numFields]string

func init() {
	mk := func(prefix string, n int) [][numFields]string {
		keys := make([][numFields]string, n)
		for i := range keys {
			for f, name := range fieldNames {
				keys[i][f] = fmt.Sprintf("%s%d%s", prefix, i+1, name)
			}
		}
		return keys
	}
	stepKeys, stepKeysB = mk("step", EditSteps), mk("stepB", EditStepsB)
}

// newStep is a step that has been asked for and not given: a wave of the first table at the level 1, a sixteenth long
func newStep() Step { return Step{Level: 1, Length: 1} }

// grow makes the steps n of them (a step that comes in is a new step), and keeps what plays the same
func grow(steps []Step, count *int, n int) []Step {
	if n <= len(steps) {
		return steps
	}
	if *count == 0 { // all of them play: the old number, not the new (and at least the first, when there were none: the new ones wait for the count)
		*count = max(1, len(steps))
	}
	for len(steps) < n {
		steps = append(steps, newStep())
	}
	return steps
}

// stepMessages takes the counts ("stepCount", "stepCountB") and the fields of the steps from a message. Steps that come in by a field or a
// count are new steps; the count is how many play, so the others keep what they were set to
func (v *Voice) stepMessages(msg psalm.Message) {
	cfg := &v.cfg
	apply := func(steps *[]Step, count *int, keys [][numFields]string, countKey string) {
		msg.IfIntVal(countKey, func(n int) {
			n = max(1, min(n, len(keys)))
			*steps = grow(*steps, count, n)
			*count = n
		})
		for i := range keys {
			for f := range numFields {
				k := keys[i][f]
				if _, ok := msg[k]; !ok {
					continue
				}
				if f == fTable {
					msg.IfIntVal(k, func(t int) {
						*steps = grow(*steps, count, i+1)
						(*steps)[i].Table = max(0, t)
					})
					continue
				}
				msg.IfFltVal(k, func(x float64) {
					*steps = grow(*steps, count, i+1)
					st := &(*steps)[i]
					switch f {
					case fPosition:
						st.Position = max(0, min(x, 1))
					case fSemitones:
						st.Semitones = x
					case fLevel:
						st.Level = max(0, min(x, 1))
					case fLength:
						st.Length = max(0.05, x)
					case fFade:
						st.Fade = max(0, min(x, 1))
					case fMotion:
						st.Motion = max(0, min(x, 1))
					}
				})
			}
		}
	}
	wasOff := len(cfg.StepsB) == 0
	apply(&cfg.Steps, &cfg.Count, stepKeys, "stepCount")
	apply(&cfg.StepsB, &cfg.CountB, stepKeysB, "stepCountB")
	if n := len(playing(cfg.Steps, cfg.Count)); n > 0 && v.a.idx >= n { // (a step that no longer plays: the sequence goes back to its first)
		v.a.idx = n - 1 // (it goes on from the last step that plays, and crosses to the first in a millisecond)
		v.a.restart(false, 1, v.Rand)
	}
	if wasOff && len(cfg.StepsB) > 0 { // it comes in while a note sounds: from its first step
		v.b.restart(true, max(1, min(cfg.Unison, MaxUnison)), v.Rand)
	}
	if n := len(playing(cfg.StepsB, cfg.CountB)); v.b.idx >= n && n > 0 {
		v.b.idx = n - 1
		v.b.restart(false, 1, v.Rand)
	}
}

// Describe describes the settings of a voice set as cfg: every message that changes one, its range, and where it is in cfg (see params). The
// steps are 16 (the first sequence) and 8 (the second) groups of fields, as many as the count says play. The tables themselves, not a number, are
// left out. A synth made of the config describes itself the same again: a message that changes a setting changes what this says
func Describe(cfg Config) params.Set {
	tables := cfg.TableNames
	if len(tables) != len(cfg.Tables) {
		tables = nil
		for i := range cfg.Tables {
			tables = append(tables, fmt.Sprintf("table %d", i+1))
		}
	}
	if len(tables) == 0 {
		tables = []string{"table 1"}
	}
	tables = append([]string(nil), tables...)
	for i := range tables {
		if tables[i] == "" { // (a label that is not there is a number)
			tables[i] = fmt.Sprintf("table %d", i+1)
		}
	}
	s := params.Set{Name: "wavesequence", Params: []params.Param{
		params.C("Sequence", "mode", Modes, int(cfg.Mode)),
		params.K("Sequence", "rate", 0.25, 4, max(0.25, min(orOneF(cfg.Rate), 4)), params.Exp(), params.Hint("how fast the steps go: 2 is twice as fast")),
		params.K("Sequence", "position", 0, 1, cfg.Position, params.Hint("moves every step through its table")),
		params.K("Sequence", "stepCount", 1, EditSteps, float64(count(cfg.Steps, cfg.Count, EditSteps)), params.Step(1), params.Label("steps")),

		params.C("Sequence B", "modeB", Modes, int(cfg.ModeB), params.Label("mode")),
		params.K("Sequence B", "rateB", 0.25, 4, max(0.25, min(orOneF(cfg.RateB), 4)), params.Exp(), params.Label("rate"), params.Hint("its speed against the first: 1.5 is a fifth faster")),
		params.K("Sequence B", "levelB", 0, 1, max(0, min(cfg.LevelB, 1)), params.Label("level"), params.Hint("0 is off")),
		params.K("Sequence B", "stepCountB", 1, EditStepsB, float64(count(cfg.StepsB, cfg.CountB, EditStepsB)), params.Step(1), params.Label("steps")),

		params.K("Oscillator", "unison", 1, MaxUnison, float64(max(1, min(cfg.Unison, MaxUnison))), params.Step(1)),
		params.K("Oscillator", "detune", 0, 100, max(0, cfg.Detune), params.Unit("ct")),
		params.K("Oscillator", "spread", 0, 1, max(0, min(cfg.Spread, 1))),

		params.K("Modulation", "lfo1Rate", 0.01, 20, max(0.01, orOneF(cfg.LFO1Rate)), params.Exp(), params.Unit("Hz"), params.Label("lfo 1 rate")),
		params.K("Modulation", "lfo2Rate", 0.01, 20, max(0.01, orOneF(cfg.LFO2Rate)), params.Exp(), params.Unit("Hz"), params.Label("lfo 2 rate")),

		params.S("Filter", "filter", cfg.Filter, params.Label("low pass")),
		params.K("Filter", "cutoff", 20, 18000, max(20, cfg.Cutoff), params.Exp(), params.Unit("Hz")),
		params.K("Filter", "resonance", 0, 1, cfg.Resonance),
		params.K("Filter", "filterEnvAmount", -6, 6, cfg.FilterEnvAmount, params.Unit("oct"), params.Label("env amount")),
		params.K("Filter", "keyTrack", 0, 1, cfg.KeyTrack, params.Label("key track")),

		params.K("Position envelope", "posEnvAmount", -1, 1, max(-1, min(cfg.PosEnvAmount, 1)), params.Label("amount"), params.Hint("how far the position goes at the full of the envelope (0 is off)")),

		params.K("Output", "level", 0, 4, orOne(cfg.Level)),
	}, Envelopes: []params.Envelope{
		params.E("Envelopes", "amp", "amp", cfg.AmpEnv.AttackDuration, cfg.AmpEnv.DecayDuration, cfg.AmpEnv.DecayLevel, cfg.AmpEnv.ReleaseDuration),
		params.E("Envelopes", "filter", "filter", cfg.FilterEnv.AttackDuration, cfg.FilterEnv.DecayDuration, cfg.FilterEnv.DecayLevel, cfg.FilterEnv.ReleaseDuration),
		params.E("Envelopes", "position", "pos", cfg.PosEnv.AttackDuration, cfg.PosEnv.DecayDuration, cfg.PosEnv.DecayLevel, cfg.PosEnv.ReleaseDuration),
	}}
	add := func(group string, steps []Step, keys [][numFields]string) {
		for i := range keys {
			st := newStep()
			if i < len(steps) {
				st = steps[i]
			}
			g := fmt.Sprintf("%s %d", group, i+1)
			if len(tables) > 1 { // (with one wave there is nothing to choose)
				s.Params = append(s.Params, params.C(g, keys[i][fTable], tables, max(0, min(st.Table, len(tables)-1)), params.Label("wave")))
			}
			s.Params = append(s.Params,
				params.K(g, keys[i][fPosition], 0, 1, max(0, min(st.Position, 1)), params.Label("position")),
				params.K(g, keys[i][fSemitones], -24, 24, max(-24, min(st.Semitones, 24)), params.Unit("st"), params.Label("pitch")),
				params.K(g, keys[i][fLevel], 0, 1, max(0, min(st.Level, 1)), params.Label("level"), params.Hint("0 is a rest")),
				params.K(g, keys[i][fLength], 0.05, 64, max(0.05, min(orOneF(st.Length), 64)), params.Exp(), params.Label("length"), params.Hint("in sixteenths of a beat: 16 is a bar")),
				params.K(g, keys[i][fFade], 0, 1, max(0, min(st.Fade, 1)), params.Label("fade"), params.Hint("the part of the step at its end spent crossing to the next")),
				params.K(g, keys[i][fMotion], 0, 1, max(0, min(st.Motion, 1)), params.Label("motion"), params.Hint("the value of the source motion of the matrix at this step")),
			)
		}
	}
	add("Step", cfg.Steps, stepKeys)
	add("Step B", cfg.StepsB, stepKeysB)
	m := modmatrix.NewSteps(Dests)
	for i, sl := range cfg.Mods {
		m.Set(i, sl)
	}
	for i, e := range cfg.Ext {
		m.SetExt(i, e)
	}
	s.Params = append(s.Params, m.Describe("Modulation")...)
	return s
}

// count is how many steps play, as an editor shows it (1 to its largest)
func count(steps []Step, count, most int) int {
	n := len(steps)
	if count > 0 && count < n {
		n = count
	}
	return max(1, min(n, most))
}

func orOne(v float64) float64 {
	if v == 0 {
		return 1
	}
	return v
}
