package main

import (
	"math"
)

// ---- filters: the biquads of the Audio EQ Cookbook (Robert Bristow-Johnson), in float64, one filter to a channel ----

type biquad struct {
	b0, b1, b2, a1, a2 float64
	z1, z2             float64
}

func (f *biquad) process(x float64) float64 {
	y := f.b0*x + f.z1
	f.z1 = f.b1*x - f.a1*y + f.z2
	f.z2 = f.b2*x - f.a2*y
	return y
}

// run filters a whole channel in place
func (f *biquad) run(x []float64) {
	for i, v := range x {
		x[i] = f.process(v)
	}
}

func newBiquad(b0, b1, b2, a0, a1, a2 float64) biquad {
	return biquad{b0: b0 / a0, b1: b1 / a0, b2: b2 / a0, a1: a1 / a0, a2: a2 / a0}
}

// limitFreq keeps a frequency under the Nyquist
func limitFreq(f, sr float64) float64 { return math.Max(10, math.Min(f, sr*0.45)) }

func lowPass(f, q, sr float64) biquad {
	w := 2 * math.Pi * limitFreq(f, sr) / sr
	c, al := math.Cos(w), math.Sin(w)/(2*q)
	return newBiquad((1-c)/2, 1-c, (1-c)/2, 1+al, -2*c, 1-al)
}

func highPass(f, q, sr float64) biquad {
	w := 2 * math.Pi * limitFreq(f, sr) / sr
	c, al := math.Cos(w), math.Sin(w)/(2*q)
	return newBiquad((1+c)/2, -(1 + c), (1+c)/2, 1+al, -2*c, 1-al)
}

func peaking(f, q, gain, sr float64) biquad {
	w := 2 * math.Pi * limitFreq(f, sr) / sr
	a := math.Pow(10, gain/40)
	c, al := math.Cos(w), math.Sin(w)/(2*q)
	return newBiquad(1+al*a, -2*c, 1-al*a, 1+al/a, -2*c, 1-al/a)
}

func lowShelf(f, gain, sr float64) biquad {
	w := 2 * math.Pi * limitFreq(f, sr) / sr
	a := math.Pow(10, gain/40)
	c, s := math.Cos(w), math.Sin(w)
	beta := 2 * math.Sqrt(a) * s / math.Sqrt2 // a shelf slope of 1
	return newBiquad(a*((a+1)-(a-1)*c+beta), 2*a*((a-1)-(a+1)*c), a*((a+1)-(a-1)*c-beta),
		(a+1)+(a-1)*c+beta, -2*((a-1)+(a+1)*c), (a+1)+(a-1)*c-beta)
}

func highShelf(f, gain, sr float64) biquad {
	w := 2 * math.Pi * limitFreq(f, sr) / sr
	a := math.Pow(10, gain/40)
	c, s := math.Cos(w), math.Sin(w)
	beta := 2 * math.Sqrt(a) * s / math.Sqrt2
	return newBiquad(a*((a+1)+(a-1)*c+beta), -2*a*((a-1)+(a+1)*c), a*((a+1)+(a-1)*c-beta),
		(a+1)-(a-1)*c+beta, 2*((a-1)-(a+1)*c), (a+1)-(a-1)*c-beta)
}

// Filt is a filter of the tone stage before the bands: "hp" (a high pass of 12 dB an octave), "lp", "low" (a low shelf), "high" (a high shelf) or "bell" (a peak, with a Q)
type Filt struct {
	Kind string
	Freq float64
	Gain float64 // dB, for the shelves and the bell
	Q    float64 // for the bell (1 when 0)
}

func (f Filt) design(sr float64) biquad {
	q := f.Q
	if q == 0 {
		q = 1
	}
	switch f.Kind {
	case "hp":
		return highPass(f.Freq, math.Sqrt2/2, sr)
	case "lp":
		return lowPass(f.Freq, math.Sqrt2/2, sr)
	case "low":
		return lowShelf(f.Freq, f.Gain, sr)
	case "high":
		return highShelf(f.Freq, f.Gain, sr)
	}
	return peaking(f.Freq, q, f.Gain, sr)
}

// ---- the crossover: Linkwitz-Riley filters of the fourth order (two Butterworth filters in a row), so the bands add up flat. The bands of the low side go through the
// all pass of the crossovers above them (the sum of an LR4 low pass and high pass is an all pass), so the phase is the same in every band ----

// lr4 is the low and the high pass of one crossover frequency, for one channel
type lr4 struct{ lp1, lp2, hp1, hp2 biquad }

func newLR4(f, sr float64) *lr4 {
	q := math.Sqrt2 / 2
	return &lr4{lp1: lowPass(f, q, sr), lp2: lowPass(f, q, sr), hp1: highPass(f, q, sr), hp2: highPass(f, q, sr)}
}

