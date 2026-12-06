package main

import (
	"fmt"
	"math"
)

// Options is what a run takes besides the preset: what overrides it
type Options struct {
	Target  *float64 // LUFS, instead of the preset's
	Ceiling *float64 // dBTP, instead of the preset's
	Peak    *float64 // dBTP: a peak normalize, one gain that brings the true peak to this (no loudness target, no limiter: it replaces them)
	Amount  float64  // how much of the compression: 1 is the preset, 0 none, 1.5 half again (the ratios are scaled)
	Loop    string   // "auto", "on" or "off": a sound that loops is mastered as a ring, so the seam stays whole
	Bits    int      // of the file written, 0 is the preset's
	Seed    uint64   // of the dither
}

// Stats is what the meters say of a sound
type Stats struct {
	Integrated float64 // LUFS
	Short      float64 // LUFS of the loudest 300 ms
	Range      float64 // LU
	TruePeak   float64 // dBTP
	RMS        float64 // dB, of the whole sound
}

func stats(ch [][]float64, sr float64, mono bool) Stats {
	sum, n := 0.0, 0
	for _, c := range ch {
		for _, v := range c {
			sum += v * v
		}
		n += len(c)
	}
	return Stats{Integrated: integrated(ch, sr, mono), Short: loudest300(ch, sr, mono), Range: loudnessRange(ch, sr, mono),
		TruePeak: db(maxOf(truePeaks(ch))), RMS: 10 * math.Log10(sum/float64(max(1, n))+1e-20)}
}

// BandReport says what a band did
type BandReport struct {
	From, To  float64 // Hz (To 0 is the top)
	Level     float64 // dB, the average level
	Threshold float64 // dB
	AvgGR     float64 // dB
	MaxGR     float64 // dB
}

// Report is what a run did
type Report struct {
	Preset  string
	In, Out Stats
	Bands   []BandReport
	Glue    BandReport
	Limiter float64 // dB, the most the limiter took off
	Gain    float64 // dB, the gain before the limiter
	Target  float64 // LUFS aimed at
	Measure string
	Reached bool // the loudness is on the target (within 0.2 LU): when it is not, the ceiling does not let it go any louder
	Passes  int
	Peaked  bool // normalized to a peak, not to a loudness
	Loop    bool
	Bits    int
}

func (r Report) loud(s Stats) float64 {
	if r.Measure == "short" {
		return s.Short
	}
	return s.Integrated
}

