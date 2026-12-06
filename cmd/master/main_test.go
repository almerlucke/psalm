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

// a sound of a length and a character, for the suggestions
func tone(rate int, seconds float64, f func(t float64) (l, r float64)) *Audio {
	n := int(seconds * float64(rate))
	l, r := make([]float64, n), make([]float64, n)
	for i := range n {
		l[i], r[i] = f(float64(i) / float64(rate))
	}
	return &Audio{Rate: rate, Ch: [][]float64{l, r}, Float: true, Bits: 32}
}

func topOf(t *testing.T, a *Audio) (string, []Suggestion, []Suggestion) {
	t.Helper()
	p, c := Suggest(Analyze(a))
	return p[0].Preset, p, c
}

func has(list []Suggestion, preset string) bool {
	for _, s := range list {
		if s.Preset == preset {
			return true
		}
	}
	return false
}

// the suggestions: what a file is by its length, its loop and its sound decides which preset comes first
func TestSuggestions(t *testing.T) {
	const rate = 32000
	// a short knock
	knock := tone(rate, 0.2, func(t float64) (float64, float64) {
		v := 0.5 * math.Exp(-t*40) * math.Sin(2*math.Pi*900*t)
		return v, v
	})
	if top, _, _ := topOf(t, knock); top != "game-sfx" {
		t.Errorf("a knock of 0.2 s: %s", top)
	}
	// a piece of music that loops (a loop in the smpl chunk that spans it)
	loop := music(rate, 20)
	loop.Smpl = make([]byte, 60)
	loop.Smpl[28] = 1
	end := loop.Frames() - 1
	loop.Smpl[36+12], loop.Smpl[36+13], loop.Smpl[36+14] = byte(end), byte(end>>8), byte(end>>16)
	if top, _, _ := topOf(t, loop); top != "game-music" && top != "game-ambience" {
		t.Errorf("a loop: %s", top)
	}
	// a piece of music of some length
	if top, _, _ := topOf(t, music(rate, 30)); top != "streaming" && top != "dynamic" {
		t.Errorf("a piece of music: %s", top)
	}
	// a voice: one image, the energy of the voice's range, words with pauses between
	voice := tone(rate, 20, func(t float64) (float64, float64) {
		gate := 0.0
		if math.Mod(t, 2) < 1.4 {
			gate = 1
		}
		v := gate * 0.3 * (0.6 + 0.4*math.Sin(2*math.Pi*4*t)) * (math.Sin(2*math.Pi*180*t) + 0.5*math.Sin(2*math.Pi*360*t) + 0.3*math.Sin(2*math.Pi*540*t))
		return v, v
	})
	if _, p, _ := topOf(t, voice); !has(p[:2], "podcast") && !has(p[:2], "voice") {
		t.Errorf("a voice: %v", p[0])
	}
	// a master that is loud already and clipped
	hot := tone(rate, 20, func(t float64) (float64, float64) {
		v := math.Max(-0.97, math.Min(0.97, 4*math.Sin(2*math.Pi*220*t)*math.Sin(2*math.Pi*3*t+1)+2*math.Sin(2*math.Pi*1700*t)))
		return v, 0.9 * v
	})
	if top, _, _ := topOf(t, hot); top != "safe" {
		t.Errorf("a loud master: %s", top)
	}
	// rumble: a lot of energy under 40 Hz is named in what the sound needs
	rumble := tone(rate, 20, func(t float64) (float64, float64) {
		v := 0.5*math.Sin(2*math.Pi*30*t) + 0.05*math.Sin(2*math.Pi*500*t)
		return v, v
	})
	if _, _, c := topOf(t, rumble); !has(c, "tight-bass") {
		t.Errorf("rumble: %v", c)
	}
	// channels that cancel in mono are named
	phase := tone(rate, 10, func(t float64) (float64, float64) {
		v := 0.3 * math.Sin(2*math.Pi*500*t)
		return v, -v
	})
	if _, _, c := topOf(t, phase); !has(c, "mono") {
		t.Errorf("channels in opposite phase: %v", c)
	}
}

// -preset auto takes a preset that exists
func TestAutoIsAPreset(t *testing.T) {
	if _, err := find(Auto(Analyze(music(32000, 12)))); err != nil {
		t.Error(err)
	}
}

// a peak normalize brings the true peak to the level asked, with one gain and nothing over it; with the safe preset the shape of the sound is untouched
func TestPeakNormalize(t *testing.T) {
	a := music(32000, 8)
	for _, peak := range []float64{-1, -3, -0.2} {
		p, _ := find("safe")
		res, rep, err := Master(a, p, Options{Amount: 1, Peak: &peak})
		if err != nil {
			t.Fatal(err)
		}
		if tp := db(maxOf(truePeaks(res.Ch))); math.Abs(tp-peak) > 0.01 {
			t.Errorf("peak %.1f: the true peak is %.3f", peak, tp)
		}
		if !rep.Peaked || rep.Limiter != 0 {
			t.Errorf("peak %.1f: peaked %v, limiter %.1f", peak, rep.Peaked, rep.Limiter)
		}
		// one gain: every sample is the input times the same number
		k := res.Ch[0][1000] / a.Ch[0][1000]
		for i := 0; i < a.Frames(); i += 211 {
			if a.Ch[0][i] != 0 && math.Abs(res.Ch[0][i]/a.Ch[0][i]-k) > 1e-9 {
				t.Fatalf("peak %.1f: the gain at sample %d is %v, it was %v", peak, i, res.Ch[0][i]/a.Ch[0][i], k)
			}
		}
	}
	// a preset that compresses is normalized as well, and it does not reach for its loudness
	peak := -1.0
	p, _ := find("loud")
	res, rep, err := Master(a, p, Options{Amount: 1, Peak: &peak})
	if err != nil {
		t.Fatal(err)
	}
	if tp := db(maxOf(truePeaks(res.Ch))); math.Abs(tp+1) > 0.01 || math.Abs(rep.Out.Integrated-p.Target) < 0.5 {
		t.Errorf("loud with a peak: true peak %.3f, loudness %.1f (the target is %.1f)", tp, rep.Out.Integrated, p.Target)
	}
}
