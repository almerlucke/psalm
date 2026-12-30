package gen

import (
	"math"
	"math/rand/v2"
	"sort"
	"sync"

	"github.com/almerlucke/psalm/synths/wavetable"
)

// drawn is how many times a cycle is drawn over for a frame by FromFunc (the same for the tables that keep their own cycle)
const drawn = 16

// The generators of this file follow the families of tables that wavetable synths (and the collections of tables made for them) are
// known for: phase distortion, walsh functions, a plucked string dying away, an operator that modulates itself, ring modulated FM,
// modulo (wrap around) distortion and FM of a sawtooth. Each sweeps one parameter over the frames, like the others.

// PDMode is the shape that phase distortion bends the phase into
type PDMode int

// The shapes of phase distortion (the Casio CZ ones: the phase of a cosine is bent, so the sine turns into a sawtooth, a square, a pulse and so on)
const (
	PDSaw    PDMode = iota // the first half of the cycle is hurried, the second stretched: a sine into a sawtooth
	PDSquare               // each half hurries to its end and waits there: a sine into a square
	PDPulse                // the cycle hurries to the middle and waits, then runs on: a narrowing pulse
	PDDouble               // the phase runs faster in the first half and stops in the second: a whole sine squeezed into the first half, then flat
	PDBend                 // the phase is bent like a curve (a power): a sine into a skewed sine with a sharp edge
	numPDModes
)

// PhaseDistortion bends the phase of a cosine (the Casio CZ synths' trick) by an amount that rises from 0 to 1 over the frames: the first frame is a sine,
// the last the shape of mode at its most bent. The result has the bright, resonant-less edge of a filtered analog wave without a filter
func PhaseDistortion(numFrames int, mode PDMode) *wavetable.Table {
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		return math.Cos(2 * math.Pi * bendPhase(mode, position, phase))
	})
}

// bendPhase warps a phase (0-1) by d (0-1) the way mode says; the result runs from 0 to 1 over the cycle too
func bendPhase(mode PDMode, d, p float64) float64 {
	switch mode {
	case PDSaw:
		m := 0.5 - 0.49*d // where the first half ends
		if p < m {
			return 0.5 * p / m
		}
		return 0.5 + 0.5*(p-m)/(1-m)
	case PDSquare:
		w := 1 - 0.98*d
		if p < 0.5 {
			return min(p/w, 0.5)
		}
		return 0.5 + min((p-0.5)/w, 0.5)
	case PDPulse:
		w := 1 - 0.95*d
		if p < 0.5 {
			return min(p/w, 0.5)
		}
		return 0.5 + (p - 0.5)
	case PDDouble:
		if p < 0.5 {
			return p * (1 + d)
		}
		return 0.5*(1+d) + (p-0.5)*(1-d)
	case PDBend:
		return math.Pow(p, 1+3*d)
	}
	return p
}

// Walsh morphs through the walsh functions, the square wave relatives that switch between +1 and -1 at fixed steps (what the Fourier basis is to sines, the
// walsh basis is to squares): the frames run from the first function to the one of sequency maxSequency (the number of sign changes in a cycle, up to 255), in
// order, each frame crossfading into the next. Low sequencies are the square and its simple multiples, high ones are digital, buzzing and noisy
func Walsh(numFrames int, maxSequency int) *wavetable.Table {
	maxSequency = max(2, min(maxSequency, 255))
	bits := 1
	for 1<<bits <= maxSequency {
		bits++
	}
	steps := 1 << bits
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		x := position * float64(maxSequency-1)
		k := min(int(x), maxSequency-2)
		frac := x - float64(k)
		at := int(phase * float64(steps))
		return walsh(k+1, at, bits)*(1-frac) + walsh(k+2, at, bits)*frac
	})
}

// walsh is the walsh function of sequency s at step at (of 2^bits): the sign of the parity of the bits that the Gray code of s shares with the step read from its top
// bit down (the walsh functions ordered by their sequency: the first is the square, the next switches twice as often, and so on)
func walsh(s, at, bits int) float64 {
	g := s ^ (s >> 1)
	rev := 0
	for i := range bits {
		rev |= (at >> i & 1) << (bits - 1 - i)
	}
	parity := 0
	for n := g & rev; n != 0; n &= n - 1 {
		parity ^= 1
	}
	if parity == 1 {
		return -1
	}
	return 1
}

