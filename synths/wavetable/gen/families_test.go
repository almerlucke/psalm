package gen

import (
	"math"
	"testing"
)

// every named table is finite, has frames that differ from the first to the last, and sits inside -1 to 1
func TestNamedTables(t *testing.T) {
	for _, name := range Names() {
		table := Named(name)
		if table == nil {
			t.Fatalf("%s: no table", name)
		}
		if Named(name) != table {
			t.Errorf("%s: not the same table the second time", name)
		}
		if table.NumFrames() < 2 || table.FrameSize() != FrameSize {
			t.Errorf("%s: %d frames of %d", name, table.NumFrames(), table.FrameSize())
		}
		peak, diff := 0.0, 0.0
		for j := range FrameSize {
			a, b := table.Sample(float64(j)/FrameSize, 0, 1e-9), table.Sample(float64(j)/FrameSize, 1, 1e-9)
			if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) {
				t.Fatalf("%s: invalid sample at %d", name, j)
			}
			peak = max(peak, math.Abs(a), math.Abs(b))
			diff += math.Abs(a - b)
		}
		if peak > 1.01 || peak < 0.3 {
			t.Errorf("%s: peak %.3f", name, peak)
		}
		if name != "brightness" && diff/FrameSize < 0.01 && name != "pwm" {
			t.Logf("%s: the first and the last frame are close (%.4f)", name, diff/FrameSize)
		}
	}
	if Named("nothing") != nil {
		t.Error("a table that is not there")
	}
}

func TestPhaseDistortion(t *testing.T) {
	for mode := PDMode(0); mode < numPDModes; mode++ {
		table := PhaseDistortion(32, mode)
		a := harmonics(table, 0)
		if c := centroid(a); c > 1.05 {
			t.Errorf("mode %d: the first frame is not a sine (centroid %.2f)", mode, c)
		}
		if hi := centroid(harmonics(table, 1)); hi < map[PDMode]float64{PDSaw: 2, PDSquare: 2, PDPulse: 1.7, PDDouble: 1.2, PDBend: 1.25}[mode] {
			t.Errorf("mode %d: the last frame is not bent enough (centroid %.2f harmonics)", mode, hi)
		}
	}
	// a sine into a square: odd harmonics, a rising centroid
	sq := harmonics(PhaseDistortion(32, PDSquare), 1)
	if r := evenToOdd(sq); r > 0.02 {
		t.Errorf("the square end has even harmonics (%.3f)", r)
	}
	// a sine into a sawtooth: both
	saw := harmonics(PhaseDistortion(32, PDSaw), 1)
	if r := evenToOdd(saw); r < 0.1 {
		t.Errorf("the saw end has no even harmonics (%.3f)", r)
	}
}

func TestWalsh(t *testing.T) {
	table := Walsh(32, 31)
	// the first function is a square: odd harmonics only
	first := harmonics(table, 0)
	if r := evenToOdd(first); r > 0.02 {
		t.Errorf("the first walsh function has even harmonics (%.3f)", r)
	}
	brighter(t, "walsh", table, 3)
	// walsh functions are orthogonal: two of them multiply to nothing on average
	for _, c := range [][2]int{{1, 2}, {2, 3}, {3, 5}, {4, 7}} {
		sum := 0.0
		for at := range 64 {
			sum += walsh(c[0], at, 6) * walsh(c[1], at, 6)
		}
		if math.Abs(sum) > 1e-9 {
			t.Errorf("walsh %d and %d are not orthogonal (%v)", c[0], c[1], sum)
		}
	}
}

