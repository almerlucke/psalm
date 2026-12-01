package grains

import (
	"math"
	"slices"
	"sort"
	"sync"

	"github.com/almerlucke/sndfile"
)

// ---- the filter of a grain

// the filters a grain can have (Config.Filter)
const (
	FilterOff = iota
	FilterLowpass
	FilterHighpass
	FilterBandpass
	numFilters
)

// FilterNames are the names of the filters, in the order of Config.Filter
var FilterNames = []string{"off", "lowpass", "highpass", "bandpass"}

// svf is a state variable filter (the trapezoidal one: stable when its cutoff changes), each grain has one
type svf struct {
	a1, a2, a3, k, ic1, ic2 float64
	mode                    int
}

func newSVF(mode int, fc, res, sr float64) svf {
	fc = max(20, min(fc, 0.45*sr))
	g := math.Tan(math.Pi * fc / sr)
	k := 2 - 1.95*max(0, min(res, 1))
	a1 := 1 / (1 + g*(g+k))
	return svf{a1: a1, a2: g * a1, a3: g * g * a1, k: k, mode: mode}
}

// run filters the samples in place
func (f *svf) run(buf []float64) {
	for i, x := range buf {
		v3 := x - f.ic2
		v1 := f.a1*f.ic1 + f.a2*v3
		v2 := f.ic2 + f.a2*f.ic1 + f.a3*v3
		f.ic1 = 2*v1 - f.ic1
		f.ic2 = 2*v2 - f.ic2
		switch f.mode {
		case FilterLowpass:
			buf[i] = v2
		case FilterHighpass:
			buf[i] = x - f.k*v1 - v2
		default:
			buf[i] = v1 * f.k * 0.5 // the band of a narrow filter is as loud as the sound there is
		}
	}
}

// ---- the modulation matrix: four slots, each a source that moves a destination

// the sources of a modulation slot
const (
	ModOff          = iota
	ModLFO          // a sine, Rate Hz
	ModRandom       // a new random value for every grain
	ModRise         // from 0 to 1 over the first 1/Rate seconds of the note, and then 1
	ModVelocity     // the velocity of the note
	ModEnvelope     // the note volume envelope
	ModGauss        // a random value for every grain that is mostly near 0 and seldom far from it (a bell of chance)
	ModWalk         // a random walk: every grain moves a little from the one before, between -1 and 1
	ModCount        // how many grains sound now (0 for none, 1 for 32 or more): a cloud that thins itself or thickens itself
	ModAlt          // -1, 1, -1, 1: every grain the other way
	ModModelX       // the first output of the model (bounce: where the ball is between the walls, -1 to 1)
	ModModelY       // the second (bounce: how hard it hits, 1 to 0)
	ModModelZ       // the third (bounce: how far the throw has got, 0 to 1)
	ModGolden       // -1 to 1, a new number for every grain that never comes twice and is as even as it can be (a better scatter than chance: the golden ratio)
	ModNoise        // -1 to 1, smooth noise that moves Rate times a second to a new value, with a finer motion on it: a drift that is not a walk
	ModFollowLevel  // 0 to 1, how loud the grain buffer that is followed (Follow) is: a drum that comes in makes the grains denser
	ModFollowBright // 0 to 1, how bright that sound is
	numModSources
)

// the destinations of a modulation slot
const (
	ModPosition = iota // +-Amount of the source
	ModPitch           // +-12 semitones
	ModSize            // +-2 octaves of length
	ModPan             // +-half of the stereo field
	ModAmp             // the level of the grain, 1+Amount*value
	ModCutoff          // +-4 octaves
	ModDensity         // faster by 2 octaves
	ModSpray           // the spray, +-half a second more
	numModDests
)

// ModSourceNames and ModDestNames name the choices of a slot
var (
	ModSourceNames = []string{"off", "lfo", "random", "rise", "velocity", "envelope", "gauss", "walk", "count", "alternate", "model x", "model y", "model z", "golden", "noise", "follow level", "follow bright"}
	ModDestNames   = []string{"position", "pitch", "size", "pan", "level", "cutoff", "density", "spray"}
)

const numMods = 4

// Mod is one slot of the modulation matrix: Source, times Amount (-1 to 1), goes to Dest. Rate is for the lfo (Hz) and the rise
type Mod struct {
	Source, Dest int
	Amount, Rate float64
}