// Karplus is a plucked string dying away, a frame for each moment: the first is a cycle of noise (the pluck, all harmonics), every frame after it is the cycle
// averaged with its neighbours (Karplus and Strong's delay line, which takes the highs off a little more every round), so the harmonics fall from the top and
// the last frame is a soft, dark wave. maxRounds is how many rounds of averaging the last frame has had (a few hundred); seed makes the noise
func Karplus(numFrames int, maxRounds int, seed uint64) *wavetable.Table {
	const n = 128
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	cycle := make([]float64, n)
	for i := range cycle {
		cycle[i] = rng.Float64()*2 - 1
	}
	maxRounds = max(1, maxRounds)
	// the cycle at every round, kept as far as the table needs
	rounds := make([][]float64, maxRounds+1)
	rounds[0] = cycle
	for r := 1; r <= maxRounds; r++ {
		prev, next := rounds[r-1], make([]float64, n)
		for i := range n {
			next[i] = 0.5 * (prev[i] + prev[(i+1)%n])
		}
		rounds[r] = next
	}
	// the string loses its highs, not its loudness (the amplitude envelope of the note takes care of that): every round has the strength of the first
	rms := func(c []float64) float64 {
		mean, sum := 0.0, 0.0
		for _, x := range c {
			mean += x / n
		}
		for _, x := range c {
			sum += (x - mean) * (x - mean)
		}
		return math.Sqrt(sum / n)
	}
	first := rms(cycle)
	for r := range rounds {
		mean := 0.0
		for _, x := range rounds[r] {
			mean += x / n
		}
		g := first / max(rms(rounds[r]), 1e-9)
		for i, x := range rounds[r] {
			rounds[r][i] = (x - mean) * g
		}
	}
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		// the position is squared: the first frames step through the first rounds slowly, where the highs fall fastest, and the last through many
		r := math.Pow(position, 2) * float64(maxRounds)
		lo := min(int(r), maxRounds-1)
		frac := r - float64(lo)
		x := phase * n
		i := int(x)
		f := x - float64(i)
		get := func(c []float64) float64 { return c[i%n]*(1-f) + c[(i+1)%n]*f }
		return get(rounds[lo])*(1-frac) + get(rounds[min(lo+1, maxRounds)])*frac
	})
}

// SelfFeedbackFM is one operator that modulates itself (a sine whose phase is moved by its own last sample, as the operators of the DX synths do): the feedback rises
// from 0 to maxFeedback over the frames, bending the sine into a sawtooth and, higher, into noise that stays pitched at the edge of chaos
func SelfFeedbackFM(numFrames int, maxFeedback float64) *wavetable.Table {
	n := FrameSize * drawn
	cycle := make([]float64, n)
	last := math.NaN()
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		if position != last {
			last = position
			beta := position * maxFeedback
			y := 0.0
			// three passes: the first two settle the feedback, the third is the cycle
			for pass := range 3 {
				for j := range n {
					y = math.Sin(2*math.Pi*float64(j)/float64(n) + beta*y)
					if pass == 2 {
						cycle[j] = y
					}
				}
			}
		}
		return cycle[min(int(phase*float64(n)), n-1)]
	})
}

// RingFM multiplies a sine by an FM tone (ring modulation of a modulated carrier): sin(p) * sin(ratio p + index sin(p)) with the index rising from 0 to maxIndex.
// The product keeps the sum and the difference of the two, so the spectrum is sparse and metallic, not full like a plain FM
func RingFM(numFrames int, ratio int, maxIndex float64) *wavetable.Table {
	ratio = max(1, ratio)
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		p := 2 * math.Pi * phase
		return math.Sin(p) * math.Sin(float64(ratio)*p+position*maxIndex*math.Sin(p))
	})
}

