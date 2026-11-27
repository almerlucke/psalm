package grains

import (
	"math"
	"math/rand"
	"sync"
	"sync/atomic"

	"github.com/almerlucke/psalm/blocks/fft"
	"github.com/almerlucke/sndfile"
)

// ---- the pitch of a sound
//
// A source that knows its pitch lets the grains be tuned: where a grain starts the pitch of the sound there is looked up, and the grain is
// moved the little that puts it on a note (or a note of the scale). A recording is tracked once, in the background, the first time it is
// asked; a live source is tracked at the place of every grain.

// Pitched is a source that can say what pitch it has at a place (MIDI, fractional); false where it has none (a noise, a rest)
type Pitched interface {
	PitchAt(frame float64) (float64, bool)
}

const (
	pitchRate = 8000 // Hz, about the rate the tracker works at (the sound is averaged down to it)
	pitchWin  = 512  // samples of a window, at that rate: 64 ms
)

// detectPitch finds the pitch of a window of sound (a normalized square difference with the first strong peak taken: a note of 70 Hz to 1 kHz)
func detectPitch(x []float64, rate float64) (float64, bool) {
	n := len(x)
	minLag := max(2, int(rate/1000))
	maxLag := min(int(rate/70), n/2-2)
	var nsdf [200]float64
	if maxLag+2 > len(nsdf) || maxLag <= minLag+2 {
		return 0, false
	}
	energy := 0.0
	for _, v := range x {
		energy += v * v
	}
	if energy/float64(n) < 1e-6 {
		return 0, false
	}
	for tau := 1; tau <= maxLag+1; tau++ {
		r, m := 0.0, 0.0
		for i := 0; i+tau < n; i++ {
			r += x[i] * x[i+tau]
			m += x[i]*x[i] + x[i+tau]*x[i+tau]
		}
		if m > 0 {
			nsdf[tau] = 2 * r / m
		}
	}
	// the first lobe (near lag 0) is not a pitch: go on to where the function has been below zero
	i := 1
	for i <= maxLag && nsdf[i] > 0 {
		i++
	}
	best := 0.0
	var peaks []int
	for t := max(i, minLag); t <= maxLag; t++ {
		if nsdf[t] > nsdf[t-1] && nsdf[t] >= nsdf[t+1] && nsdf[t] > 0 {
			peaks = append(peaks, t)
			best = max(best, nsdf[t])
		}
	}
	if best < 0.8 {
		return 0, false
	}
	for _, t := range peaks {
		if nsdf[t] >= 0.9*best {
			a, b, c := nsdf[t-1], nsdf[t], nsdf[t+1]
			shift := 0.0
			if den := a - 2*b + c; den != 0 {
				shift = max(-0.5, min(0.5*(a-c)/den, 0.5))
			}
			f0 := rate / (float64(t) + shift)
			return 69 + 12*math.Log2(f0/440), true
		}
	}
	return 0, false
}

// pitchMap is the pitch of a recording every 20 ms
type pitchMap struct {
	ready atomic.Bool
	hop   float64 // frames
	vals  []float32
}

var pitchMaps sync.Map // sndfile.SoundFiler[float32] -> *pitchMap

// pitchMapOf is the pitch map of a recording; it is made in the background, so it is not ready (ready is false) the first time it is asked
func pitchMapOf(f sndfile.SoundFiler[float32]) *pitchMap {
	if m, ok := pitchMaps.Load(f); ok {
		return m.(*pitchMap)
	}
	m := &pitchMap{}
	if got, loaded := pitchMaps.LoadOrStore(f, m); loaded {
		return got.(*pitchMap)
	}
	go m.compute(f)
	return m
}

func (m *pitchMap) compute(f sndfile.SoundFiler[float32]) {
	rate := f.SampleRate()
	n := int(f.NumFrames())
	chans := f.NumChannels()
	d := max(1, int(math.Round(rate/pitchRate)))
	m.hop = 0.02 * rate
	read := func(i int) float64 {
		if i < 0 || i >= n {
			return 0
		}
		x := 0.0
		for c := range chans {
			x += float64(f.Buffer(c, 0)[i])
		}
		return x / float64(chans)
	}
	var x [pitchWin]float64
	for c := 0.0; c < float64(n); c += m.hop {
		start := int(c) - pitchWin*d/2
		for j := range x {
			sum := 0.0
			for k := range d {
				sum += read(start + j*d + k)
			}
			x[j] = sum / float64(d)
		}
		if p, ok := detectPitch(x[:], rate/float64(d)); ok {
			m.vals = append(m.vals, float32(p))
		} else {
			m.vals = append(m.vals, float32(math.NaN()))
		}
	}
	m.ready.Store(true)
}

func (m *pitchMap) at(frame float64) (float64, bool) {
	if !m.ready.Load() || len(m.vals) == 0 {
		return 0, false
	}
	i := max(0, min(int(frame/m.hop+0.5), len(m.vals)-1))
	v := float64(m.vals[i])
	return v, !math.IsNaN(v)
}

