package psalm

// Fade is sound that goes on after what made it was cut off (a voice taken, a synth adopted over):
// rendered ramped down for a buffer at least, and heard over the runs after, whatever their
// lengths. Make one with NewFade: the zero Fade is silent, but can't be cut into.
type Fade struct {
	buf Channels
	pos int // the frames of it heard
	len int // the frames in it
}

// NewFade makes a fade for sound of the given channels. It holds two buffers: the fade of a buffer
// of runs, and what is left of an earlier fade, which goes on under it
func NewFade(channels, bufferSize int) Fade {
	return Fade{buf: NewChannels(channels, 2*bufferSize)}
}

// Active says whether there is anything of the fade left to hear
func (f *Fade) Active() bool { return f.len > 0 }

// Len is the number of frames in the fade
func (f *Fade) Len() int { return f.len }

// Like says whether the two fades are of the same shape (channels and length): synths that adopt
// each other have to be
func (f *Fade) Like(o *Fade) bool {
	return len(f.buf) == len(o.buf) && len(f.buf) > 0 && len(f.buf[0]) == len(o.buf[0])
}

// Cut renders the sound into the fade, ramped down: render is called once per run, as many runs as
// it takes to cover a buffer (the whole runs of it), and returns that run's output (the first run
// frames of it are used). What was left of an earlier fade goes on under it. Call it on the audio
// thread, in a run of the length run (above 0)
func (f *Fade) Cut(bufferSize, run int, render func() Channels) {
	rest := 0
	if f.len > 0 {
		rest = f.len - f.pos
		for _, ch := range f.buf {
			copy(ch, ch[f.pos:f.len])
			clear(ch[rest:])
		}
	}
	total := (bufferSize + run - 1) / run * run
	for at := 0; at < total; at += run {
		for c, ch := range render() {
			for i, x := range ch[:run] {
				f.buf[c][at+i] += x * (1 - float32(at+i)/float32(total))
			}
		}
	}
	f.len, f.pos = max(rest, total), 0
}

// AddTo adds this run's part of the fade, the next frames of it, to the output, and moves on
func (f *Fade) AddTo(out Channels, frames int) {
	if f.len == 0 {
		return
	}
	n := min(frames, f.len-f.pos)
	for c, ch := range out {
		for i, x := range f.buf[c][f.pos : f.pos+n] {
			ch[i] += x
		}
	}
	if f.pos += n; f.pos >= f.len {
		f.Reset()
	}
}

// Reset silences the fade
func (f *Fade) Reset() {
	f.buf.Clear()
	f.pos, f.len = 0, 0
}