func (c *lr4) split(x float64) (lo, hi float64) {
	return c.lp2.process(c.lp1.process(x)), c.hp2.process(c.hp1.process(x))
}

func (c *lr4) allpass(x float64) float64 {
	lo, hi := c.split(x)
	return lo + hi
}

// splitBands splits a channel into len(freqs)+1 bands that add up to the channel (with a phase shift: the sum of the bands is an all pass of it)
func splitBands(x []float64, freqs []float64, sr float64) [][]float64 {
	n := len(freqs) + 1
	bands := make([][]float64, n)
	for i := range bands {
		bands[i] = make([]float64, len(x))
	}
	// a crossover for each frequency, and for every band under it the all pass of the crossovers above it
	cross := make([]*lr4, len(freqs))
	aps := make([][]*lr4, n) // aps[i][k]: the all pass of band i for the crossover i+1+k
	for i := range cross {
		cross[i] = newLR4(freqs[i], sr)
	}
	for i := range n {
		for j := i + 1; j < n-1; j++ {
			aps[i] = append(aps[i], newLR4(freqs[j], sr))
		}
	}
	for t, v := range x {
		rest := v
		for i := range n {
			var lo float64
			if i < n-1 {
				lo, rest = cross[i].split(rest)
			} else {
				lo = rest
			}
			for _, ap := range aps[i] {
				lo = ap.allpass(lo)
			}
			bands[i][t] = lo
		}
	}
	return bands
}

// ---- the compressor of a band (or of the whole sound): a detector of the power of the louder channel, a soft knee, and the gain reduction smoothed by an attack and a release ----

// Comp is a compressor. The threshold is not in dB of the file: it is Offset dB above the level the band keeps on the whole (the average power of the sound, measured first), so a
// preset means the same for a quiet sound and a loud one
type Comp struct {
	Offset  float64 // dB above the average level of the band
	Ratio   float64 // 1 is off
	Knee    float64 // dB
	Attack  float64 // ms
	Release float64 // ms
	Detect  float64 // ms, the time of the detector's average (the low bands need a slow one, or they distort)
	Mix     float64 // 0 dry, 1 compressed (parallel compression in between), 0 is 1
}

// gain computer: the reduction (dB, positive) for a level and a threshold
func reduction(level, thr, ratio, knee float64) float64 {
	over := level - thr
	switch {
	case 2*over < -knee:
		return 0
	case 2*math.Abs(over) <= knee:
		x := over + knee/2
		return (1 - 1/ratio) * x * x / (2 * knee)
	}
	return over * (1 - 1/ratio)
}

// compress compresses the two channels (r may be the same slice as l for a mono sound: then it is done once) in place, and says the average and the most reduction, in dB
func compress(l, r []float64, c Comp, thr, sr float64) (avg, peak float64) {
	if c.Ratio <= 1 {
		return 0, 0
	}
	mono := len(r) == 0
	if c.Mix == 0 {
		c.Mix = 1
	}
	det := math.Exp(-1 / (math.Max(c.Detect, 0.1) * 1e-3 * sr))
	att := math.Exp(-1 / (math.Max(c.Attack, 0.05) * 1e-3 * sr))
	rel := math.Exp(-1 / (math.Max(c.Release, 1) * 1e-3 * sr))
	const ln10over20 = math.Ln10 / 20
	var pow, gr, sum float64
	for i := range l {
		a := l[i] * l[i]
		if !mono {
			a = math.Max(a, r[i]*r[i])
		}
		pow = det*pow + (1-det)*a
		level := 10 * math.Log10(pow+1e-20)
		target := reduction(level, thr, c.Ratio, c.Knee)
		if target > gr {
			gr = att*gr + (1-att)*target
		} else {
			gr = rel*gr + (1-rel)*target
		}
		g := math.Exp(-gr * ln10over20)
		g = 1 - c.Mix + c.Mix*g
		l[i] *= g
		if !mono {
			r[i] *= g
		}
		sum += gr
		if gr > peak {
			peak = gr
		}
	}
	return sum / float64(len(l)), peak
}

// bandLevel is the average level of a band in dB, as the compressor's detector sees it (the power of the louder channel), over the stretches where there is sound (the blocks of 100 ms
// that are not more than 45 dB under the loudest)
func bandLevel(l, r []float64, sr float64) float64 {
	block := max(1, int(0.1*sr))
	var powers []float64
	for s := 0; s < len(l); s += block {
		e := min(len(l), s+block)
		sum := 0.0
		for i := s; i < e; i++ {
			a := l[i] * l[i]
			if len(r) > 0 {
				a = math.Max(a, r[i]*r[i])
			}
			sum += a
		}
		powers = append(powers, sum/float64(e-s))
	}
	loud := 0.0
	for _, p := range powers {
		loud = math.Max(loud, p)
	}
	total, n := 0.0, 0
	for _, p := range powers {
		if p > loud*math.Pow(10, -4.5) {
			total += p
			n++
		}
	}
	if n == 0 {
		return -120
	}
	return 10 * math.Log10(total/float64(n)+1e-20)
}

