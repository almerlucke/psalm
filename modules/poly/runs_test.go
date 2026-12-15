package poly

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
)

// a voice that gives 1 until it is started again, then 0
type dcVoice struct {
	*mockVoice
	started int
}

func (v *dcVoice) NoteOn(amplitude float64, message psalm.Message, tick psalm.CtrlTick, config psalm.Config) {
	v.mockVoice.NoteOn(amplitude, message, tick, config)
	v.lifeSpan = 0 // lives until let go
	v.started++
}

func (v *dcVoice) Synthesize() {
	x := float32(0)
	if v.started == 1 {
		x = 1
	}
	for _, ch := range v.Output(0).Channels {
		for i := range ch {
			ch[i] = x
		}
	}
}

// a voice that is cut when another takes its place fades out over a buffer, whatever the lengths of
// the runs, not over the first run only
func TestStolenVoiceFadesInRunsOfAnyLength(t *testing.T) {
	for _, run := range []int{256, 100, 64, 7, 1} {
		ps := psalm.New(nil)
		defer ps.SetFrames(1 << 20) // the next test finds whole buffers
		v := &dcVoice{mockVoice: newMockVoice()}
		v.SetSelf(v)
		p := New(psalm.Stereo, []*dcVoice{v})
		p.AddTo(ps)
		ps.Out(p)
		bs := p.Config().BufferSize
		step := func() []float32 {
			ps.SetFrames(run)
			ps.ResetRun()
			ps.Run()
			return append([]float32(nil), p.Output(0).Channels[0]...)
		}
		on := func(id string) {
			p.ReceiveMessage(psalm.Message{"command": "trigger", "tick": psalm.CtrlTick{}, "amplitude": 1.0, "message": psalm.Message{}, "noteOn": id})
		}
		on("a")
		step()
		on("b") // takes the one voice: what sounded fades out
		total := (bs + run - 1) / run * run
		var got []float32
		for len(got) < total+2*run {
			got = append(got, step()...)
		}
		for k := 0; k < total; k++ {
			if want := 1 - float32(k)/float32(total); math.Abs(float64(got[k]-want)) > 1e-5 {
				t.Fatalf("run %d: frame %d is %v, want %v", run, k, got[k], want)
			}
		}
		for k := total; k < len(got); k++ {
			if got[k] != 0 {
				t.Fatalf("run %d: sound left after the fade: frame %d is %v", run, k, got[k])
			}
		}
	}
}
