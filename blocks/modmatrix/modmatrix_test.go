package modmatrix

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/params"
)

var testDests = []Dest{{Key: "cutoff", Label: "cutoff", Span: 6}, {Key: "level", Label: "level", Span: 1}}

func TestMatrixSumsSlots(t *testing.T) {
	m := New(testDests)
	if m.Active() || m.Mod(0) != 0 {
		t.Fatal("an empty matrix does something")
	}
	m.Set(0, Slot{Src: LFO1, Dest: "cutoff", Amount: 0.5})
	m.Set(1, Slot{Src: Velocity, Dest: "cutoff", Amount: -1})
	m.Set(2, Slot{Src: Wheel, Dest: "nothing", Amount: 1}) // no such destination: empty
	if !m.Active() || !m.Uses(LFO1) || m.Uses(Wheel) || !m.Targets(0) || m.Targets(1) {
		t.Fatalf("in use: active %v lfo %v wheel %v", m.Active(), m.Uses(LFO1), m.Uses(Wheel))
	}
	m.Values[LFO1], m.Values[Velocity] = 1, 0.25
	m.Eval(44100)
	if got, want := m.Mod(0), (0.5*1-1*0.25)*6; math.Abs(got-want) > 1e-12 {
		t.Errorf("cutoff moved by %g, want %g", got, want)
	}
	if m.Mod(1) != 0 {
		t.Errorf("level moved by %g", m.Mod(1))
	}
	m.Set(0, Slot{})
	m.Set(1, Slot{})
	if m.Active() {
		t.Error("emptied slots still do something")
	}
}

func TestMatrixMessages(t *testing.T) {
	m := New(testDests)
	m.Receive(psalm.Message{"mod2Src": int(Wheel), "mod2Dest": 2, "mod2Amount": 0.75})
	if s := m.Slot(1); s.Src != Wheel || s.Dest != "level" || s.Amount != 0.75 {
		t.Errorf("slot %+v", s)
	}
	m.Receive(psalm.Message{"mod2Dest": 0})
	if s := m.Slot(1); s.Dest != "" || s.Src != Wheel {
		t.Errorf("slot %+v after none", s)
	}
	m.Receive(psalm.Message{"ext3": 0.4})
	if m.Ext(2) != 0.4 {
		t.Errorf("ext 3 at %g", m.Ext(2))
	}
}

// the cabled values glide to where they are moved to, and reach it
func TestMatrixExtGlides(t *testing.T) {
	m := New(testDests)
	m.Set(0, Slot{Src: Ext2, Dest: "level", Amount: 1})
	m.SetExt(1, 1)
	m.Eval(44100)
	if v := m.Mod(1); v <= 0 || v >= 0.5 {
		t.Errorf("first sample of a glide at %g", v)
	}
	for range 4410 {
		m.Eval(44100)
	}
	if v := m.Mod(1); v != 1 {
		t.Errorf("ended at %g, want 1", v)
	}
}

func TestMatrixDescribe(t *testing.T) {
	m := New(testDests)
	ps := m.Describe("Mod")
	if len(ps) != Slots*4+Exts {
		t.Fatalf("%d settings", len(ps))
	}
	for _, p := range ps {
		if p.Group != "Mod" || p.Min >= p.Max {
			t.Errorf("%s: %+v", p.Key, p)
		}
	}
	if d := ps[1]; len(d.Options) != len(testDests)+1 || d.Max != float64(len(testDests)) {
		t.Errorf("destinations %v, max %g", d.Options, d.Max)
	}
}

func TestMatrixReceiveDoesNotAllocate(t *testing.T) {
	m := New(testDests)
	msg := psalm.Message{"note": 60}
	if n := testing.AllocsPerRun(100, func() { m.Receive(msg) }); n != 0 {
		t.Fatalf("Receive allocates %v times", n)
	}
}

