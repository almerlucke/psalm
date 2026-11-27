package grains

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/almerlucke/psalm"
)

func waitPitch(t *testing.T, f *testSample) {
	t.Helper()
	m := pitchMapOf(f)
	for i := 0; i < 500 && !m.ready.Load(); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if !m.ready.Load() {
		t.Fatal("the pitch map is not made")
	}
}

func tone(freq float64) []float64 {
	x := make([]float64, pitchWin)
	for i := range x {
		x[i] = 0.5 * math.Sin(2*math.Pi*freq*float64(i)/pitchRate)
	}
	return x
}

func TestDetectPitch(t *testing.T) {
	for _, f := range []float64{110, 220, 261.63, 440, 880} {
		p, ok := detectPitch(tone(f), pitchRate)
		want := 69 + 12*math.Log2(f/440)
		if !ok || math.Abs(p-want) > 0.05 {
			t.Fatalf("%v Hz: got %v (%v), want %v", f, p, ok, want)
		}
	}
	// a noise has no pitch
	rng := rand.New(rand.NewSource(1))
	x := make([]float64, pitchWin)
	for i := range x {
		x[i] = rng.Float64() - 0.5
	}
	if p, ok := detectPitch(x, pitchRate); ok {
		t.Fatalf("a noise has the pitch %v", p)
	}
	// and a silence neither
	if _, ok := detectPitch(make([]float64, pitchWin), pitchRate); ok {
		t.Fatal("a silence has a pitch")
	}
}

func TestPitchMapOfARecording(t *testing.T) {
	s := segments(1, 220, 440)
	waitPitch(t, s)
	src := NewSampleSource(s)
	for _, c := range []struct{ at, want float64 }{{0.5, 57}, {1.5, 69}} {
		p, ok := src.(Pitched).PitchAt(c.at * sr)
		if !ok || math.Abs(p-c.want) > 0.1 {
			t.Fatalf("at %v s: %v (%v), want %v", c.at, p, ok, c.want)
		}
	}
}

// a sound that is sung a third of a semitone sharp is put on the note
func TestTunePutsGrainsOnTheNote(t *testing.T) {
	sharp := 440 * math.Exp2(0.3/12)
	s := sine(sharp, 2)
	waitPitch(t, s)
	cfg := base()
	cfg.Sample = s
	cfg.Scan = 1
	cfg.GrainSize = 300
	cfg.Density = 12
	binHz := sr / 16384
	if f := peakFrequency(renderLong(cfg, psalm.Message{"pitch": 69.0}, 120)); math.Abs(f-sharp) > 2*binHz {
		t.Fatalf("without the tuning the sound should stay at %v Hz, got %v", sharp, f)
	}
	if f := peakFrequency(renderLong(cfg, psalm.Message{"pitch": 69.0, "tune": 1.0}, 120)); math.Abs(f-440) > 2*binHz {
		t.Fatalf("tuned: want 440 Hz, got %v", f)
	}
}

// the scale decides which note: the sound is a quarter tone above a C sharp, the scale is C major without it, so it goes to C
func TestTuneToTheScale(t *testing.T) {
	f0 := 440 * math.Exp2((61.4-69)/12) // MIDI 61.4
	s := sine(f0, 2)
	waitPitch(t, s)
	cfg := base()
	cfg.Sample = s
	cfg.RootNote = 61.4
	cfg.Scan = 1
	cfg.GrainSize = 300
	cfg.Density = 12
	cfg.Scale = ScaleNamed("major")
	cfg.ScaleRoot = 60
	got := peakFrequency(renderLong(cfg, psalm.Message{"pitch": 61.4, "tune": 1.0}, 120))
	// the note 61.4 is held to the scale first (61.4 -> 62, D), the sound with it, 61.4 + (62-61.4) = 62 which is a tone of the scale: D
	want := 440 * math.Exp2((62-69)/12.0)
	if math.Abs(got-want) > 3 {
		t.Fatalf("want %v Hz (D), got %v", want, got)
	}
}

