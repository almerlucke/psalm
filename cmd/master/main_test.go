package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func sine(freq, amp float64, rate, n int) []float64 {
	x := make([]float64, n)
	for i := range x {
		x[i] = amp * math.Sin(2*math.Pi*freq*float64(i)/float64(rate))
	}
	return x
}

func rms(x []float64) float64 {
	s := 0.0
	for _, v := range x {
		s += v * v
	}
	return math.Sqrt(s / float64(len(x)))
}

// the bands of the crossover add up to the sound, whatever the frequency (the sum is an all pass: the level is the same)
func TestCrossoverIsFlat(t *testing.T) {
	const sr = 48000
	for _, f := range []float64{40, 120, 300, 900, 2500, 5000, 9000} {
		x := sine(f, 0.5, sr, sr)
		sum := make([]float64, len(x))
		for _, b := range splitBands(x, []float64{120, 900, 5000}, sr) {
			for i, v := range b {
				sum[i] += v
			}
		}
		got := db(rms(sum[sr/2:]) / rms(x[sr/2:]))
		if math.Abs(got) > 0.1 {
			t.Errorf("%.0f Hz: the bands add up to %+.2f dB", f, got)
		}
	}
}

// the loudness meter: a mono sine at full scale reads -3.01 LUFS (-0.691 + the K weighting at 1 kHz), the same in two channels 3 dB more
func TestLoudnessOfASine(t *testing.T) {
	const sr = 48000
	x := sine(997, 1, sr, 10*sr)
	if got := integrated([][]float64{x}, sr, true); math.Abs(got+3.01) > 0.1 {
		t.Errorf("mono sine: %.2f LUFS, want -3.01", got)
	}
	if got := integrated([][]float64{x, x}, sr, false); math.Abs(got-0) > 0.1 {
		t.Errorf("stereo sine: %.2f LUFS, want 0", got)
	}
}

// the limiter keeps the true peak under the ceiling, including the peaks between the samples
func TestLimiterKeepsTheTruePeak(t *testing.T) {
	const sr = 44100
	x := sine(1000, 2.5, sr, sr)
	y := sine(9000, 1.8, sr, sr) // at 9 kHz the peaks fall between the samples
	for i := 20000; i < 20040; i++ {
		x[i] *= 3
	}
	ch := [][]float64{x, y}
	reduction := limit(ch, -1, 5, 80, sr)
	if tp := db(maxOf(truePeaks(ch))); tp > -1+0.02 {
		t.Errorf("true peak %.3f dB, ceiling -1", tp)
	}
	if reduction < 6 {
		t.Errorf("the limiter took %.1f dB off a signal 8 dB over", reduction)
	}
}

// a sound that moves in level: two notes and a swell, in stereo
func music(rate, seconds int) *Audio {
	n := rate * seconds
	l, r := make([]float64, n), make([]float64, n)
	for i := range n {
		t := float64(i) / float64(rate)
		env := 0.5 + 0.5*math.Sin(2*math.Pi*0.2*t)
		l[i] = 0.2*math.Sin(2*math.Pi*80*t) + env*0.15*math.Sin(2*math.Pi*440*t) + 0.04*math.Sin(2*math.Pi*3000*t)
		r[i] = 0.2*math.Sin(2*math.Pi*80*t) + env*0.15*math.Sin(2*math.Pi*660*t) + 0.04*math.Sin(2*math.Pi*3500*t)
	}
	return &Audio{Rate: rate, Ch: [][]float64{l, r}, Float: true, Bits: 32}
}

