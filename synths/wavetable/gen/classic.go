package gen

import (
	"math"

	"github.com/almerlucke/psalm/synths/wavetable"
)

// The tables of this file are the kinds that wavetable hardware has (the Waldorf Microwave's ROM list names them: sweeps from a sine to a square, high pass
// sweeps, waves with echoes in them, fuzz, sync of a sine and of a pulse, an electric piano, phasing saws, and a harmonium) that the other families here
// did not have

// HPSweep is a sawtooth with a high pass filter that sweeps down: at the start only the harmonics above the eighth sound (a thin, clicking tone
// with no fundamental), and as the position rises the lower ones come in until it is a full sawtooth
func HPSweep(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		kc := 1 + 8*(1-position)
		for k := 1; k <= len(amps); k++ {
			w := max(0, min(1, (float64(k)-kc+1)/2))
			amps[k-1] = w / float64(k)
		}
	})
}

// SquareSweep goes from a sine to a square wave: the odd harmonics (1/k) come in one after the other, the lowest first, as the position rises, the
// sweep of a low pass filter on a square, the sound of a clarinet or a flute at the start
func SquareSweep(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		for k := 1; k <= len(amps); k += 2 {
			amps[k-1] = max(0, min(1, position*14-float64(k-1)*0.5)) / float64(k)
		}
	})
}

// Echoes is a short grain of a decaying sine with two echoes of it in the cycle, each softer: the position moves them away from the grain, so the
// wave goes from one grain to a grain with a delay, to a grain and two colored delays (as the Microwave's 'PercOrgan' and '2 Echoes'). Good for
// effects of repeats
func Echoes(numFrames int) *wavetable.Table {
	grain := func(x float64) float64 {
		x -= math.Floor(x)
		return math.Exp(-6*x) * math.Sin(2*math.Pi*3*x)
	}
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		d1, d2 := 0.5*position, 0.25+0.45*position
		return grain(phase) + 0.6*grain(phase-d1) + 0.35*grain(phase-d2)
	})
}

// Fuzz drives a sawtooth into a hard, uneven clipper (tanh, with a bias that makes the two halves unequal): the gain rises from 1 to 26 as the
// position rises, from a saw to a thick, buzzing, fuzzy wave
func Fuzz(numFrames int) *wavetable.Table {
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		g := 1 + 25*position*position
		x := 2 * (phase - math.Floor(phase+0.5)) // -1 to 1
		return math.Tanh(g*x+0.5*position) - math.Tanh(0.5*position)
	})
}

// SineSync is a sine that is hard synced: it restarts at the start of the cycle and runs at a ratio that rises from 1 to 7 times the pitch, so the
// cycle ends mid sine, the cut of a synced oscillator, with the sweep of a sine instead of a sawtooth (Sync has the sawtooth)
func SineSync(numFrames int) *wavetable.Table {
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		return math.Sin(2 * math.Pi * (1 + 6*position) * phase)
	})
}

// PulseSync is the same with a pulse (a width of 0.35) that is synced: the ratio rises from 1 to 7
func PulseSync(numFrames int) *wavetable.Table {
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		x := (1 + 6*position) * phase
		x -= math.Floor(x)
		if x < 0.35 {
			return 1
		}
		return -1
	})
}

// FMPiano is the electric piano of a six operator FM synth, in two: a carrier modulated by a sine at the same pitch (the index rises from 0.2 to 2.6)
// with a thin, high modulator at 14 times the pitch that gives the tine its bark
func FMPiano(numFrames int) *wavetable.Table {
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		p := 2 * math.Pi * phase
		i := 0.2 + 2.4*position
		return math.Sin(p + i*math.Sin(p) + 0.18*i*math.Sin(14*p))
	})
}

// ChorusSaw is a sawtooth with a copy of itself that is bent by a slow sine through the cycle: the two waves phase against each other, the sound of
// a chorus or an ensemble of strings in one wave. The position raises the depth of the bend from 0 to 0.15 of the cycle
func ChorusSaw(numFrames int) *wavetable.Table {
	return wavetable.FromFunc(numFrames, FrameSize, func(position float64, phase float64) float64 {
		a := 2 * (phase - math.Floor(phase+0.5))
		q := phase + 0.15*position*math.Sin(2*math.Pi*phase)
		b := 2 * (q - math.Floor(q+0.5))
		return 0.5 * (a + b)
	})
}

// Harmonium goes from the harmonics 1, 2 and 3 (a reedy, nasal tone, as a harmonium or an accordion has) to a full sawtooth as the position rises
func Harmonium(numFrames int) *wavetable.Table {
	return wavetable.FromHarmonics(numFrames, FrameSize, func(position float64, amps []float64) {
		amps[0] = 0.3 + 0.7*position
		amps[1] = 0.8*(1-position) + position/2
		amps[2] = 0.7*(1-position) + position/3
		for k := 4; k <= len(amps); k++ {
			amps[k-1] = position * position / float64(k)
		}
	})
}