// softClip is the saturation of a band: amount (0 to 1) drives the tanh, relative to ref (a level a few dB over the band's average, where it starts to bite)
func softClip(x []float64, amount, ref float64) {
	if amount <= 0 || ref <= 0 {
		return
	}
	drive := 1 + 2.5*amount
	for i, v := range x {
		x[i] = ref * math.Tanh(drive*v/ref) / drive
	}
}

// ---- the loudness: BS.1770-4 (the K weighting, blocks of 400 ms, two gates), the loudest 300 ms for the short sounds, the loudness range, and the true peak ----

// kWeight filters a channel with the two filters of the K weighting (a shelf of +4 dB over 1.5 kHz and a high pass at 38 Hz), for any sample rate
func kWeight(x []float64, sr float64) []float64 {
	f0, g, q := 1681.974450955533, 3.999843853973347, 0.7071752369554196
	k := math.Tan(math.Pi * f0 / sr)
	vh := math.Pow(10, g/20)
	vb := math.Pow(vh, 0.4996667741545416)
	a0 := 1 + k/q + k*k
	shelf := biquad{b0: (vh + vb*k/q + k*k) / a0, b1: 2 * (k*k - vh) / a0, b2: (vh - vb*k/q + k*k) / a0, a1: 2 * (k*k - 1) / a0, a2: (1 - k/q + k*k) / a0}
	f0, q = 38.13547087602444, 0.5003270373238773
	k = math.Tan(math.Pi * f0 / sr)
	a0 = 1 + k/q + k*k
	hp := biquad{b0: 1, b1: -2, b2: 1, a1: 2 * (k*k - 1) / a0, a2: (1 - k/q + k*k) / a0}
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = hp.process(shelf.process(v))
	}
	return out
}

// weightedPower is the mean square of the K weighted channels added up (the first one only for a mono sound), as a running sum
func weightedPower(ch [][]float64, sr float64, mono bool) []float64 {
	n := len(ch[0])
	if mono {
		ch = ch[:1]
	}
	sq := make([]float64, n)
	for _, c := range ch {
		w := kWeight(c, sr)
		for i, v := range w {
			sq[i] += v * v
		}
	}
	return sq
}

const lufsOffset = -0.691

func lufs(power float64) float64 { return lufsOffset + 10*math.Log10(power+1e-20) }

// blockPowers is the mean square of every block of the running sum of squares (blocks of win samples, every hop)
func blockPowers(sq []float64, win, hop int) []float64 {
	if len(sq) < win { // a short sound: one block, the rest silence
		sum := 0.0
		for _, v := range sq {
			sum += v
		}
		return []float64{sum / float64(win)}
	}
	cs := make([]float64, len(sq)+1)
	for i, v := range sq {
		cs[i+1] = cs[i] + v
	}
	var out []float64
	for s := 0; s+win <= len(sq); s += hop {
		out = append(out, (cs[s+win]-cs[s])/float64(win))
	}
	return out
}

// integrated is the loudness of the whole sound (BS.1770-4, LUFS), the true value for a mono sound counted for one channel
func integrated(ch [][]float64, sr float64, mono bool) float64 {
	sq := weightedPower(ch, sr, mono)
	return integratedOf(blockPowers(sq, int(0.4*sr), int(0.1*sr)))
}

func integratedOf(blocks []float64) float64 {
	gate := func(min float64) (float64, int) {
		sum, n := 0.0, 0
		for _, p := range blocks {
			if lufs(p) > min {
				sum += p
				n++
			}
		}
		if n == 0 {
			return 0, 0
		}
		return sum / float64(n), n
	}
	mean, n := gate(-70)
	if n == 0 {
		return -120
	}
	mean, n = gate(lufs(mean) - 10)
	if n == 0 {
		return -120
	}
	return lufs(mean)
}

// loudest300 is the loudness of the loudest 300 ms (a sound shorter than that spread over it: a very short sound is less loud than a long one of the same level, as the ear hears it): for sound effects
func loudest300(ch [][]float64, sr float64, mono bool) float64 {
	sq := weightedPower(ch, sr, mono)
	w := int(0.3 * sr)
	best := 0.0
	for _, p := range blockPowers(sq, w, max(1, w/8)) {
		best = math.Max(best, p)
	}
	return lufs(best)
}