// Master masters a sound with a preset
func Master(a *Audio, p Preset, opt Options) (*Audio, Report, error) {
	sr := float64(a.Rate)
	frames := a.Frames()
	if frames == 0 || len(a.Ch) == 0 {
		return nil, Report{}, fmt.Errorf("there is no sound")
	}
	if len(a.Ch) > 2 {
		return nil, Report{}, fmt.Errorf("%d channels: mono and stereo are what it masters", len(a.Ch))
	}
	inMono := len(a.Ch) == 1
	rep := Report{Preset: p.Name, Measure: p.Measure}
	rep.In = stats(a.Ch, sr, inMono)

	// a loop is mastered as a ring: with its own end before its beginning and its beginning after its end, and only the middle kept
	loop := opt.Loop == "on"
	if opt.Loop == "auto" || opt.Loop == "" {
		if s, e, ok := loopSpan(a); ok && e-s+1 >= frames*9/10 {
			loop = true
		}
	}
	rep.Loop = loop
	pad := 0
	if loop {
		pad = min(frames/2, int(4*sr))
	}
	work := func(c []float64) []float64 {
		out := make([]float64, 0, frames+2*pad)
		out = append(out, c[frames-pad:]...)
		out = append(out, c...)
		return append(out, c[:pad]...)
	}
	l := work(a.Ch[0])
	r := l
	if !inMono {
		r = work(a.Ch[1])
	} else {
		r = append([]float64(nil), l...)
	}
	n := len(l)

	// the tone stage
	for _, f := range p.Filters {
		fl, fr := f.design(sr), f.design(sr)
		fl.run(l)
		fr.run(r)
	}

	// the bands: the level of each, the compressor, the saturation, the width, the gain
	freqs := p.Cross
	if len(p.Bands) != len(freqs)+1 {
		return nil, rep, fmt.Errorf("preset %s: %d crossover frequencies and %d bands", p.Name, len(freqs), len(p.Bands))
	}
	// when no band does anything (no compression, saturation, gain or width) the bands are not split: the crossovers shift the phase and the peaks with it, and nothing is gained
	neutral := true
	for _, b := range p.Bands {
		if 1+(b.Ratio-1)*opt.Amount > 1 || b.Sat != 0 || b.Gain != 0 || b.Width != 1 {
			neutral = false
		}
	}
	var bl, br [][]float64
	sumL, sumR := make([]float64, n), make([]float64, n)
	if neutral {
		copy(sumL, l)
		copy(sumR, r)
	} else {
		bl, br = splitBands(l, freqs, sr), splitBands(r, freqs, sr)
	}
	for i, b := range p.Bands {
		if neutral {
			break
		}
		level := bandLevel(bl[i], br[i], sr)
		thr := level + b.Offset
		c := b.Comp
		c.Ratio = 1 + (c.Ratio-1)*opt.Amount
		avg, peak := compress(bl[i], br[i], c, thr, sr)
		ref := math.Pow(10, (level+6)/20)
		softClip(bl[i], b.Sat, ref)
		softClip(br[i], b.Sat, ref)
		gain := math.Pow(10, b.Gain/20)
		for t := range n {
			x, y := bl[i][t], br[i][t]
			if b.Width != 1 {
				m, s := (x+y)/2, (x-y)/2*b.Width
				x, y = m+s, m-s
			}
			sumL[t] += x * gain
			sumR[t] += y * gain
		}
		from, to := 0.0, 0.0
		if i > 0 {
			from = freqs[i-1]
		}
		if i < len(freqs) {
			to = freqs[i]
		}
		rep.Bands = append(rep.Bands, BandReport{From: from, To: to, Level: level, Threshold: thr, AvgGR: avg, MaxGR: peak})
	}
	l, r = sumL, sumR

	// the glue: a compressor over all of it
	if p.Glue.Ratio > 1 {
		level := bandLevel(l, r, sr)
		g := p.Glue
		g.Ratio = 1 + (g.Ratio-1)*opt.Amount
		avg, peak := compress(l, r, g, level+g.Offset, sr)
		rep.Glue = BandReport{Level: level, Threshold: level + g.Offset, AvgGR: avg, MaxGR: peak}
		k := math.Pow(10, p.GlueGain/20)
		for t := range n {
			l[t] *= k
			r[t] *= k
		}
	}
	outMono := inMono || p.Mono
	if p.Mono {
		for t := range n {
			l[t] = (l[t] + r[t]) / 2
			r[t] = l[t]
		}
	}

	// the loudness: the gain is found by trying it, the limiter changes what the gain does
	ceiling := p.Ceiling
	if opt.Ceiling != nil {
		ceiling = *opt.Ceiling
	}
	rep.Target = p.Target
	if opt.Target != nil {
		rep.Target = *opt.Target
	}
	if rep.Target == 0 {
		rep.Target = rep.loud(rep.In)
	}
	middle := func(ch [][]float64) [][]float64 {
		out := make([][]float64, len(ch))
		for i, c := range ch {
			out[i] = c[pad : pad+frames]
		}
		return out
	}
	measure := func(ch [][]float64) float64 {
		m := middle(ch)
		if outMono {
			m = m[:1]
		}
		if rep.Measure == "short" {
			return loudest300(m, sr, outMono)
		}
		return integrated(m, sr, outMono)
	}
	try := func(gainDB float64) ([][]float64, float64, float64) {
		k := math.Pow(10, gainDB/20)
		ch := [][]float64{make([]float64, n), make([]float64, n)}
		for t := range n {
			ch[0][t], ch[1][t] = l[t]*k, r[t]*k
		}
		reduction := limit(ch, ceiling, p.Lookahead, p.LimRelease, sr)
		return ch, measure(ch), reduction
	}
	var out [][]float64
	var g, got, lim float64
	if opt.Peak != nil {
		// a peak normalize: one gain, found by measuring the true peak of the sound (the middle of it, for a loop), and no limiter: nothing is over the peak by construction
		rep.Peaked, rep.Target, rep.Passes = true, *opt.Peak, 1
		if tp := maxOf(truePeaks(middle([][]float64{l, r}))); tp > 0 {
			g = *opt.Peak - db(tp)
		}
		k := math.Pow(10, g/20)
		out = [][]float64{make([]float64, n), make([]float64, n)}
		for t := range n {
			out[0][t], out[1][t] = l[t]*k, r[t]*k
		}
		rep.Gain, rep.Reached = g, true
	} else {
		g = rep.Target - measure([][]float64{l, r})
		prevG, prevGot := math.NaN(), math.NaN()
		for rep.Passes = 1; rep.Passes <= 8; rep.Passes++ {
			out, got, lim = try(g)
			err := rep.Target - got
			if math.Abs(err) < 0.05 {
				break
			}
			// the limiter holds the loudness: when more gain does not make it louder, this is as loud as it goes
			if !math.IsNaN(prevG) && g > prevG && got-prevGot < 0.25*(g-prevG) && err > 0 {
				break
			}
			prevG, prevGot = g, got
			g += err
		}
		rep.Gain, rep.Limiter = g, lim
		rep.Reached = math.Abs(rep.Target-got) < 0.2

	}

	res := &Audio{Rate: a.Rate, Smpl: a.Smpl}
	chs := 2
	if outMono {
		chs = 1
	}
	for c := range chs {
		res.Ch = append(res.Ch, append([]float64(nil), out[c][pad:pad+frames]...))
	}
	rep.Out = stats(res.Ch, sr, outMono)

	// the file written
	bits := opt.Bits
	if bits == 0 {
		bits = p.Bits
	}
	if bits == 0 {
		switch {
		case a.Float:
			bits = 32
		case a.Bits <= 16:
			bits = 16
		default:
			bits = 24
		}
	}
	rep.Bits = bits
	return res, rep, nil
}
