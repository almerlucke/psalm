package jackengine

import (
	"slices"
	"testing"

	"github.com/almerlucke/go-jack"
	"github.com/almerlucke/psalm/audio"
)

// the events of a buffer JACK delivers reach the block their frame goes into, at its place there.
// No server is needed: the events are put there, not read from a port
func TestGatherMIDI(t *testing.T) {
	type event struct{ block, offset int }
	for name, c := range map[string]struct {
		lengths []int // of the buffers delivered
		at      []int // frames of events, counted from the start of the stream
		want    []event
	}{
		"two blocks in a buffer": {[]int{16}, []int{0, 7, 8, 15}, []event{{0, 0}, {0, 7}, {1, 0}, {1, 7}}},
		"smaller buffers":        {[]int{3, 3, 3, 3, 3, 3}, []int{2, 4, 9, 13}, []event{{0, 2}, {0, 4}, {1, 1}, {1, 5}}},
		"larger buffers":         {[]int{12, 12}, []int{5, 11, 13}, []event{{0, 5}, {1, 3}, {1, 5}}},
	} {
		in := &MidiInput{}
		e := &Engine{midiIns: []*MidiInput{in}}
		var got []event
		block := 0
		b := audio.NewBlocks(8, func(_, _ [][]float32) {
			for _, ev := range in.Read(nil, 8, 48000) {
				got = append(got, event{block, ev.Offset})
			}
			block++
		}, e.gatherMIDI)
		start := 0
		for _, frames := range c.lengths {
			in.events = nil
			for _, at := range c.at {
				if at >= start && at < start+frames {
					in.events = append(in.events, &jack.MidiData{Time: uint32(at - start), Buffer: []byte{0x90, 60, 100}})
				}
			}
			buf := [][]float32{make([]float32, frames), make([]float32, frames)}
			b.Process(buf, buf)
			start += frames
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: events at %v, want %v", name, got, c.want)
		}
	}
}

// the block goes into the server's buffer a whole number of times where it can
func TestBlockSize(t *testing.T) {
	for server, want := range map[int]int{64: 64, 256: 256, 480: 240, 1024: 256, 2048: 256, 441: 147, 257: 256} {
		if got := blockSize(server); got != want {
			t.Errorf("a server of %d frames: blocks of %d, want %d", server, got, want)
		}
	}
}