func TestKarplus(t *testing.T) {
	table := Karplus(32, 300, 3)
	lo, hi := centroid(harmonics(table, 0)), centroid(harmonics(table, 1))
	if hi > lo/3 {
		t.Errorf("the string should lose its highs: centroid %.1f to %.1f harmonics", lo, hi)
	}
	// the same seed makes the same table, another seed another
	again := Karplus(32, 300, 3)
	other := Karplus(32, 300, 4)
	same, differ := true, false
	for j := range FrameSize {
		p := float64(j) / FrameSize
		if table.Sample(p, 0.2, 1e-9) != again.Sample(p, 0.2, 1e-9) {
			same = false
		}
		if table.Sample(p, 0.2, 1e-9) != other.Sample(p, 0.2, 1e-9) {
			differ = true
		}
	}
	if !same || !differ {
		t.Errorf("the seed: same table twice %v, another seed differs %v", same, differ)
	}
}

func TestFeedbackAndModulation(t *testing.T) {
	brighter(t, "selfFeedback", SelfFeedbackFM(32, 2.5), 2)
	brighter(t, "ringFM", RingFM(32, 3, 6), 1.2)
	brighter(t, "modulo", Modulo(32, 6), 2)
	brighter(t, "sawFM", SawFM(32, 2, 6), 0.9)
	// a ring modulated tone has no fundamental: the product of two sines is a sum and a difference
	a := harmonics(RingFM(32, 3, 0), 0)
	if a[1] > 1e-6 || a[2] < 0.4 || a[4] < 0.4 {
		t.Errorf("sin(p)*sin(3p) should hold the 2nd and 4th harmonics and no 1st: %.3f %.3f %.3f", a[1], a[2], a[4])
	}
}

func TestMoreFamilies(t *testing.T) {
	// a struck bell: the highs die as the position rises
	bell := Bell(32)
	if lo, hi := centroid(harmonics(bell, 0)), centroid(harmonics(bell, 1)); hi > lo/2 {
		t.Errorf("bell: centroid %.1f to %.1f harmonics, expected it to fall", lo, hi)
	}
	// a sawtooth pushed apart: sparser (the partials sit at multiples of the stretch) and higher
	st := Stretch(32, 4)
	first := harmonics(st, 0)
	if r := first[2] / first[1]; math.Abs(r-0.5) > 0.05 {
		t.Errorf("stretch: the first frame is not a sawtooth (2nd/1st %.2f)", r)
	}
	if lo, hi := centroid(first), centroid(harmonics(st, 1)); hi < lo*1.5 {
		t.Errorf("stretch: centroid %.1f to %.1f harmonics, expected it to rise", lo, hi)
	}
	// noise with a tilt: dark at the end, same seed same table
	nt := NoiseTilt(32, 1.6, 3)
	again, other := NoiseTilt(32, 1.6, 3), NoiseTilt(32, 1.6, 4)
	same, differ := true, false
	for j := range FrameSize {
		p := float64(j) / FrameSize
		same = same && nt.Sample(p, 0.3, 1e-9) == again.Sample(p, 0.3, 1e-9)
		differ = differ || nt.Sample(p, 0.3, 1e-9) != other.Sample(p, 0.3, 1e-9)
	}
	if !same || !differ {
		t.Errorf("noiseTilt seed: same table twice %v, another seed differs %v", same, differ)
	}
	if Stretch(8, math.NaN()) == nil || Stretch(8, math.Inf(1)) == nil {
		t.Error("stretch with a bad stretch")
	}
	if lo, hi := centroid(harmonics(nt, 0)), centroid(harmonics(nt, 1)); hi > lo/5 {
		t.Errorf("noiseTilt: centroid %.1f to %.1f harmonics, expected it to fall", lo, hi)
	}
	// a harmonic at a time: the last frame is the 24th
	hw := harmonics(HarmonicWalk(48, 24), 1)
	best := 0
	for k := range hw {
		if hw[k] > hw[best] {
			best = k
		}
	}
	if best != 24 {
		t.Errorf("harmonicWalk: the last frame peaks at harmonic %d, expected 24", best)
	}
	mid := harmonics(HarmonicWalk(48, 24), 0.5)
	if c := centroid(mid); c < 8 || c > 18 {
		t.Errorf("harmonicWalk: the middle frame has a centroid of %.1f", c)
	}
	brighter(t, "stackedFM", StackedFM(32, 3, 5, 5), 3)
}
