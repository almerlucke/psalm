package piano

import (
	"testing"

	"github.com/almerlucke/psalm"
)

// the fade of a voice that is taken is heard to its end, over runs shorter than the one it sounded in
func TestStolenVoiceFadesOverShortRuns(t *testing.T) {
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	a := NewPoly(Presets["grand"](), 2)
	a.AddTo(p)
	p.Out(a)
	for i, k := range []float64{48, 55} {
		keyOn(a, string(rune('a'+i)), k)
		p.SetFrames(256)
		p.ResetRun()
		p.Run()
	}
	keyOn(a, "c", 60) // takes a voice, in the next run of 256 frames
	if !a.fadeOut.Active() || a.fadeOut.Len() != a.Config().BufferSize {
		t.Fatalf("fading %v over %d, want a buffer", a.fadeOut.Active(), a.fadeOut.Len())
	}
	p.SetFrames(64) // the run it is heard in is shorter
	p.ResetRun()
	p.Run()
	if !a.fadeOut.Active() {
		t.Fatal("the fade is over before it was heard")
	}
	for range a.Config().BufferSize/64 - 2 {
		p.SetFrames(64)
		p.ResetRun()
		p.Run()
		if !a.fadeOut.Active() {
			t.Fatal("the fade is over before it was heard")
		}
	}
	p.SetFrames(64)
	p.ResetRun()
	p.Run()
	if a.fadeOut.Active() {
		t.Fatal("the fade is not over after its buffer")
	}
}