// loudnessRange is the spread of the short term loudness (3 s windows, every second): the 10th to the 95th percentile of what is not silence (the EBU R128 range, LU)
func loudnessRange(ch [][]float64, sr float64, mono bool) float64 {
	sq := weightedPower(ch, sr, mono)
	blocks := blockPowers(sq, int(3*sr), int(sr))
	if len(sq) < int(3*sr) {
		return 0
	}
	var vals []float64
	sum, n := 0.0, 0
	for _, p := range blocks {
		if lufs(p) > -70 {
			sum += p
			n++
		}
	}
	if n == 0 {
		return 0
	}
	rel := lufs(sum/float64(n)) - 20
	for _, p := range blocks {
		if l := lufs(p); l > -70 && l > rel {
			vals = append(vals, l)
		}
	}
	if len(vals) < 2 {
		return 0
	}
	sortFloats(vals)
	pick := func(q float64) float64 { return vals[min(len(vals)-1, int(q*float64(len(vals))))] }
	return pick(0.95) - pick(0.10)
}

func sortFloats(v []float64) {
	// a small insertion into a sorted order is enough for the number of windows of a song
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] < v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}

// the true peak: the peak of the sound as the converter will draw it, found by interpolating four times (a windowed sinc of 12 points)
var tpTaps = func() [3][12]float64 {
	var t [3][12]float64
	for p := range 3 {
		frac := float64(p+1) / 4
		for k := range 12 {
			x := float64(k-5) - frac // the distance of the tap from the new sample, in samples
			s := 1.0
			if x != 0 {
				s = math.Sin(math.Pi*x) / (math.Pi * x)
			}
			w := 0.5 + 0.5*math.Cos(math.Pi*x/6.5) // a Hann window over the 13 samples round the new one
			t[p][k] = s * w
		}
	}
	return t
}()

// truePeaks gives, for every sample, the highest absolute value of the sample and the three that come between it and the next (over the channels)
func truePeaks(ch [][]float64) []float64 {
	n := len(ch[0])
	out := make([]float64, n)
	for _, x := range ch {
		for i := range n {
			m := math.Abs(x[i])
			for p := range 3 {
				s := 0.0
				for k := range 12 {
					j := i + k - 5
					if j >= 0 && j < n {
						s += x[j] * tpTaps[p][k]
					}
				}
				m = math.Max(m, math.Abs(s))
			}
			out[i] = math.Max(out[i], m)
		}
	}
	return out
}

func maxOf(v []float64) float64 {
	m := 0.0
	for _, x := range v {
		m = math.Max(m, x)
	}
	return m
}

func db(x float64) float64 { return 20 * math.Log10(x+1e-12) }

// ---- the limiter: it looks ahead, takes the gain down in time to meet every peak (true peaks), and lets go slowly ----

// limit brings the true peak of the channels (in place) under the ceiling (dB), looking ahead lookMs and letting go over relMs; it says the most gain it took off, dB
func limit(ch [][]float64, ceiling, lookMs, relMs, sr float64) float64 {
	n := len(ch[0])
	c := math.Pow(10, ceiling/20)
	peaks := truePeaks(ch)
	need := make([]float64, n)
	for i, p := range peaks {
		need[i] = 1
		if p > c {
			need[i] = c / p
		}
	}
	look := max(1, int(lookMs*1e-3*sr))
	// the lowest gain needed in the next look samples (a monotonic queue)
	low := make([]float64, n)
	deque := make([]int, 0, look+1)
	for i := n - 1; i >= 0; i-- {
		for len(deque) > 0 && need[deque[len(deque)-1]] >= need[i] {
			deque = deque[:len(deque)-1]
		}
		deque = append(deque, i)
		for deque[0] > i+look {
			deque = deque[1:]
		}
		low[i] = need[deque[0]]
	}
	// averaged over the look samples before every sample: the gain comes down over the lookahead, and is at or under the need at the peak
	cs := make([]float64, n+1)
	for i, v := range low {
		cs[i+1] = cs[i] + v
	}
	rel := math.Exp(-1 / (math.Max(relMs, 1) * 1e-3 * sr))
	gain := make([]float64, n)
	g, deepest := 1.0, 1.0
	for i := range n {
		from := max(0, i-look+1)
		smooth := (cs[i+1] - cs[from]) / float64(i+1-from)
		g = g + (1-g)*(1-rel) // letting go
		if smooth < g {
			g = smooth
		}
		gain[i] = g
		deepest = math.Min(deepest, g)
	}
	for _, x := range ch {
		for i := range x {
			x[i] *= gain[i]
		}
	}
	// the gain between the samples can make a peak a little higher than the ones it was found for: a last trim
	if tp := maxOf(truePeaks(ch)); tp > c*1.0005 {
		trim := c / tp
		for _, x := range ch {
			for i := range x {
				x[i] *= trim
			}
		}
		deepest *= trim
	}
	return math.Max(0, -db(deepest))
}
