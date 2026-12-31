package wavesequence

import (
	"math"
	"testing"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/synths/wavetable"
)

// a table of two frames: a sine, and a sine and its octave and fifth (a brighter wave): the position goes from dull to bright
func dullToBright() *wavetable.Table {
	return wavetable.FromFunc(2, 2048, func(pos, phase float64) float64 {
		return math.Sin(2*math.Pi*phase) + pos*(math.Sin(4*math.Pi*phase)+math.Sin(6*math.Pi*phase))
	})
}

// brightness is the size of what a sample is from the one before, against the size of the sound (a sine at a low pitch is dull, its overtones are not)
func brightness(x []float64) float64 {
	d, e := 0.0, 0.0
	for i := 1; i < len(x); i++ {
		d += (x[i] - x[i-1]) * (x[i] - x[i-1])
		e += x[i] * x[i]
	}
	return math.Sqrt(d / (e + 1e-12))
}

func posEnvConfig(amount float64) Config {
	cfg := plain(S(0, 0, 0, 64, 0))
	cfg.Tables = []*wavetable.Table{dullToBright()}
	cfg.PosEnvAmount = amount
	// up at once, and down to nothing in a quarter of a second: the position goes from the bright frame to the dull one
	cfg.PosEnv = *adsr.NewSetting(1.0, 1.0, 0.0, 250.0, 1.0, 100.0)
	return cfg
}

// the third envelope moves the position over the note: bright at the start, dull when it has decayed; with no amount, it does nothing
func TestPositionEnvelope(t *testing.T) {
	x := play(posEnvConfig(1), 120, 45, 1.2)
	early, late := brightness(x[int(0.02*testRate):int(0.1*testRate)]), brightness(x[int(0.8*testRate):int(1.1*testRate)])
	if early < late*1.8 {
		t.Errorf("brightness at the start %.4f, at the end %.4f: the envelope did not move the position", early, late)
	}
	off := play(posEnvConfig(0), 120, 45, 1.2)
	e, l := brightness(off[int(0.02*testRate):int(0.1*testRate)]), brightness(off[int(0.8*testRate):int(1.1*testRate)])
	if math.Abs(e-l) > 0.02*l {
		t.Errorf("with no amount the sound moves anyway: %.4f at the start, %.4f at the end", e, l)
	}
	// a negative amount goes the other way: the position goes from the dull frame (where the sequence puts it) down, and stays
	neg := play(posEnvConfig(-1), 120, 45, 1.2)
	if brightness(neg[int(0.02*testRate):int(0.1*testRate)]) > brightness(neg[int(0.8*testRate):int(1.1*testRate)])*1.05 {
		t.Errorf("a negative amount brightens the start")
	}
}

// the envelope is a source of the matrix too (the level follows it), and its messages change it while the voice sounds
func TestPositionEnvelopeSourceAndMessages(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	cfg := plain(S(0, 0, 0, 64, 0))
	cfg.Level = 0.1
	cfg.PosEnv = *adsr.NewSetting(1.0, 1.0, 0.0, 200.0, 1.0, 100.0)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.PosEnv, Dest: "level", Amount: 0.9}
	x := play(cfg, 120, 57, 1)
	start, end := rms(x[int(0.01*testRate):int(0.05*testRate)]), rms(x[int(0.7*testRate):int(0.9*testRate)])
	if start < 3*end {
		t.Errorf("the level follows the envelope: %.3f at the start, %.3f at the end", start, end)
	}
	v := New(plain(S(0, 0, 0, 4, 0)))
	v.ReceiveMessage(psalm.Message{"posEnvAmount": 0.7, "posAttack": 30.0})
	if v.cfg.PosEnvAmount != 0.7 || v.cfg.PosEnv.AttackDuration != 30 {
		t.Errorf("amount %g, attack %g", v.cfg.PosEnvAmount, v.cfg.PosEnv.AttackDuration)
	}
	v.ReceiveMessage(psalm.Message{"posEnvAmount": 7.0})
	if v.cfg.PosEnvAmount != 1 {
		t.Errorf("an amount of 7 is %g, want 1", v.cfg.PosEnvAmount)
	}
}

// the motion lane of the second sequence is a source: its value at the step that sounds
func TestMotionBSource(t *testing.T) {
	cfg := plain(S(0, 0, 0, 64, 0))
	cfg.Level = 0.2
	one, two := S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)
	one.Motion, two.Motion = 0, 1
	cfg.StepsB = []Step{one, two}
	cfg.LevelB = 0.001 // it runs (a second sequence at 0 stands still), and is not heard
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.MotionB, Dest: "level", Amount: 0.8}
	x := play(cfg, 120, 57, 1.5) // a step of the second sequence is half a second
	first, second := rms(x[int(0.1*testRate):int(0.4*testRate)]), rms(x[int(0.6*testRate):int(0.9*testRate)])
	if second < 3*first {
		t.Errorf("the second sequence's motion is not the source: %.3f at its first step, %.3f at its second", first, second)
	}
	// the first sequence's motion is a different source: the same slot on Motion hears nothing of the second's lane
	cfg.Mods[0].Src = modmatrix.Motion
	y := play(cfg, 120, 57, 1.5)
	if a, b := rms(y[int(0.1*testRate):int(0.4*testRate)]), rms(y[int(0.6*testRate):int(0.9*testRate)]); math.Abs(a-b) > 0.05*a {
		t.Errorf("the first sequence's motion moves with the second's lane: %.3f, %.3f", a, b)
	}
}

// an amount dragged in while a note sounds meets the envelope the note is in (it has decayed: nothing moves), and does not start a new attack
func TestPositionEnvelopeAmountComesInLate(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	v := New(posEnvConfig(0))
	v.NoteOn(1, psalm.Message{"pitch": 45.0}, psalm.CtrlTick{}, v.Config())
	render := func(seconds float64) []float64 {
		var out []float64
		for len(out) < int(seconds*testRate) {
			v.Synthesize()
			for _, s := range v.Output(0).Channels[0] {
				out = append(out, float64(s))
			}
		}
		return out
	}
	before := render(1.0) // the envelope decays to nothing in a quarter of a second
	v.ReceiveMessage(psalm.Message{"posEnvAmount": 1.0})
	after := render(0.5)
	b, a := brightness(before[len(before)-8000:]), brightness(after[2000:])
	if a > b*1.1 {
		t.Errorf("the amount that came in moved the position of a note that had decayed: %.4f before, %.4f after", b, a)
	}
}
