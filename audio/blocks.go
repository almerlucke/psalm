package audio

// Blocks calls a callback with blocks of one size, whatever number of frames a device delivers.
// Two channels in and out. Only for the audio thread
type Blocks struct {
	size   int
	render func(in, out [][]float32)
	// gather, when set, tells which frames of the device's buffer (from, n of them) go into the
	// block to be rendered, and where (at): for what comes with the audio, like MIDI events
	gather          func(from, at, n int)
	in, out         [2][]float32
	inView, outView [2][]float32
	fill            int  // frames of the block taken in and given out
	delayed         bool // a block was held back: from then on every one is
}

// NewBlocks re-blocks to size frames for render. gather may be nil
func NewBlocks(size int, render func(in, out [][]float32), gather func(from, at, n int)) *Blocks {
	b := &Blocks{size: size, render: render, gather: gather}
	for c := range 2 {
		b.in[c], b.out[c] = make([]float32, size), make([]float32, size)
	}
	return b
}

// Reset forgets the block being collected and the one rendered ahead, for a device that starts
// again. Not while Process runs
func (b *Blocks) Reset() {
	for c := range 2 {
		clear(b.in[c])
		clear(b.out[c])
	}
	b.fill, b.delayed = 0, false
}

// Process takes a buffer of the device, of any length
func (b *Blocks) Process(in, out [][]float32) {
	frames := len(out[0])
	// whole blocks: render straight from and into the device's buffer, no delay
	if !b.delayed && frames%b.size == 0 {
		for from := 0; from < frames; from += b.size {
			if b.gather != nil {
				b.gather(from, 0, b.size)
			}
			for c := range 2 {
				b.inView[c], b.outView[c] = in[c][from:from+b.size], out[c][from:from+b.size]
			}
			b.render(b.inView[:], b.outView[:])
		}
		return
	}
	// another length: hand out the block rendered before while taking in the next, a block late. It
	// stays so when the length fits again: the block rendered ahead has yet to be heard
	b.delayed = true
	for done := 0; done < frames; {
		n := min(frames-done, b.size-b.fill)
		if b.gather != nil {
			b.gather(done, b.fill, n)
		}
		for c := range 2 {
			copy(b.in[c][b.fill:b.fill+n], in[c][done:done+n])
			copy(out[c][done:done+n], b.out[c][b.fill:b.fill+n])
		}
		b.fill, done = b.fill+n, done+n
		if b.fill == b.size {
			b.inView, b.outView = b.in, b.out
			b.render(b.inView[:], b.outView[:])
			b.fill = 0
		}
	}
}
