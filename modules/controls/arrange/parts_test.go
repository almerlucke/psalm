package arrange

import (
	"slices"
	"testing"

	"github.com/almerlucke/genny/sequence"
	"github.com/almerlucke/genny/template"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/score"
)

func TestParts(t *testing.T) {
	f := testForm() // Intro 2, Verse 4, Outro 2 bars
	p := psalm.New(nil)
	keys, lead, glass := &recorder{Module: psalm.NewControl()}, &recorder{Module: psalm.NewControl()}, &recorder{Module: psalm.NewControl()}
	for _, r := range []*recorder{keys, lead, glass} {
		r.SetSelf(r)
		r.AddTo(p)
	}
	f.Part(p, keys, "keys", score.Config{}, func(s Section) []score.Note { // a note every bar, everywhere
		return PerBar(s, func(int) []score.Note { return score.Notes(4, 60) })
	})
	f.Part(p, lead, "lead", score.Config{}, Only("Verse", func(s Section) []score.Note {
		return PerBar(s, func(int) []score.Note { return score.Notes(4, 72) })
	}))
	f.Stream(p, glass, "glass", func(s Section) *Stream {
		if s.Name != "Outro" {
			return nil
		}
		return &Stream{Rhythm: sequence.NewLoop(4.0), Message: template.Template{"pitch": 84.0}}
	})
	a := NewArrangement(f)
	a.AddTo(p)
	if !slices.Equal(f.Parts(), []string{"keys", "lead", "glass"}) {
		t.Fatalf("the parts in the order they were added: %v", f.Parts())
	}
	bars := func(n float64) {
		for range int(n * 4 * 60 / psalm.BPM() * psalm.SampleRate() / float64(psalm.BufferSize())) {
			p.ResetRun()
			p.Run()
		}
	}
	bars(1)
	if !f.PartPlaying("keys") || f.PartPlaying("lead") || f.PartPlaying("glass") {
		t.Fatal("in the intro only the keys play")
	}
	f.SetPartEnabled("keys", false)
	bars(2.5) // into the verse
	if !f.PartPlaying("lead") || f.PartEnabled("keys") {
		t.Fatal("in the verse the lead plays; the keys stay off")
	}
	keysBefore := len(keys.triggers)
	bars(2)
	if len(keys.triggers) != keysBefore {
		t.Fatal("a part switched off plays no notes")
	}
	f.SetPartEnabled("keys", true)
	f.SetPartEnabled("glass", false) // before the outro
	bars(1)
	if len(keys.triggers) == keysBefore {
		t.Fatal("switched on again it plays, in time")
	}
	bars(1) // into the outro
	if len(glass.triggers) != 0 || !f.PartPlaying("glass") {
		t.Fatalf("a stream switched off sends nothing, but it plays in the outro: %d", len(glass.triggers))
	}

	// the state a view shows: the parts on, and the ones playing in the outro (keys and glass)
	st := f.PartStates()
	if len(st) != 3 || !st[0].Enabled || !st[1].Enabled || st[2].Enabled || !st[0].Active || st[1].Active || !st[2].Active {
		t.Fatalf("on: keys and lead; playing in the outro: keys and glass: %+v", st)
	}
	f.EnablePartAt(1, false)
	f.EnablePartAt(7, false) // a part the form doesn't have: ignored
	if f.PartEnabled("lead") {
		t.Fatal("EnablePartAt should switch the part")
	}
}
