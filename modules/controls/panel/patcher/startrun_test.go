package patcher_test

import (
	"slices"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
)

// where the song starts is sent when the run starts, before anything plays; the triggers wait for
// the first tick, and nothing is sent twice

func TestHarmonySendsItsFirstChordAtTheStart(t *testing.T) {
	r := newHarmonyRig(t, "A 3, B 2", "A: Dm7 G7*2\nB: Cmaj7")
	hear := r.add("hear")
	for i := range 3 {
		r.connect(patcher.Cable{From: r.harmony, Out: i, To: hear, In: i})
	}
	h := r.pt.Module(r.harmony)
	h.StartRun(psalm.RunStart{})
	h.StartRun(psalm.RunStart{}) // a run without a tick: nothing again
	if len(r.chords.chords) != 1 || !slices.Equal(r.chords.chords[0], []float64{50, 53, 57, 60}) || len(r.chords.basses) != 1 || len(r.chords.change) != 0 {
		t.Fatalf("at the start: chords %v, basses %v, triggers %v", r.chords.chords, r.chords.basses, r.chords.change)
	}
	h.CtrlTick(psalm.CtrlTick{})
	if len(r.chords.chords) != 1 || len(r.chords.basses) != 1 || len(r.chords.change) != 1 {
		t.Errorf("at the tick: chords %v, basses %v, triggers %v: the trigger, and the notes not again", r.chords.chords, r.chords.basses, r.chords.change)
	}
	// started over, the first chord goes out again, though it is the one sent last
	h.(psalm.Restarter).Restart()
	h.StartRun(psalm.RunStart{})
	h.CtrlTick(psalm.CtrlTick{})
	if len(r.chords.chords) != 2 || len(r.chords.change) != 2 || !slices.Equal(r.chords.chords[1], r.chords.chords[0]) {
		t.Errorf("after a restart: chords %v, triggers %v", r.chords.chords, r.chords.change)
	}
}

func TestLaneSendsItsValueAtTheStart(t *testing.T) {
	r := newSongRig(t, "A 1, B 1")
	lane, hear := r.add("lane"), r.add("hear")
	if err := r.pt.SetText(lane, "curves", "A: 0.25\nB: 0.5"); err != nil {
		t.Fatal(err)
	}
	r.connect(patcher.Cable{From: lane, Out: 0, To: hear, In: 2})
	l := r.pt.Module(lane)
	l.StartRun(psalm.RunStart{})
	l.StartRun(psalm.RunStart{})
	if !slices.Equal(r.hear.values, []float64{0.25}) {
		t.Fatalf("at the start: %v, want 0.25 once", r.hear.values)
	}
	l.CtrlTick(psalm.CtrlTick{})
	if !slices.Equal(r.hear.values, []float64{0.25}) {
		t.Errorf("at the tick: %v, the same value is not sent again", r.hear.values)
	}
	l.(psalm.Restarter).Restart() // started over: the value where the song starts goes out again
	l.StartRun(psalm.RunStart{})
	if !slices.Equal(r.hear.values, []float64{0.25, 0.25}) {
		t.Errorf("after a restart: %v", r.hear.values)
	}
}

func TestSongSendsItsSectionAtTheStart(t *testing.T) {
	r := newSongRig(t, "A 1, B 1")
	hear := r.add("hear")
	for i := range 3 {
		r.connect(patcher.Cable{From: r.song, Out: i, To: hear, In: i})
	}
	s := r.pt.Module(r.song)
	s.StartRun(psalm.RunStart{})
	s.StartRun(psalm.RunStart{})
	if !slices.Equal(r.hear.values, []float64{0}) || len(r.hear.at) != 0 {
		t.Fatalf("at the start: section %v, triggers %v: the number only", r.hear.values, r.hear.at)
	}
	s.CtrlTick(psalm.CtrlTick{})
	if !slices.Equal(r.hear.values, []float64{0}) || len(r.hear.at[0]) != 1 || len(r.hear.at[1]) != 1 {
		t.Errorf("at the tick: section %v, triggers %v: the triggers, and the number not again", r.hear.values, r.hear.at)
	}
	s.(psalm.Restarter).Restart()
	s.StartRun(psalm.RunStart{})
	s.CtrlTick(psalm.CtrlTick{})
	if !slices.Equal(r.hear.values, []float64{0, 0}) || len(r.hear.at[1]) != 2 {
		t.Errorf("after a restart: section %v, triggers %v", r.hear.values, r.hear.at)
	}
}