// Modulo wraps a sine around instead of folding it (a sine times a gain, kept between -1 and 1 by taking the remainder: what goes over the top comes back in at the bottom):
// the gain rises from 1 to maxGain, each wrap adds a jump, so the table goes from a sine to a digital, edgy sawtooth stack
func Modulo(numFrames int, maxGain float64) *wavetable.Table {
	maxGain = max(1, maxGain)
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		g := 1 + position*(maxGain-1)
		x := g*math.Sin(2*math.Pi*phase) + 1
		return x - 2*math.Floor(x/2) - 1
	})
}

// SawFM is FM of a sawtooth: a sawtooth carrier whose phase is moved by a sine at ratio (a whole number) times its frequency, the index rising from 0 to maxIndex
// (in cycles of the carrier). It keeps the edge of the sawtooth while the modulation breaks its spectrum into sidebands
func SawFM(numFrames int, ratio int, maxIndex float64) *wavetable.Table {
	ratio = max(1, ratio)
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		p := phase + position*maxIndex*math.Sin(2*math.Pi*float64(ratio)*phase)/(2*math.Pi)
		return 2*(p-math.Floor(p)) - 1
	})
}

// Bell is a struck bell dying away, a frame for each moment: the first has the partials of a bell (a few sparse, high ones next to the fundamental,
// whole number ratios so the cycle closes) and the higher a partial, the faster it dies as the position rises, until a soft tone is left
func Bell(numFrames int) *wavetable.Table {
	partials := map[int]float64{1: 1, 2: 0.5, 3: 0.35, 4: 0.6, 6: 0.4, 7: 0.25, 9: 0.3, 11: 0.2, 13: 0.15, 16: 0.1}
	return fromLevels(numFrames, 16, func(position float64, levels []float64) {
		for k, a := range partials {
			levels[k-1] = a * math.Exp(-position*float64(k-1)*0.45)
		}
	})
}

// Stretch is a sawtooth whose partials are pushed apart: partial k sits at the harmonic round(k*stretch), the stretch rising from 1 (a sawtooth) to
// maxStretch over the frames (a partial between two harmonics is shared by both, so a sweep glides), so the spectrum gets sparser and metallic, like a stiff string or a plate
func Stretch(numFrames int, maxStretch float64) *wavetable.Table {
	if !(maxStretch >= 1) || math.IsInf(maxStretch, 0) { // also NaN
		maxStretch = 1
	}
	const partials = 60
	return fromLevels(numFrames, partials, func(position float64, levels []float64) {
		stretch := 1 + position*(maxStretch-1)
		for k := 1; k <= partials; k++ {
			// a partial between two harmonics is shared by them, so the partials glide as the position moves
			x := float64(k) * stretch
			lo := int(x)
			frac := x - float64(lo)
			if lo >= 1 && lo <= len(levels) {
				levels[lo-1] += (1 - frac) / float64(k)
			}
			if lo+1 <= len(levels) {
				levels[lo] += frac / float64(k)
			}
		}
	})
}

// NoiseTilt is a fixed cycle of noise (random level for each of the first 300 harmonics, from seed) whose highs are taken away as the position rises: the tilt of
// the spectrum goes from flat (bright, hissing) to steep (dark, a rough low tone). The cycle repeats at the pitch, so it buzzes in tune, not like a hiss
func NoiseTilt(numFrames int, maxTilt float64, seed uint64) *wavetable.Table {
	if !(maxTilt >= 0) || math.IsInf(maxTilt, 0) { // also NaN
		maxTilt = 0
	}
	const harmonics = 300
	rng := rand.New(rand.NewPCG(seed, seed^0x2545f4914f6cdd1d))
	base := make([]float64, harmonics)
	for i := range base {
		base[i] = 0.2 + 0.8*rng.Float64()
	}
	return fromLevels(numFrames, harmonics, func(position float64, levels []float64) {
		tilt := position * maxTilt
		for k := 1; k <= harmonics; k++ {
			levels[k-1] = base[k-1] * math.Pow(float64(k), -tilt)
		}
	})
}