// a unipolar slot takes a bipolar source as 0 to 1: the lowest of the swing moves nothing, the highest all of it
func TestUnipolarSlot(t *testing.T) {
	dests := []Dest{{Key: "cutoff", Span: 6}}
	for _, tc := range []struct {
		src  Source
		in   float64
		uni  bool
		want float64
	}{
		{LFO1, -1, false, -3}, {LFO1, 1, false, 3}, {LFO1, -1, true, 0}, {LFO1, 0, true, 1.5}, {LFO1, 1, true, 3},
		{Key, -1, true, 0}, {Random, 1, true, 3},
		{Wheel, 1, true, 3}, {Wheel, 0, true, 0}, // a source from 0 to 1 is as it was
		{AmpEnv, 1, true, 3},
	} {
		m := New(dests)
		m.Set(0, Slot{Src: tc.src, Dest: "cutoff", Amount: 0.5, Unipolar: tc.uni})
		m.Values[tc.src] = tc.in
		m.Eval(44100)
		if got := m.Mod(0); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("source %v at %v unipolar %v: %v, want %v", tc.src, tc.in, tc.uni, got, tc.want)
		}
	}
}

// the flag is kept in the slot, set by a message, described as a switch
func TestUnipolarMessageAndDescribe(t *testing.T) {
	m := New([]Dest{{Key: "cutoff", Span: 6}})
	m.Set(0, Slot{Src: LFO1, Dest: "cutoff", Amount: 1})
	m.Receive(psalm.Message{"mod1Unipolar": 1.0})
	if !m.Slot(0).Unipolar {
		t.Fatal("the message should make the slot unipolar")
	}
	m.Receive(psalm.Message{"mod1Unipolar": false})
	if m.Slot(0).Unipolar {
		t.Fatal("and take it back")
	}
	m.Set(0, Slot{Src: Wheel, Dest: "cutoff", Amount: 1, Unipolar: true})
	m.Values[Wheel] = 1
	m.Eval(44100)
	if got := m.Mod(0); math.Abs(got-6) > 1e-9 {
		t.Fatalf("a source that is not bipolar has no polarity to change: %v", got)
	}
	found := false
	for _, p := range m.Describe("Mod") {
		if p.Key == "mod1Unipolar" && p.Kind == params.Switch {
			found = true
		}
	}
	if !found {
		t.Fatal("the editor should get a switch for the polarity")
	}
}

// the sources that swing both ways, as the sources document them
func TestBipolarSources(t *testing.T) {
	for s := None; s < NumSources; s++ {
		want := s == LFO1 || s == LFO2 || s == Key || s == Random
		if Bipolar(s) != want {
			t.Errorf("source %v: bipolar %v", s, Bipolar(s))
		}
	}
	// an LFO that stands still at 0 is the middle of its swing: a unipolar slot holds half of its amount
	m := New(testDests)
	m.Set(0, Slot{Src: LFO1, Dest: "cutoff", Amount: 0.5, Unipolar: true})
	m.Eval(44100)
	if got := m.Mod(0); math.Abs(got-1.5) > 1e-9 {
		t.Errorf("a stopped LFO: %v, want 1.5", got)
	}
}

// the sources of the wave sequence synth are only in a matrix made for it: a matrix of any other synth does not list them or take them
func TestStepSourcesOnlyInNewSteps(t *testing.T) {
	plain, steps := New(testDests), NewSteps(testDests)
	count := func(m *Matrix) int { return len(m.Describe("m")[0].Options) }
	if count(plain) != int(Ext4)+1 || count(steps) != int(NumSources) {
		t.Errorf("%d and %d sources listed, want %d and %d", count(plain), count(steps), int(Ext4)+1, int(NumSources))
	}
	for _, src := range []Source{StepPos, StepNum, Motion} {
		plain.Set(0, Slot{Src: src, Dest: testDests[0].Key, Amount: 1})
		if plain.Slot(0).Src != None {
			t.Errorf("a plain matrix took %s", SourceNames[src])
		}
		steps.Set(0, Slot{Src: src, Dest: testDests[0].Key, Amount: 1})
		if steps.Slot(0).Src != src {
			t.Errorf("a steps matrix did not take %s", SourceNames[src])
		}
	}
	// by message too: the number of a source the matrix does not have is the last it has (as it was before the step sources)
	plain.Receive(psalm.Message{"mod1Src": float64(Motion)})
	if plain.Slot(0).Src != Ext4 {
		t.Errorf("a message of a source a plain matrix does not have gave %d", plain.Slot(0).Src)
	}
	steps.Receive(psalm.Message{"mod1Src": float64(Motion)})
	if steps.Slot(0).Src != Motion {
		t.Errorf("a steps matrix did not take a message of the motion")
	}
	if len(SourceNames) != int(NumSources) {
		t.Errorf("%d names for %d sources", len(SourceNames), NumSources)
	}
}
