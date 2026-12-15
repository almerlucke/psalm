package keyboard_test

import (
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/midi"
	"github.com/almerlucke/psalm/modules/controls/keyboard"
)

// reads keeps the frames asked for, and has an event in every read
type reads struct{ frames []int }

func (r *reads) Read(events []midi.Event, frames int, _ float64) []midi.Event {
	r.frames = append(r.frames, frames)
	return append(events, midi.Event{Message: midi.Message{0xb0, 1, 64}, Offset: frames - 1})
}

// the input is read once every run, one without a tick too, and its events keep their place
func TestReadsEveryRun(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 60, PPQ: 96, SampleRate: 48000, BufferSize: 256}) // a tick is 500 samples
	defer psalm.PopConfig()
	p := psalm.New(nil)
	defer p.Close()
	in := &reads{}
	k := keyboard.New(in, keyboard.Config{})
	k.AddTo(p)
	var at, want []int64
	k.OnControl(1, func(_ float64, tick psalm.CtrlTick) { at = append(at, tick.SampleTimestamp) })

	lengths, start := []int{256, 1, 77, 13, 200}, 0
	for i := range 50 {
		n := lengths[i%len(lengths)]
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		start += n
		want = append(want, int64(start-1))
		if len(in.frames) != i+1 || in.frames[i] != n {
			t.Fatalf("run %d of %d frames: read %v", i, n, in.frames)
		}
	}
	if len(at) != len(want) {
		t.Fatalf("%d events handled of %d", len(at), len(want))
	}
	for i := range at {
		if at[i] != want[i] {
			t.Fatalf("event %d at sample %d, want %d", i, at[i], want[i])
		}
	}
}