// stepMods moves the sources that move from grain to grain (the walk, the alternation), once for every grain that starts
func (v *Voice) stepMods() {
	v.gold++
	if v.nseed == 0 {
		v.nseed = v.Rand().Uint32() | 1
	}
	measured := false
	for i, m := range v.cfg.Mods {
		switch m.Source {
		case ModFollowLevel, ModFollowBright:
			if !measured && m.Amount != 0 {
				measured = true
				v.folLevel, v.folBright = 0, 0
				if r := RecorderNamed(v.cfg.Follow); r != nil {
					v.folLevel, v.folBright = r.Follow(2048)
				}
			}
		case ModWalk:
			w := v.walk[i] + (v.Rand().Float64()-0.5)*0.4
			if w > 1 {
				w = 2 - w
			}
			if w < -1 {
				w = -2 - w
			}
			v.walk[i] = max(-1, min(w, 1))
		case ModAlt:
			if v.alt[i] == 0 {
				v.alt[i] = 1
			} else {
				v.alt[i] = -v.alt[i]
			}
		}
	}
}

// modValue is what the sources of a destination say now (the sum of the slots that go there), 0 when none does
func (v *Voice) modValue(dest int) float64 {
	sum := 0.0
	for i, m := range v.cfg.Mods {
		if m.Source == ModOff || m.Dest != dest || m.Amount == 0 {
			continue
		}
		var u float64
		switch m.Source {
		case ModLFO:
			u = math.Sin(2 * math.Pi * m.Rate * v.age)
		case ModRandom:
			u = v.Rand().Float64()*2 - 1
		case ModRise:
			u = min(1, v.age*m.Rate)
		case ModVelocity:
			u = v.velocity
		case ModEnvelope:
			u = v.curEnv
		case ModGauss:
			u = max(-1, min(v.Rand().NormFloat64()*0.4, 1))
		case ModWalk:
			u = v.walk[i]
		case ModCount:
			u = min(1, float64(len(v.grains))/32)
		case ModAlt:
			u = v.alt[i]
		case ModModelX:
			u, _, _ = v.modelOut()
		case ModModelY:
			_, u, _ = v.modelOut()
		case ModModelZ:
			_, _, u = v.modelOut()
		case ModGolden:
			_, f := math.Modf(0.5 + v.gold*0.6180339887498949 + 0.37*float64(i))
			u = 2*f - 1
		case ModNoise:
			x := v.age*m.Rate + 13.7*float64(i)
			u = 0.75*valueNoise(x, v.nseed+uint32(i)) + 0.25*valueNoise(2.13*x+17, v.nseed+uint32(i)*3+1)
		case ModFollowLevel:
			u = v.folLevel
		case ModFollowBright:
			u = v.folBright
		}
		sum += m.Amount * u
	}
	return sum
}

// ---- feedback: grains of what the voice itself played a moment ago

const feedbackSeconds = 4

// fbGain is the level of a grain of the feedback: less than one so it dies away
const fbGain = 0.75

// write puts a sample in the ring (the ring of a voice's own output)
func (r *Recorder) write(x float64) {
	r.ring[r.head] = x
	r.head++
	if r.head == len(r.ring) {
		r.head = 0
	}
	if r.count < len(r.ring) {
		r.count++
	}
}

// ---- slices: markers in a recording

// the choices of Config.Slices: off, the onsets of the recording, or equal parts
var SliceChoices = []string{"off", "onsets", "4", "8", "16", "32"}

var sliceParts = []int{0, 0, 4, 8, 16, 32}

// sliceable is a source that has markers: the slices (the starts of them and the end, 0 to 1) for a choice of SliceChoices
type sliceable interface {
	sliceBounds(mode int) []float64
	// framed is whether the slices are places in the frames of the source (a recording); a live source has only positions (how far back)
	framed() bool
	// changes is whether the markers move on while the sound does (a live source), so they must be asked for again
	changes() bool
}

func (s *sampleSource) framed() bool  { return true }
func (s *sampleSource) changes() bool { return false }