// the pitch of a live sound is followed as it is heard
func TestTuneLive(t *testing.T) {
	sharp := 440 * math.Exp2(0.3/12)
	for _, tune := range []float64{0, 1} {
		rec := NewRecorder(2)
		cfg := DefaultConfig()
		cfg.Source = rec.Source()
		cfg.RootNote = 69
		cfg.StereoSpread, cfg.Spray, cfg.Position, cfg.Density, cfg.GrainSize = 0, 0, 0.1, 50, 120
		cfg.Tune = tune
		v := New(cfg)
		n := v.Config().BufferSize
		phase := 0.0
		feed := func() {
			for c := range 2 {
				for i := range n {
					rec.Input(0).Channels[c][i] = float32(math.Sin(2 * math.Pi * (phase + sharp*float64(i)/sr)))
				}
			}
			phase += sharp * float64(n) / sr
			rec.Synthesize()
		}
		for range 60 {
			feed()
		}
		v.NoteOn(0.5, psalm.Message{"pitch": 69.0}, psalm.CtrlTick{}, v.Config())
		var out []float64
		for range 80 {
			feed()
			v.Synthesize()
			for _, s := range v.Output(0).Channels[0] {
				out = append(out, float64(s))
			}
		}
		out = out[8*n:]
		want := sharp
		if tune == 1 {
			want = 440
		}
		if f := peakFrequency(out); math.Abs(f-want) > 6 {
			t.Fatalf("tune %v: want %v Hz, got %v", tune, want, f)
		}
	}
}

func TestMoreModSources(t *testing.T) {
	cfg := base()
	cfg.Mods[0] = Mod{Source: ModAlt, Dest: ModPitch, Amount: 1, Rate: 1}
	cfg.Mods[1] = Mod{Source: ModWalk, Dest: ModPan, Amount: 1, Rate: 1}
	cfg.Mods[2] = Mod{Source: ModGauss, Dest: ModAmp, Amount: 1, Rate: 1}
	cfg.Mods[3] = Mod{Source: ModCount, Dest: ModSpray, Amount: 1, Rate: 1}
	v := New(cfg)
	prev, sumAbs := 0.0, 0.0
	for i := range 400 {
		v.stepMods()
		if a := v.modValue(ModPitch); a != float64(1-2*(i%2)) {
			t.Fatalf("grain %d: the alternation is %v", i, a)
		}
		w := v.modValue(ModPan)
		if w < -1 || w > 1 || math.Abs(w-prev) > 0.21 {
			t.Fatalf("grain %d: the walk jumps or leaves its bounds: %v after %v", i, w, prev)
		}
		prev = w
		g := v.modValue(ModAmp)
		if g < -1 || g > 1 {
			t.Fatalf("the bell of chance left -1..1: %v", g)
		}
		sumAbs += math.Abs(g)
	}
	if m := sumAbs / 400; m < 0.1 || m > 0.6 {
		t.Fatalf("the bell of chance averages %v", m)
	}
	if c := v.modValue(ModSpray); c != 0 {
		t.Fatalf("no grains sound, the count should be 0, got %v", c)
	}
	v.grains = make([]grain, 16)
	if c := v.modValue(ModSpray); math.Abs(c-0.5) > 1e-9 {
		t.Fatalf("16 grains of 32 should be 0.5, got %v", c)
	}
	// all of them together play and stay bounded
	out := run(New(cfg), psalm.Message{"pitch": 69.0}, 100)
	if r := rms(out); r < 0.001 || r > 5 || math.IsNaN(r) {
		t.Fatalf("level %v", r)
	}
}