// HarmonicWalk is a formant peak that walks up a sawtooth spectrum: the sawtooth (partials 1/k, kept soft) is the body and a peak about one
// harmonic wide, crossfading from one harmonic to the next, sweeps from the fundamental up to the maxHarmonic'th as the position rises (and a
// little extra fundamental at the start), like a resonant filter swept over a voice: a vowel like sweep, not a whistle
func HarmonicWalk(numFrames int, maxHarmonic int) *wavetable.Table {
	maxHarmonic = max(2, min(maxHarmonic, 200))
	return fromLevels(numFrames, maxHarmonic, func(position float64, levels []float64) {
		for k := 1; k <= 3*maxHarmonic && k <= len(levels); k++ {
			levels[k-1] += 0.3 / float64(k)
		}
		x := position * float64(maxHarmonic-1)
		k := min(int(x), maxHarmonic-2)
		frac := x - float64(k)
		for _, h := range [][2]float64{{float64(k), 1 - frac}, {float64(k + 1), frac}} {
			i := int(h[0])
			levels[i] += h[1]
			// the flanks of the peak
			if i > 0 {
				levels[i-1] += 0.45 * h[1]
			}
			levels[i+1] += 0.45 * h[1]
		}
		levels[0] += 0.3 * (1 - position)
	})
}

// StackedFM is three operators in a chain, as on a small FM synth: a sine modulated by a sine at ratio1 which is itself modulated by a sine at ratio2 (the
// whole numbers are rounded up to 1 or more), the index rising from 0 to maxIndex. The inner modulation makes the sidebands branch, which gives the dense,
// glassy and clangorous sounds that one modulator can't
func StackedFM(numFrames int, ratio1, ratio2 int, maxIndex float64) *wavetable.Table {
	ratio1, ratio2 = max(1, ratio1), max(1, ratio2)
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		p := 2 * math.Pi * phase
		i := position * maxIndex
		return math.Sin(p + i*math.Sin(float64(ratio1)*p+0.7*i*math.Sin(float64(ratio2)*p)))
	})
}

