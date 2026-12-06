package main

import (
	"math"
)

// Features is what the suggestion looks at: the meters, the balance of the spectrum, the stereo image and the way the level moves
type Features struct {
	Seconds  float64
	Channels int
	Loop     bool
	Stats    Stats
	Crest    float64 // dB, the true peak over the rms

	// the share of the energy in seven bands (dB under the whole): under 40 Hz, to 120, to 900, to 2.5 kHz, to 5 kHz, to 10 kHz, above
	Spectrum [7]float64
	// stereo: the side over the mid (dB, -100 for mono), the correlation of the channels, and the same side over mid under 150 Hz
	Width, Correlation, LowWidth float64
	// the pauses: the share of the 100 ms windows more than 35 dB under the loudest; and the share of the movement of the level (over 0.5 to 20 Hz) that is at 2 to 6 Hz, where speech moves
	Pauses, Syllables float64
	// a single sound that dies away: loudest in the first third and, at the end, more than 30 dB under it
	Decays bool
}

// bandNames of the spectrum
var spectrumEdges = []float64{40, 120, 900, 2500, 5000, 10000}

// Analyze measures a sound
func Analyze(a *Audio) Features {
	sr := float64(a.Rate)
	f := Features{Seconds: float64(a.Frames()) / sr, Channels: len(a.Ch)}
	mono := len(a.Ch) == 1
	f.Stats = stats(a.Ch, sr, mono)
	f.Crest = f.Stats.TruePeak - f.Stats.RMS
	if s, e, ok := loopSpan(a); ok && e-s+1 >= a.Frames()*9/10 {
		f.Loop = true
	}
	n := a.Frames()
	mid, side := make([]float64, n), make([]float64, n)
	for i := range n {
		if mono {
			mid[i] = a.Ch[0][i]
		} else {
			mid[i], side[i] = (a.Ch[0][i]+a.Ch[1][i])/2, (a.Ch[0][i]-a.Ch[1][i])/2
		}
	}
	// the spectrum of the mid, as shares of the sum of the bands (the bands overlap at the crossovers, so they do not add up to the sound itself)
	var power [7]float64
	sum := 0.0
	for i, b := range splitBands(mid, spectrumEdges, sr) {
		for _, v := range b {
			power[i] += v * v
		}
		sum += power[i]
	}
	for i, p := range power {
		f.Spectrum[i] = 10 * math.Log10(p/(sum+1e-20)+1e-12)
	}
	// the stereo image
	f.Width, f.LowWidth = -100, -100
	if !mono {
		var pm, ps, ll, rr, lr float64
		for i := range n {
			pm += mid[i] * mid[i]
			ps += side[i] * side[i]
			l, r := a.Ch[0][i], a.Ch[1][i]
			ll, rr, lr = ll+l*l, rr+r*r, lr+l*r
		}
		f.Width = 10 * math.Log10(ps/(pm+1e-20)+1e-10)
		f.Correlation = lr / (math.Sqrt(ll*rr) + 1e-20)
		lowMid, lowSide := splitBands(mid, []float64{150}, sr)[0], splitBands(side, []float64{150}, sr)[0]
		var qm, qs float64
		for i := range n {
			qm += lowMid[i] * lowMid[i]
			qs += lowSide[i] * lowSide[i]
		}
		f.LowWidth = 10 * math.Log10(qs/(qm+1e-20)+1e-10)
	} else {
		f.Correlation = 1
	}
	// the way the level moves: an envelope of 100 values a second
	hop := max(1, int(sr/100))
	var env []float64
	for s := 0; s+hop <= n; s += hop {
		p := 0.0
		for i := s; i < s+hop; i++ {
			p += mid[i] * mid[i]
		}
		env = append(env, math.Sqrt(p/float64(hop)))
	}
	if len(env) > 20 {
		loudAt, loud := 0, 0.0
		for i, e := range env {
			if e > loud {
				loudAt, loud = i, e
			}
		}
		tail := env[len(env)*4/5:]
		p := 0.0
		for _, e := range tail {
			p += e * e
		}
		f.Decays = loudAt < len(env)/3 && db(math.Sqrt(p/float64(len(tail)))) < db(loud)-30
	}
	if len(env) > 300 {
		loud := 0.0
		for _, e := range env {
			loud = math.Max(loud, e)
		}
		// the pauses, in windows of 100 ms
		quiet, windows := 0, 0
		for s := 0; s+10 <= len(env); s += 10 {
			p := 0.0
			for _, e := range env[s : s+10] {
				p += e * e
			}
			windows++
			if db(math.Sqrt(p/10)) < db(loud)-35 {
				quiet++
			}
		}
		f.Pauses = float64(quiet) / float64(max(1, windows))
		// the movement of the level, as a spectrum of the envelope in dB
		logEnv := make([]float64, len(env))
		mean := 0.0
		for i, e := range env {
			logEnv[i] = db(e)
			mean += logEnv[i]
		}
		mean /= float64(len(env))
		power := func(f0 float64) float64 { // the power of the envelope at a frequency (a direct transform)
			var c, s float64
			for i, v := range logEnv {
				w := 2 * math.Pi * f0 * float64(i) / 100
				c += (v - mean) * math.Cos(w)
				s += (v - mean) * math.Sin(w)
			}
			return c*c + s*s
		}
		inBand, whole := 0.0, 0.0
		for f0 := 0.5; f0 <= 20; f0 += 0.25 {
			p := power(f0)
			whole += p
			if f0 >= 2 && f0 <= 6 {
				inBand += p
			}
		}
		f.Syllables = inBand / (whole + 1e-20)
	}
	return f
}
