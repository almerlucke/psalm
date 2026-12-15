package jackengine

import (
	"slices"
	"testing"

	"github.com/almerlucke/go-jack"
)

// the events of a buffer JACK delivers reach the run that renders their frame, at its place there,
// whatever the lengths delivered and rendered. No server is needed: the events are put there
func TestMIDIReachesTheRun(t *testing.T) {
	type event struct{ run, offset int }
	const size = 8 // the most frames of a run
	for name, c := range map[string]struct {
		lengths []int // of the buffers delivered
		at      []int // frames of events, counted from the start of the stream
		want    []event
	}{
		"one run":         {[]int{8, 8}, []int{0, 7, 8, 15}, []event{{0, 0}, {0, 7}, {1, 0}, {1, 7}}},
		"larger buffers":  {[]int{20, 20}, []int{5, 11, 17, 19, 23}, []event{{0, 5}, {1, 3}, {2, 1}, {2, 3}, {3, 3}}},
		"smaller buffers": {[]int{3, 3, 3}, []int{2, 4, 8}, []event{{0, 2}, {1, 1}, {2, 2}}},
	} {
		in := &MidiInput{}
		var got []event
		run, start := 0, 0
		for _, frames := range c.lengths {
			var events []*jack.MidiData
			for _, at := range c.at {
				if at >= start && at < start+frames {
					events = append(events, &jack.MidiData{Time: uint32(at - start), Buffer: []byte{0x90, 60, 100}})
				}
			}
			in.begin(events)
			for from := 0; from < frames; from += size { // what psalm's callback does
				for _, ev := range in.Read(nil, min(size, frames-from), 48000) {
					got = append(got, event{run, ev.Offset})
				}
				run++
			}
			in.keep()
			start += frames
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: events at %v, want %v", name, got, c.want)
		}
	}
}

// events of a buffer that the patch did not render come at the start of the next run
func TestMIDIKeptWhenNotRead(t *testing.T) {
	in := &MidiInput{}
	in.begin([]*jack.MidiData{{Time: 5, Buffer: []byte{0x90, 60, 100}}})
	in.keep() // never read
	in.begin(nil)
	got := in.Read(nil, 8, 48000)
	if len(got) != 1 || got[0].Offset != 5 {
		t.Errorf("got %v, want the event at frame 5", got)
	}
	if got := in.Read(nil, 8, 48000); len(got) != 0 {
		t.Errorf("read twice: %v", got)
	}
}

// a patch that does not read (a held clock) does not make the events pile up
func TestMIDIPendingIsBounded(t *testing.T) {
	in := &MidiInput{}
	for range 3 * maxPending {
		in.begin([]*jack.MidiData{{Time: 5, Buffer: []byte{0x90, 60, 100}}})
		in.keep()
	}
	if len(in.pending) != maxPending {
		t.Errorf("%d events kept, want %d", len(in.pending), maxPending)
	}
}

// the outputs go to the first sinks, left to left and right to right, as far as both go
func TestPairPorts(t *testing.T) {
	outs := []string{"psalm:out_0", "psalm:out_1"}
	for name, c := range map[string]struct {
		sinks []string
		want  [][2]string
	}{
		"two":  {[]string{"dev:FL", "dev:FR", "other:FL"}, [][2]string{{"psalm:out_0", "dev:FL"}, {"psalm:out_1", "dev:FR"}}},
		"one":  {[]string{"dev:mono"}, [][2]string{{"psalm:out_0", "dev:mono"}}},
		"none": {nil, nil},
	} {
		if got := pairPorts(outs, c.sinks); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