// tables are the tables that have a name (to choose one by name), each made when it is asked for
var tables = map[string]func() *wavetable.Table{
	"brightness":   func() *wavetable.Table { return Brightness(32) },
	"pwm":          func() *wavetable.Table { return PWM(32, 0.05) },
	"sync":         func() *wavetable.Table { return Sync(32, 8) },
	"fm":           func() *wavetable.Table { return FM(32, 2, 8) },
	"fold":         func() *wavetable.Table { return Fold(32, 8, 0) },
	"vowels":       func() *wavetable.Table { return Vowels(32, 130) },
	"drawbars":     func() *wavetable.Table { return Drawbars(32, 9) },
	"random":       func() *wavetable.Table { return Random(32, 6, 32, 5) },
	"filter":       func() *wavetable.Table { return Filter(32, 4) },
	"resonance":    func() *wavetable.Table { return Resonance(32, 12) },
	"pdSaw":        func() *wavetable.Table { return PhaseDistortion(48, PDSaw) },
	"pdSquare":     func() *wavetable.Table { return PhaseDistortion(48, PDSquare) },
	"pdPulse":      func() *wavetable.Table { return PhaseDistortion(48, PDPulse) },
	"pdDouble":     func() *wavetable.Table { return PhaseDistortion(48, PDDouble) },
	"pdBend":       func() *wavetable.Table { return PhaseDistortion(48, PDBend) },
	"walsh":        func() *wavetable.Table { return Walsh(64, 63) },
	"karplus":      func() *wavetable.Table { return Karplus(48, 300, 7) },
	"selfFeedback": func() *wavetable.Table { return SelfFeedbackFM(48, 2.5) },
	"ringFM":       func() *wavetable.Table { return RingFM(48, 3, 6) },
	"modulo":       func() *wavetable.Table { return Modulo(48, 6) },
	"sawFM":        func() *wavetable.Table { return SawFM(48, 2, 6) },
	"bell":         func() *wavetable.Table { return Bell(48) },
	"stretch":      func() *wavetable.Table { return Stretch(48, 4) },
	"noiseTilt":    func() *wavetable.Table { return NoiseTilt(48, 1.6, 11) },
	"harmonicWalk": func() *wavetable.Table { return HarmonicWalk(48, 24) },
	"stackedFM":    func() *wavetable.Table { return StackedFM(48, 3, 5, 5) },
	"vector":       func() *wavetable.Table { return Crossfade(48, Sine, Triangle, Saw, Square, Sine) },
	"bitCrush":     func() *wavetable.Table { return Quantize(48, 3) },
	"steps":        func() *wavetable.Table { return Steps(48, 3) },
	"comb":         func() *wavetable.Table { return Comb(48, 0.4) },
	"saturate":     func() *wavetable.Table { return Saturate(48, 12) },
	"oddEven":      func() *wavetable.Table { return OddEven(48) },
	"foldBias":     func() *wavetable.Table { return Fold(48, 10, 0.3) },
	"bowPoint":     func() *wavetable.Table { return BowPoint(48, 0.06) },
	"mallet":       func() *wavetable.Table { return Mallet(32) },
	"tine":         func() *wavetable.Table { return Tine(32) },
	"reed":         func() *wavetable.Table { return Reed(32) },
	"octaves":      func() *wavetable.Table { return Octaves(32) },
	"pipe":         func() *wavetable.Table { return Pipe(32) },
	"wah":          func() *wavetable.Table { return Wah(48) },
	"triFold":      func() *wavetable.Table { return TriFold(48, 3.2) },
	"chaos":        func() *wavetable.Table { return Chaos(48) },
	"primes":       func() *wavetable.Table { return Primes(32) },
	"golden":       func() *wavetable.Table { return Golden(32) },
	"fractal":      func() *wavetable.Table { return Fractal(32) },
	"metalBar":     func() *wavetable.Table { return MetalBar(32) },
	"automaton":    func() *wavetable.Table { return Automaton(32) },
	"chirp":        func() *wavetable.Table { return Chirp(32) },
	"hpSweep":      func() *wavetable.Table { return HPSweep(32) },
	"squareSweep":  func() *wavetable.Table { return SquareSweep(32) },
	"echoes":       func() *wavetable.Table { return Echoes(32) },
	"fuzz":         func() *wavetable.Table { return Fuzz(32) },
	"sineSync":     func() *wavetable.Table { return SineSync(32) },
	"pulseSync":    func() *wavetable.Table { return PulseSync(32) },
	"fmPiano":      func() *wavetable.Table { return FMPiano(32) },
	"chorusSaw":    func() *wavetable.Table { return ChorusSaw(32) },
	"harmonium":    func() *wavetable.Table { return Harmonium(32) },
}

var (
	made   = map[string]*wavetable.Table{}
	madeMu sync.Mutex
)

// Names lists the tables that have a name, sorted
func Names() []string {
	out := make([]string, 0, len(tables))
	for n := range tables {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Named is the table of that name (nil when there is none): made once, the same table every time (tables are not changed after they are made, so voices can share it)
func Named(name string) *wavetable.Table {
	madeMu.Lock()
	defer madeMu.Unlock()
	if t, ok := made[name]; ok {
		return t
	}
	f, ok := tables[name]
	if !ok {
		return nil
	}
	t := f()
	made[name] = t
	return t
}

// PresetTables is the table that a wavetable preset is made for (by name, see Named): the presets of the other synth kinds work on any table, these
// are about what the table holds. A preset that is not here is played on the brightness table
var PresetTables = map[string]string{
	"pdBloom":       "pdSaw",
	"keyMorphKeys":  "fm",
	"touchPDPluck":  "pdSquare",
	"walshArp":      "walsh",
	"stringDies":    "karplus",
	"feedbackLead":  "selfFeedback",
	"ringBellMorph": "ringFM",
	"moduloDrone":   "modulo",
}

// For is the table to play a wavetable preset on: the one it is made for, else the brightness table
func For(preset string) *wavetable.Table {
	if name, ok := PresetTables[preset]; ok {
		return Named(name)
	}
	return Named("brightness")
}