// the notes sent at the start of the run count for the first tick only: a tick that finds no chord
// clears them, and the chord that comes later is sent whole
func TestHarmonyEarlyNotesCountOnce(t *testing.T) {
	r := newHarmonyRig(t, "A 3, B 2", "A: Dm7")
	hear := r.add("hear")
	for i := range 3 {
		r.connect(patcher.Cable{From: r.harmony, Out: i, To: hear, In: i})
	}
	h := r.pt.Module(r.harmony)
	h.StartRun(psalm.RunStart{})
	if err := r.pt.SetText(r.harmony, "chords", "B: Cmaj7"); err != nil { // none for the first section
		t.Fatal(err)
	}
	h.CtrlTick(psalm.CtrlTick{})
	if err := r.pt.SetText(r.harmony, "chords", "A: Dm7"); err != nil {
		t.Fatal(err)
	}
	h.CtrlTick(psalm.CtrlTick{})
	if len(r.chords.chords) != 2 || len(r.chords.basses) != 2 || len(r.chords.change) != 1 {
		t.Errorf("chords %v, basses %v, triggers %v: the chord is sent whole when it comes back", r.chords.chords, r.chords.basses, r.chords.change)
	}
}

// what the song, a lane and a harmony send does not depend on the length of the runs: runs of all
// lengths, down to one frame, give what whole buffers give, a restart in between included. Every
// cycle of cycle is 2560 frames, so the restart falls on the start of a run in both
var cycle = []int{256, 1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153}

const restartAt = 86 * 2560 // frames: about 5 s of 8, of songs of bars of 2 s

// playRuns runs a patch for 8 seconds in runs of the lengths (nil: whole ones), restarting it once
func playRuns(t *testing.T, p *psalm.Psalm, lengths []int) {
	t.Helper()
	for done, i := 0, 0; done < 8*44100; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		if done == restartAt {
			p.Restart()
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		done += n
	}
}

func TestSongAndLaneDoNotDependOnTheRuns(t *testing.T) {
	play := func(lengths []int) *heard {
		r := newSongRig(t, "A 1, B 1, C 2")
		lane, hear := r.add("lane"), r.add("hear")
		if err := r.pt.SetText(lane, "curves", "A: 0.25\nC: 0.5 → 1"); err != nil {
			t.Fatal(err)
		}
		for i := range 3 {
			r.connect(patcher.Cable{From: r.song, Out: i, To: hear, In: i})
		}
		r.connect(patcher.Cable{From: lane, Out: 0, To: hear, In: 2})
		playRuns(t, r.p, lengths)
		return r.hear
	}
	whole, short := play(nil), play(cycle)
	if len(whole.values) < 8 || len(whole.at[0]) < 5 {
		t.Fatalf("whole buffers: %v, %v: too little to compare", whole.values, whole.at)
	}
	if !slices.Equal(whole.values, short.values) {
		t.Errorf("values: %v, in short runs %v", whole.values, short.values)
	}
	for i := range 2 {
		if !slices.Equal(whole.at[i], short.at[i]) {
			t.Errorf("triggers of output %d: %v, in short runs %v", i, whole.at[i], short.at[i])
		}
	}
}

func TestHarmonyDoesNotDependOnTheRuns(t *testing.T) {
	play := func(lengths []int) *chordsHeard {
		r := newHarmonyRig(t, "A 1, B 1", "A: Dm7 G7\nB: Cmaj7")
		hear := r.add("hear")
		for i := range 3 {
			r.connect(patcher.Cable{From: r.harmony, Out: i, To: hear, In: i})
		}
		playRuns(t, r.p, lengths)
		return r.chords
	}
	whole, short := play(nil), play(cycle)
	if len(whole.chords) < 5 {
		t.Fatalf("whole buffers: %v: too little to compare", whole.chords)
	}
	if !slices.EqualFunc(whole.chords, short.chords, slices.Equal) || !slices.Equal(whole.basses, short.basses) || !slices.Equal(whole.change, short.change) {
		t.Errorf("chords %v, basses %v, triggers %v; in short runs %v, %v, %v", whole.chords, whole.basses, whole.change, short.chords, short.basses, short.change)
	}
}