func TestSpectralFreeze(t *testing.T) {
	f := sine(440, 2)
	src, err := NewSpectral(f, 4, 4096)
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Source = src
	cfg.RootNote = 69
	cfg.StereoSpread = 0
	cfg.GrainSize = 300
	cfg.Density = 12
	out := run(New(cfg), psalm.Message{"pitch": 69.0}, 140)[8*1024:]
	if r := rms(out); r < 0.01 {
		t.Fatalf("silent: %v", r)
	}
	if f := peakFrequency(out); math.Abs(f-440) > 25 {
		t.Fatalf("the frozen sine should stay near 440 Hz, got %v", f)
	}
	// steady: the first half is as loud as the second
	h := len(out) / 2
	if a, b := rms(out[:h]), rms(out[h:]); a/b < 0.7 || a/b > 1.4 {
		t.Fatalf("not steady: %v and %v", a, b)
	}
	// the position picks a frame of the recording: tones one after the other stay apart
	s2, _ := NewSpectral(segments(2, 220, 880), 8, 4096)
	cfg.Source = s2
	cfg.Position = 0
	lo := peakFrequency(run(New(cfg), psalm.Message{"pitch": 69.0}, 140)[8*1024:])
	cfg.Position = 1
	hi := peakFrequency(run(New(cfg), psalm.Message{"pitch": 69.0}, 140)[8*1024:])
	if math.Abs(lo-220) > 25 || math.Abs(hi-880) > 40 {
		t.Fatalf("the frames of the position: %v and %v Hz", lo, hi)
	}
}

func TestConvolve(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	h := make([]float64, 6)
	h[3] = 0.5
	y := convolve(x, h)
	if len(y) != 9 {
		t.Fatalf("length %d", len(y))
	}
	for i, v := range x {
		if math.Abs(y[i+3]-0.5*v) > 1e-9 {
			t.Fatalf("y[%d] = %v, want %v", i+3, y[i+3], 0.5*v)
		}
	}
}

func TestBloomIsAsLoudAndHasATail(t *testing.T) {
	dry := sine(440, 1)
	// a response with a tail: a few echoes
	ir := make([]float32, int(0.5*sr))
	for k := 0; k < 5; k++ {
		ir[k*int(0.1*sr)] = float32(math.Pow(0.6, float64(k)))
	}
	src, err := NewBloom(dry, &testSample{buf: ir, out: make([]float32, 1)})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := src.Span(), float64(len(dry.buf)+len(ir)-1); got != want {
		t.Fatalf("span %v want %v", got, want)
	}
	if l := src.Loudness(); math.Abs(l-0.7071) > 0.05 {
		t.Fatalf("loudness %v, the sine had 0.707", l)
	}
	cfg := DefaultConfig()
	cfg.Source = src
	cfg.RootNote = 69
	cfg.StereoSpread = 0
	if r := rms(run(New(cfg), psalm.Message{"pitch": 69.0}, 60)[4096:]); r < 0.01 {
		t.Fatalf("silent: %v", r)
	}
}

// a live source has slices too: the newest first, split where the level rose
func TestLiveSlices(t *testing.T) {
	rec := NewRecorder(2)
	v := New(func() Config {
		cfg := DefaultConfig()
		cfg.Source = rec.Source()
		cfg.RootNote = 69
		cfg.StereoSpread, cfg.Spray, cfg.Position, cfg.Density, cfg.GrainSize = 0, 0, 0.5, 40, 100
		cfg.Slices = 1
		return cfg
	}())
	n := v.Config().BufferSize
	// 0.1 s of silence, a tone of 220 Hz for 0.4 s, 0.4 s of silence and a tone of 440 Hz for 0.3 s
	seq := []struct{ freq, seconds float64 }{{0, 0.1}, {220, 0.4}, {0, 0.4}, {440, 0.3}}
	var all []float64
	for _, p := range seq {
		for i := 0; i < int(p.seconds*sr); i++ {
			x := 0.0
			if p.freq > 0 {
				x = 0.5 * math.Sin(2*math.Pi*p.freq*float64(i)/sr)
			}
			all = append(all, x)
		}
	}
	for start := 0; start+n <= len(all); start += n {
		for c := range 2 {
			for i := range n {
				rec.Input(0).Channels[c][i] = float32(all[start+i])
			}
		}
		rec.Synthesize()
	}
	b := rec.Source().(sliceable).sliceBounds(1)
	if len(b) != 4 || b[0] != 0 || b[3] != 1 || !(b[1] < b[2]) {
		t.Fatalf("the markers: %v", b)
	}
	if eq := rec.Source().(sliceable).sliceBounds(3); len(eq) != 9 {
		t.Fatalf("eight equal parts: %v", eq)
	}
	binHz := sr / 16384
	for _, c := range []struct {
		slice int
		want  float64
	}{{0, 440}, {1, 220}} {
		v := New(v.cfg)
		v.cfg.Slice = c.slice
		v.cfg.Position = []float64{0.5, 0.9}[c.slice]
		out := run(v, psalm.Message{"pitch": 69.0}, 100)[8*n:]
		if f := peakFrequency(out); math.Abs(f-c.want) > 4*binHz {
			t.Fatalf("slice %d: want %v Hz, got %v", c.slice, c.want, f)
		}
	}
}