// a preset brings the file to the loudness it asks for and keeps the true peak under its ceiling
func TestPresetsReachTheirTargets(t *testing.T) {
	a := music(32000, 12)
	for _, name := range []string{"streaming", "loud", "broadcast", "game-music"} {
		p, _ := find(name)
		res, rep, err := Master(a, p, Options{Amount: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !rep.Reached || math.Abs(rep.Out.Integrated-p.Target) > 0.2 {
			t.Errorf("%s: %.2f LUFS, aimed at %.1f (reached: %v)", name, rep.Out.Integrated, p.Target, rep.Reached)
		}
		if tp := db(maxOf(truePeaks(res.Ch))); tp > p.Ceiling+0.05 {
			t.Errorf("%s: true peak %.2f dB over a ceiling of %.1f", name, tp, p.Ceiling)
		}
	}
}

// the presets that keep the loudness of the input do
func TestCharacterPresetsKeepTheLoudness(t *testing.T) {
	a := music(32000, 12)
	in := integrated(a.Ch, 32000, false)
	for _, name := range []string{"glue", "warm", "tight-bass", "wide", "safe"} {
		p, _ := find(name)
		_, rep, err := Master(a, p, Options{Amount: 1})
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(rep.Out.Integrated-in) > 0.3 {
			t.Errorf("%s: %.2f LUFS, the input is %.2f", name, rep.Out.Integrated, in)
		}
	}
}

// "safe" does nothing to a sound that is under its ceiling
func TestSafeLeavesAQuietSoundAlone(t *testing.T) {
	a := music(32000, 6)
	p, _ := find("safe")
	res, _, err := Master(a, p, Options{Amount: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Ch[0] {
		if math.Abs(a.Ch[0][i]-res.Ch[0][i]) > 1e-9 {
			t.Fatalf("sample %d changed: %v to %v", i, a.Ch[0][i], res.Ch[0][i])
		}
	}
}

// a mono file stays mono, and the mono preset makes a stereo file one channel
func TestChannels(t *testing.T) {
	a := music(32000, 6)
	mono := &Audio{Rate: a.Rate, Ch: a.Ch[:1], Float: true, Bits: 32}
	p, _ := find("streaming")
	res, _, err := Master(mono, p, Options{Amount: 1})
	if err != nil || len(res.Ch) != 1 {
		t.Fatalf("mono in: %d channels, %v", len(res.Ch), err)
	}
	p, _ = find("mono")
	res, _, err = Master(a, p, Options{Amount: 1})
	if err != nil || len(res.Ch) != 1 {
		t.Fatalf("mono preset: %d channels, %v", len(res.Ch), err)
	}
}

// a file is written and read back as it was (within a step of the bits), with its loop points
func TestWAVRoundTrip(t *testing.T) {
	a := music(32000, 2)
	a.Smpl = make([]byte, 36+24)
	a.Smpl[28] = 1
	a.Smpl[36+12] = 0x2f // an end of the loop
	dir := t.TempDir()
	for _, bits := range []int{16, 24, 32} {
		path := filepath.Join(dir, "x.wav")
		if err := WriteWAV(path, a, bits, bits == 16, 1); err != nil {
			t.Fatal(err)
		}
		b, err := ReadWAV(path)
		if err != nil {
			t.Fatal(err)
		}
		if b.Rate != a.Rate || len(b.Ch) != 2 || b.Frames() != a.Frames() || b.Bits != bits {
			t.Fatalf("%d bits: read back %d Hz, %d channels, %d frames, %d bits", bits, b.Rate, len(b.Ch), b.Frames(), b.Bits)
		}
		step := math.Pow(2, 1-float64(bits)) * 2
		if bits == 32 {
			step = 1e-6
		}
		for i := 0; i < a.Frames(); i += 97 {
			if math.Abs(a.Ch[1][i]-b.Ch[1][i]) > step {
				t.Fatalf("%d bits: sample %d is %v, was %v", bits, i, b.Ch[1][i], a.Ch[1][i])
			}
		}
		if string(b.Smpl) != string(a.Smpl) {
			t.Errorf("%d bits: the smpl chunk was not kept", bits)
		}
	}
	os.Remove(filepath.Join(dir, "x.wav"))
}

// a loop mastered as a ring has no jump at its seam: the step from the last sample to the first is no bigger than the steps inside it
func TestALoopStaysWhole(t *testing.T) {
	const rate = 32000
	n := rate * 8
	l, r := make([]float64, n), make([]float64, n)
	for i := range n { // whole cycles of every sine in the length: it is a loop
		t := float64(i) / float64(n)
		l[i] = 0.3*math.Sin(2*math.Pi*8*t) + 0.2*math.Sin(2*math.Pi*8*55*t)
		r[i] = 0.3*math.Sin(2*math.Pi*8*t+1) + 0.2*math.Sin(2*math.Pi*8*70*t)
	}
	a := &Audio{Rate: rate, Ch: [][]float64{l, r}, Float: true, Bits: 32}
	p, _ := find("loud")
	res, _, err := Master(a, p, Options{Amount: 1, Loop: "on"})
	if err != nil {
		t.Fatal(err)
	}
	maxStep := 0.0
	for i := 1; i < n; i++ {
		maxStep = math.Max(maxStep, math.Abs(res.Ch[0][i]-res.Ch[0][i-1]))
	}
	if seam := math.Abs(res.Ch[0][0] - res.Ch[0][n-1]); seam > maxStep*1.2 {
		t.Errorf("a step of %.4f at the seam, %.4f the biggest inside", seam, maxStep)
	}
}

// every preset is whole: the bands are one more than the crossover frequencies, the frequencies rise, the names are not twice
func TestPresetsAreWhole(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range presets {
		if seen[p.Name] {
			t.Errorf("%s twice", p.Name)
		}
		seen[p.Name] = true
		if len(p.Bands) != len(p.Cross)+1 {
			t.Errorf("%s: %d bands for %d crossover frequencies", p.Name, len(p.Bands), len(p.Cross))
		}
		for i := 1; i < len(p.Cross); i++ {
			if p.Cross[i] <= p.Cross[i-1] {
				t.Errorf("%s: crossover frequencies do not rise", p.Name)
			}
		}
		if p.About == "" || p.Ceiling > 0 {
			t.Errorf("%s: no description or a ceiling over 0 dB", p.Name)
		}
	}
}
