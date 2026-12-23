package ui_test

import (
	"slices"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/arrange"
	"github.com/almerlucke/psalm/modules/controls/arrange/ui"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/score"
)

func TestTransportOnAPanel(t *testing.T) {
	p := psalm.New(nil)
	ctl := panel.New(p, "Test")
	f := arrange.NewForm(arrange.Section{Name: "A", Bars: 2}, arrange.Section{Name: "B", Bars: 1}, arrange.Section{Name: "C", Bars: 1})
	f.Loop = true
	tr := ui.Transport(ctl, f.Transport(), "Song")
	cs := ctl.CuesByName("Song")
	if cs == nil || !slices.Equal(cs.Names, []string{"A", "B", "C"}) || ctl.Param("Song repeat") == nil || ctl.Param("Song jump") == nil || ctl.Param("Song/B") == nil {
		t.Fatal("the controls should add the sections, the repeat and the jump")
	}
	cs.Queue(2)
	cs.Enable(1, false)
	if tr.Queued() != "C" || tr.Enabled("B") {
		t.Fatal("the tiles should queue and switch the sections")
	}
	ctl.Param("Song repeat").Set(1)
	ctl.Param("Song jump").Set(1)
	ctl.CtrlTick(psalm.CtrlTick{TickTimestamp: 1})
	if !tr.Repeat() || tr.Jump() != arrange.AtBar {
		t.Fatal("the switch and the choice should set the repeat and the jump")
	}
	tr.At(0, 4) // queued before the start: the song starts with it
	if st := cs.State(); st.Playing != 2 || st.Queued != -1 || st.Enabled[1] {
		t.Fatalf("the tiles should show the transport: %+v", st)
	}
}

func TestPartsOnAPanel(t *testing.T) {
	p := psalm.New(nil)
	f := arrange.NewForm(arrange.Section{Name: "Intro", Bars: 2}, arrange.Section{Name: "Verse", Bars: 4})
	for _, name := range []string{"keys", "lead"} {
		m := psalm.NewControl()
		m.SetSelf(m)
		m.AddTo(p)
		f.Part(p, m, name, score.Config{}, func(s arrange.Section) []score.Note {
			return arrange.PerBar(s, func(int) []score.Note { return score.Notes(4, 60) })
		})
	}
	ctl := panel.New(p, "Test")
	ui.Parts(ctl, f, "Parts")
	cs := ctl.CuesByName("Parts")
	if !cs.Toggles || !slices.Equal(cs.Names, f.Parts()) {
		t.Fatal("the parts as a cue list of switches")
	}
	ctl.Param("Parts/lead").Press()
	ctl.CtrlTick(psalm.CtrlTick{TickTimestamp: 1})
	if f.PartEnabled("lead") || !f.PartEnabled("keys") {
		t.Fatal("the tile's button should switch the part")
	}
	snap := ctl.Snapshot()
	if snap["Parts/lead"] != 0 || snap["Parts/keys"] != 1 {
		t.Fatalf("the parts that are on should be in the snapshot: %v", snap)
	}
}
