package gen

import (
	"math"

	"github.com/almerlucke/psalm/synths/wavetable"
)

// The tables of this file are the strange ones: the waves of a chaotic map, of the primes, of the golden ratio, of a fractal, of a metal bar, of a
// cellular automaton and of a chirp. The ones made of harmonics are exact (they can't alias); the others are drawn smooth

// Chaos is the orbit of the logistic map x -> r x (1 - x), 24 points of it round a cycle joined by cosines: at the start (r 3.2) the orbit has two
// values, the wave is a rounded square; as the position rises it doubles its period (4, 8, 16 values) and ends, at r 3.99, in chaos: a wave that is
// never the same twice in the table, rough, but with no edges in it
func Chaos(numFrames int) *wavetable.Table {
	const n = 24
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		r := 3.2 + 0.79*position
		x := 0.3
		for range 200 { // the orbit settles
			x = r * x * (1 - x)
		}
		var o [n]float64
		mean := 0.0
		for i := range o {
			x = r * x * (1 - x)
			o[i] = x
			mean += x
		}
		mean /= n
		t := phase * n
		i := int(t) % n
		f := t - math.Floor(t)
		f = 0.5 - 0.5*math.Cos(math.Pi*f)
		return (o[i] + (o[(i+1)%n]-o[i])*f - mean) * 3
	})
}

// Primes has the harmonics at the prime numbers (2, 3, 5, 7, 11, ...) and the fundamental, the first two at the start of the table and the first 30
// at its end: a hollow, odd tone that has no octave in it, and fills with the primes as the position rises
func Primes(numFrames int) *wavetable.Table {
	var primes []int
	for k := 2; len(primes) < 30; k++ {
		ok := true
		for _, p := range primes {
			if k%p == 0 {
				ok = false
				break
			}
		}
		if ok {
			primes = append(primes, k)
		}
	}
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		amps[0] = 1
		n := 2 + int(position*float64(len(primes)-2)+0.5)
		for _, p := range primes[:n] {
			if p <= len(amps) {
				amps[p-1] = 1 / math.Sqrt(float64(p))
			}
		}
	})
}

// Golden has the harmonics at floor(n * phi), phi the golden ratio (1, 3, 4, 6, 8, 9, 11, 12, ...), the Beatty sequence: every harmonic that is not
// one of them is missing, the gaps never fall in a pattern that repeats. It is a tone with an uneven, shimmering spectrum; more of them as the
// position rises (3 to 24)
func Golden(numFrames int) *wavetable.Table {
	phi := (1 + math.Sqrt(5)) / 2
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		n := 3 + int(position*21+0.5)
		for i := 1; i <= n; i++ {
			k := int(math.Floor(float64(i) * phi))
			if k >= 1 && k <= len(amps) {
				amps[k-1] = math.Pow(float64(k), -0.8)
			}
		}
	})
}

// Fractal is the Weierstrass function, a sum of cosines at the harmonics 1, 3, 9, 27, 81 and 243, each a^n as loud as the one before: a wave that has
// the same shape at every scale. The position raises a from 0.2 (a soft sine with a ripple) to 0.9 (all of them nearly equal, rough all the way)
func Fractal(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		a := 0.2 + 0.7*position
		w := 1.0
		for k := 1; k <= len(amps); k *= 3 {
			amps[k-1] = w
			w *= a
		}
	})
}

// MetalBar has its harmonics at the squares (1, 4, 9, 16, 25, ...): the partials of a bar that is struck, which are not whole multiples of the
// fundamental but near enough to be one tone, with a ringing, metallic quality. The position makes them brighter (the amplitudes fall as 1/k to a
// power that falls from 2 to 0.7)
func MetalBar(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		p := 2 - 1.3*position
		for j := 1; j*j <= len(amps); j++ {
			amps[j*j-1] = math.Pow(float64(j), -p)
		}
	})
}

// Automaton is the rule 90 cellular automaton (a cell is the exclusive or of its two neighbours) on a ring of 48 cells, begun from a few cells, and
// the position is how many generations it has run (0 to 30): the wave is the row, smoothed. It starts as a few bumps and grows into the nested
// triangles of a Sierpinski pattern, and then wanders
func Automaton(numFrames int) *wavetable.Table {
	const cells, gens = 48, 31
	var rows [gens][cells]float64
	var cur [cells]bool
	for _, i := range []int{3, 17, 18, 40} {
		cur[i] = true
	}
	for g := range gens {
		for i := range cells {
			if cur[i] {
				rows[g][i] = 1
			} else {
				rows[g][i] = -1
			}
		}
		var next [cells]bool
		for i := range cells {
			next[i] = cur[(i+cells-1)%cells] != cur[(i+1)%cells]
		}
		cur = next
	}
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		g := int(position*float64(gens-1) + 0.5)
		row := rows[g]
		// smoothed: the average of the cells within 1.5 of the place, so the cells are soft steps
		t := phase * cells
		sum, w := 0.0, 0.0
		for d := -2; d <= 2; d++ {
			c := math.Floor(t) + float64(d) + 0.5
			wt := max(0, 1.5-math.Abs(t-c))
			sum += wt * row[((int(math.Floor(c))%cells)+cells)%cells]
			w += wt
		}
		return sum / max(w, 1e-9)
	})
}

// Chirp is a sine whose pitch rises through the cycle (a zap), by a sweep that grows from 0 to 6 extra turns as the position rises, under a window that
// is zero at both ends, so the cycles join: a table of sounds that are a grain of a chirp a cycle
func Chirp(numFrames int) *wavetable.Table {
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		w := math.Sin(math.Pi * phase)
		w *= w
		return w * math.Sin(2*math.Pi*(2*phase+6*position*phase*phase))
	})
}