func (s *sampleSource) sliceBounds(mode int) []float64 {
	if mode <= 0 || mode >= len(sliceParts) {
		return nil
	}
	if mode == 1 {
		return append(onsetsOf(s.f), 1)
	}
	n := sliceParts[mode]
	b := make([]float64, n+1)
	for i := range b {
		b[i] = float64(i) / float64(n)
	}
	return b
}

var onsets sync.Map // sndfile.SoundFiler[float32] -> []float64

// findOnsets finds the hops of a list of levels (in dB) where the level rises fast (6 dB over the last 60 ms), at least 80 ms apart, the
// 64 strongest, in order
func findOnsets(level []float64) []int {
	type onset struct {
		at   int
		rise float64
	}
	var found []onset
	for i := 6; i < len(level)-1; i++ {
		mean := 0.0
		for _, l := range level[i-6 : i] {
			mean += l / 6
		}
		rise := level[i] - mean
		if rise < 6 || level[i] < level[i-1] || level[i] < level[i+1] {
			continue
		}
		if len(found) > 0 && i-found[len(found)-1].at < 8 {
			if rise > found[len(found)-1].rise {
				found[len(found)-1] = onset{i, rise}
			}
			continue
		}
		found = append(found, onset{i, rise})
	}
	if len(found) > 63 {
		sort.Slice(found, func(a, b int) bool { return found[a].rise > found[b].rise })
		found = found[:63]
		sort.Slice(found, func(a, b int) bool { return found[a].at < found[b].at })
	}
	at := make([]int, len(found))
	for i, o := range found {
		at[i] = o.at
	}
	return at
}

// onsetsOf finds where the sound of a recording starts anew: the places where the level rises fast (6 dB over the last 60 ms), at least
// 80 ms apart, the 64 strongest. The first slice starts at 0 whatever the recording does there
func onsetsOf(f sndfile.SoundFiler[float32]) []float64 {
	if x, ok := onsets.Load(f); ok {
		return slices.Clone(x.([]float64))
	}
	n := int(f.NumFrames())
	hop := max(1, int(0.01*f.SampleRate()))
	var level []float64
	for start := 0; start < n; start += hop {
		end := min(n, start+hop)
		sum := 0.0
		for ch := range f.NumChannels() {
			for _, x := range f.Buffer(ch, 0)[start:end] {
				sum += float64(x) * float64(x)
			}
		}
		level = append(level, 20*math.Log10(math.Sqrt(sum/float64((end-start)*f.NumChannels()))+1e-5))
	}
	found := findOnsets(level)
	starts := []float64{0}
	for _, at := range found {
		// the level rose within the block before: start there
		if t := float64(max(0, at-1)*hop) / float64(n); t > starts[len(starts)-1] {
			starts = append(starts, t)
		}
	}
	onsets.Store(f, starts)
	return slices.Clone(starts)
}

// liveRefresh is how many seconds go by before the markers of a live source are made again
const liveRefresh = 0.25

// sliceBounds are the markers of the source of the voice for its setting Slices (nil: the whole source)
func (v *Voice) sliceBounds() ([]float64, bool) {
	if v.cfg.Slices <= 0 {
		return nil, true
	}
	sl, _ := v.src.(sliceable)
	stale := sl != nil && sl.changes() && v.clock-v.boundsAt > liveRefresh
	if v.boundsFor != v.src || v.boundsMode != v.cfg.Slices || stale {
		v.bounds = nil
		if sl != nil {
			v.bounds = sl.sliceBounds(v.cfg.Slices)
		}
		v.boundsFor, v.boundsMode, v.boundsAt = v.src, v.cfg.Slices, v.clock
	}
	return v.bounds, sl == nil || sl.framed()
}

// valueNoise is smooth noise: a random value from -1 to 1 at every whole number of x (from a hash of it and the seed), joined by a smooth curve
func valueNoise(x float64, seed uint32) float64 {
	i := math.Floor(x)
	t := x - i
	t = t * t * (3 - 2*t)
	at := func(n float64) float64 {
		h := uint32(int64(n)) ^ seed
		h ^= h >> 16
		h *= 0x7feb352d
		h ^= h >> 15
		h *= 0x846ca68b
		h ^= h >> 16
		return float64(h)/float64(1<<32)*2 - 1
	}
	return at(i) + (at(i+1)-at(i))*t
}