// PitchAt is the pitch of the recording where a grain starts (frames), false where it has none or the tracking is not done yet
func (s *sampleSource) PitchAt(frame float64) (float64, bool) {
	return pitchMapOf(s.f).at(frame)
}

// tuneTarget is the pitch a grain is pulled to: the nearest tone of the scale, or the nearest semitone
func tuneTarget(out float64, scale []float64, root float64) float64 {
	if len(scale) > 0 {
		return quantize(out, scale, root)
	}
	return math.Round(out)
}

// ---- sources made of a buffer

// bufSource is a mono buffer in memory read like a recording (with mipmaps, so it can be played high)
type bufSource struct {
	levels [][]float32
	rate   float64
	rms    float64
}

func newBufSource(x []float32, rate float64, depth int) (Source, error) {
	mm, err := sndfile.NewMipMap(x, rate, depth)
	if err != nil {
		return nil, err
	}
	b := &bufSource{rate: rate}
	for d := range depth {
		b.levels = append(b.levels, mm.Buffer(d))
	}
	sum := 0.0
	for _, v := range x {
		sum += float64(v) * float64(v)
	}
	b.rms = math.Sqrt(sum / float64(max(1, len(x))))
	return b, nil
}

func (b *bufSource) Rate() float64     { return b.rate }
func (b *bufSource) Span() float64     { return float64(len(b.levels[0])) }
func (b *bufSource) Depth() int        { return len(b.levels) }
func (b *bufSource) Loudness() float64 { return b.rms }
func (b *bufSource) Ready() bool       { return len(b.levels[0]) >= 2 }

func (b *bufSource) Locate(position, scanned, spray, _ float64) (float64, float64, float64) {
	n := b.Span()
	return wrap(max(0.0, min(position, 1.0))*(n-1)+scanned+spray, n), 0, n
}

func (b *bufSource) Read(dst []float64, pos, inc float64, depth int, lo, hi float64) float64 {
	buf := b.levels[min(max(depth, 0), len(b.levels)-1)]
	n := hi - lo
	for i := range dst {
		k := int(pos)
		f := pos - float64(k)
		a := float64(buf[k])
		c := float64(buf[(k+1)%len(buf)])
		dst[i] = a + (c-a)*f
		pos += inc
		pos -= math.Floor(pos/n) * n
	}
	return pos
}

// mono mixes the channels of a recording, at most seconds of it from the start (0: all)
func mono(f sndfile.SoundFiler[float32], seconds float64) []float64 {
	n := int(f.NumFrames())
	if seconds > 0 {
		n = min(n, int(seconds*f.SampleRate()))
	}
	x := make([]float64, n)
	for c := range f.NumChannels() {
		for i, v := range f.Buffer(c, 0)[:n] {
			x[i] += float64(v) / float64(f.NumChannels())
		}
	}
	return x
}

// ---- a spectrum held still

// spectralSource is a recording turned into frames that never change: the spectrum of a place of the recording, with the phases made up,
// is a loop of that sound that has no beginning and no attack (a frozen sound, a drone made of a voice). The position picks the frame, so
// moving it moves through the recording, one held moment into the next. The frames are loops of Size samples
type spectralSource struct {
	levels [][]float32 // [depth][frames*size]
	size   int
	frames int
	rate   float64
	rms    float64
}

// spectralMax is the number of seconds of a recording that is used
const spectralMax = 600

// NewSpectral makes a source of frames of a recording whose spectrum is held and whose phase is made up: frames loops of size samples (a power of
// 2, 16384 is about a third of a second), spread over the recording. Silent places make silent frames
func NewSpectral(f sndfile.SoundFiler[float32], frames, size int) (Source, error) {
	frames = max(1, min(frames, 128))
	if size < 1024 || size&(size-1) != 0 {
		size = 16384
	}
	x := mono(f, spectralMax)
	n := len(x)
	tr := fft.New(size)
	win := fft.HannWindow(size)
	rng := rand.New(rand.NewSource(7))
	s := &spectralSource{size: size, frames: frames, rate: f.SampleRate()}
	depth := 4
	s.levels = make([][]float32, depth)
	for d := range s.levels {
		s.levels[d] = make([]float32, 0, frames*size)
	}
	re, im := make([]float64, size), make([]float64, size)
	sum, count := 0.0, 0
	for k := range frames {
		centre := int((float64(k) + 0.5) / float64(frames) * float64(n))
		energy := 0.0
		for i := range size {
			j := centre - size/2 + i
			v := 0.0
			if j >= 0 && j < n {
				v = x[j]
			}
			re[i], im[i] = v*win[i], 0
			energy += re[i] * re[i]
		}
		tr.Forward(re, im)
		// the magnitudes stay, the phases are new (and the second half the mirror of the first, so the result is real)
		for b := 1; b < size/2; b++ {
			mag := math.Hypot(re[b], im[b])
			ph := rng.Float64() * 2 * math.Pi
			re[b], im[b] = mag*math.Cos(ph), mag*math.Sin(ph)
			re[size-b], im[size-b] = re[b], -im[b]
		}
		im[0], im[size/2] = 0, 0
		re[0] = 0 // no direct current
		tr.Inverse(re, im)
		// the same loudness as the place it was taken from (the window took some)
		out := 0.0
		for i := range size {
			out += re[i] * re[i]
		}
		gain := 1.0
		if out > 0 {
			gain = math.Sqrt(energy / out)
		}
		frame := make([]float32, size)
		for i := range frame {
			frame[i] = float32(re[i] * gain)
		}
		mm, err := sndfile.NewMipMap(frame, f.SampleRate(), depth)
		if err != nil {
			return nil, err
		}
		for d := range depth {
			s.levels[d] = append(s.levels[d], mm.Buffer(d)...)
		}
		for _, v := range frame {
			sum += float64(v) * float64(v)
		}
		count += size
	}
	s.rms = math.Sqrt(sum / float64(max(1, count)))
	return s, nil
}

