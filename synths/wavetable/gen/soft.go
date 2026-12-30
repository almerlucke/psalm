package gen

import (
	"math"

	"github.com/almerlucke/psalm/synths/wavetable"
)

// The tables of this file are soft ones, built from the harmonics of the sounds they are named for (they have no edge to speak of: every harmonic is
// a sine, the amplitudes fall away as they do on a string, a bar or a pipe)

// BowPoint is a string that is plucked or bowed at a point along its length: harmonic k has the amplitude |sin(pi k w)| / k, w the place as a
// fraction of the string. The position moves it from the middle (w 0.5: only the odd harmonics, hollow) to near the end (w minWidth: all of them,
// the bright sound of a string bowed close to the bridge). A narrow w is a thin, nasal tone, a wide one a round one
func BowPoint(numFrames int, minWidth float64) *wavetable.Table {
	minWidth = max(0.02, min(minWidth, 0.5))
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		w := 0.5 + (minWidth-0.5)*position
		for k := 1; k <= len(amps); k++ {
			amps[k-1] = math.Abs(math.Sin(math.Pi*float64(k)*w)) / float64(k)
		}
	})
}

// Mallet is a struck bar: the fundamental with the partials that a marimba bar has, at 4 and 10 times (the bar is cut to have them), and, as the
// position rises, those of a vibraphone bar, with 6 and 8 in them too and more of the high one. It is a soft sound that rings
func Mallet(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		set := func(k int, a float64) {
			if k <= len(amps) {
				amps[k-1] = a
			}
		}
		set(1, 1)
		set(4, 0.25+0.35*position)
		set(10, 0.05+0.25*position)
		set(6, 0.3*position)
		set(8, 0.15*position)
	})
}

// Tine is an electric piano tine: the fundamental, a strong second harmonic that falls away and the bark of the bar, a high partial (the seventh and
// ninth) that rises with the position
func Tine(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		set := func(k int, a float64) {
			if k <= len(amps) {
				amps[k-1] = a
			}
		}
		set(1, 1)
		set(2, 0.6-0.35*position)
		set(3, 0.12)
		set(7, 0.08+0.4*position)
		set(9, 0.03+0.2*position)
	})
}

// Reed is a clarinet: the odd harmonics only, falling away as 1/k to a power that falls from 2.2 (nearly a sine with a third) to 0.9 (a hollow, open
// tone) as the position rises, with a trace of the even ones
func Reed(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		p := 2.2 - 1.3*position
		for k := 1; k <= len(amps); k++ {
			a := math.Pow(float64(k), -p)
			if k%2 == 0 {
				a *= 0.06
			}
			amps[k-1] = a
		}
	})
}

// Octaves is a stack of octaves (the harmonics 1, 2, 4, 8 and 16 of one tone, an organ's octave couplers): the position moves a bell shaped weight
// from the fundamental up through them, so the sound goes from a sine to one that sings an octave or two above it
func Octaves(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		c := position * 4
		for j := 0; j <= 4; j++ {
			k := 1 << j
			if k > len(amps) {
				break
			}
			amps[k-1] = 0.15 + math.Exp(-(float64(j)-c)*(float64(j)-c)/1.2)
		}
	})
}

// Pipe is a flue pipe: the harmonics fall as 1/k to a power that falls from 2.4 (a flute, nearly pure) to 1 (a principal, full) as the position rises, the
// second harmonic a little strong, as it is in a pipe that overblows
func Pipe(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		p := 2.4 - 1.4*position
		for k := 1; k <= len(amps); k++ {
			a := math.Pow(float64(k), -p)
			if k == 2 {
				a *= 1.5
			}
			amps[k-1] = a
		}
	})
}

// Wah is one soft peak of harmonics that moves up the spectrum as the position rises, from the first harmonic to the fourteenth, over a quiet floor
// of the first ones: the sweep of a wah pedal or a band pass filter, nasal at the top
func Wah(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		c := 1 + 13*position*position
		width := 0.8 + 0.3*c
		for k := 1; k <= len(amps); k++ {
			d := (float64(k) - c) / width
			amps[k-1] = math.Exp(-d*d)/math.Sqrt(float64(k)) + 0.08/float64(k*k)
		}
	})
}

// TriFold folds a triangle wave through a sine, the gain rising from 0.5 to maxGain: a soft fold, from a sine through a rounded, hollow tone to one
// with a few folds in it (a smoother fold than Fold's, which clips the corners)
func TriFold(numFrames int, maxGain float64) *wavetable.Table {
	maxGain = max(1, maxGain)
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		g := 0.5 + (maxGain-0.5)*position
		tri := 4*math.Abs(phase-math.Floor(phase+0.5)) - 1
		return math.Sin(g * math.Pi / 2 * tri)
	})
}