// the speed of a loop follows the tempo of the patch
func TestLoopBPM(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Sample = segments(1, 440, 880)
	cfg.RootNote = 69
	cfg.StereoSpread, cfg.Spray, cfg.Position, cfg.Density, cfg.GrainSize = 0, 0, 0, 40, 100
	at := func(loop float64) float64 {
		cfg.LoopBPM = loop
		out := run(New(cfg), psalm.Message{"pitch": 69.0}, 60) // 1.4 s
		return peakFrequency(out[int(0.55*sr) : int(0.55*sr)+16384])
	}
	// the patch goes at 120: a loop of 120 plays at its own speed (still in the first tone at 0.6 s), a loop of 60 at twice (in the second)
	if f := at(120); math.Abs(f-440) > 12 {
		t.Fatalf("same tempo: %v", f)
	}
	if f := at(60); math.Abs(f-880) > 12 {
		t.Fatalf("twice as fast: %v", f)
	}
}

// voices can feed each other: what a voice plays goes to a grain buffer, and another voice (or the same one) listens to that buffer by its name,
// with no cable round
func TestVoicesFeedEachOther(t *testing.T) {
	recA, recB := NewRecorder(1), NewRecorder(1)
	recA.SetName("crossA")
	recB.SetName("crossB")
	mk := func(listen string) *Voice {
		cfg := DefaultConfig()
		cfg.SourceKind = SourceLive
		cfg.Buffer = listen
		cfg.RootNote = 69
		cfg.StereoSpread, cfg.Spray, cfg.Position, cfg.Density, cfg.GrainSize = 0, 0, 0.1, 40, 100
		return New(cfg)
	}
	a, b := mk("crossB"), mk("crossA")
	n := a.Config().BufferSize
	a.NoteOn(0.5, psalm.Message{"pitch": 69.0}, psalm.CtrlTick{}, a.Config())
	b.NoteOn(0.5, psalm.Message{"pitch": 69.0}, psalm.CtrlTick{}, b.Config())
	seedPhase := 0.0
	var outB []float64
	for blk := range 400 {
		// a seed of a tone for the first nine tenths of a second, into B's buffer; every voice hears a tenth of a second back
		for c := range 2 {
			for i := range n {
				x := 0.0
				if blk*n < int(0.9*sr) {
					x = 0.5 * math.Sin(2*math.Pi*(seedPhase+440*float64(i)/sr))
				}
				recB.Input(0).Channels[c][i] = float32(x)
			}
		}
		seedPhase += 440 * float64(n) / sr
		recB.Synthesize()
		a.Synthesize()
		for c := range 2 {
			copy(recA.Input(0).Channels[c][:n], a.Output(0).Channels[c][:n])
		}
		recA.Synthesize()
		b.Synthesize()
		for _, s := range b.Output(0).Channels[0][:n] {
			outB = append(outB, float64(s))
		}
	}
	late := outB[len(outB)/4:]
	if r := rms(late); math.IsNaN(r) || r > 5 {
		t.Fatalf("out of bounds: %v", r)
	}
	if r := rms(outB[int(0.25*sr):int(0.6*sr)]); r < 0.005 {
		t.Fatalf("B did not hear A, which heard the seed: %v", r)
	}
	if f := peakFrequency(outB[int(0.25*sr) : int(0.25*sr)+16384]); math.Abs(f-440) > 12 {
		t.Fatalf("the tone should pass from voice to voice: %v Hz", f)
	}
}