func (s *spectralSource) Rate() float64     { return s.rate }
func (s *spectralSource) Span() float64     { return float64(s.size) }
func (s *spectralSource) Depth() int        { return len(s.levels) }
func (s *spectralSource) Loudness() float64 { return s.rms }
func (s *spectralSource) Ready() bool       { return true }

func (s *spectralSource) Locate(position, scanned, spray, _ float64) (float64, float64, float64) {
	k := int(math.Round(max(0.0, min(position, 1.0)) * float64(s.frames-1)))
	lo := float64(k * s.size)
	return lo + wrap(scanned+spray, float64(s.size)), lo, lo + float64(s.size)
}

func (s *spectralSource) Read(dst []float64, pos, inc float64, depth int, lo, hi float64) float64 {
	buf := s.levels[min(max(depth, 0), len(s.levels)-1)]
	size := hi - lo
	local := pos - lo
	base := int(lo)
	for i := range dst {
		k := int(local)
		f := local - float64(k)
		a := float64(buf[base+k])
		c := float64(buf[base+(k+1)%s.size])
		dst[i] = a + (c-a)*f
		local += inc
		local -= math.Floor(local/size) * size
	}
	return lo + local
}

// ---- a recording in a room

// bloomMax and bloomIRMax are the most seconds of a recording and of an impulse response that are convolved
const (
	bloomMax   = 30
	bloomIRMax = 6
)

// convolve is the convolution of two signals, by the FFT
func convolve(x, h []float64) []float64 {
	n := len(x) + len(h) - 1
	size := 2
	for size < n {
		size *= 2
	}
	tr := fft.New(size)
	xr, xi := make([]float64, size), make([]float64, size)
	hr, hi := make([]float64, size), make([]float64, size)
	copy(xr, x)
	copy(hr, h)
	tr.Forward(xr, xi)
	tr.Forward(hr, hi)
	for i := range xr {
		xr[i], xi[i] = xr[i]*hr[i]-xi[i]*hi[i], xr[i]*hi[i]+xi[i]*hr[i]
	}
	tr.Inverse(xr, xi)
	return xr[:n]
}

// NewBloom makes a source of a recording played through an impulse response (the sound of a room, a plate, a bell: the response of anything):
// every grain of it is the sound together with its tail, a bloom instead of a click. At most 30 seconds of the recording and 6 of the response
// are used; the result is as loud as the recording was and a little longer than it (the tail)
func NewBloom(f, response sndfile.SoundFiler[float32]) (Source, error) {
	x := mono(f, bloomMax)
	h := mono(response, bloomIRMax)
	if response.SampleRate() != f.SampleRate() {
		// the response at the rate of the recording (a straight line between the samples)
		ratio := response.SampleRate() / f.SampleRate()
		r := make([]float64, int(float64(len(h))/ratio))
		for i := range r {
			p := float64(i) * ratio
			k := int(p)
			frac := p - float64(k)
			a := h[min(k, len(h)-1)]
			b := h[min(k+1, len(h)-1)]
			r[i] = a + (b-a)*frac
		}
		h = r
	}
	if len(x) == 0 || len(h) == 0 {
		return nil, errEmptySound
	}
	y := convolve(x, h)
	// as loud as the dry sound
	dry, wet := 0.0, 0.0
	for _, v := range x {
		dry += v * v
	}
	for _, v := range y {
		wet += v * v
	}
	gain := 1.0
	if wet > 0 {
		gain = math.Sqrt(dry * float64(len(y)) / (wet * float64(len(x))))
	}
	out := make([]float32, len(y))
	for i, v := range y {
		out[i] = float32(v * gain)
	}
	return newBufSource(out, f.SampleRate(), 4)
}

var errEmptySound = errorString("a sound with nothing in it")

type errorString string

func (e errorString) Error() string { return string(e) }
