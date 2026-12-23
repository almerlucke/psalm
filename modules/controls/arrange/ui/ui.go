// Package ui puts the arrangement on a panel: the tiles of a transport and the tiles of the parts
// of a form. It is the only part of arrange that knows the panel; the rest of it plays a song
// without one.
package ui

import (
	"github.com/almerlucke/psalm/modules/controls/arrange"
	"github.com/almerlucke/psalm/modules/controls/panel"
)

// Transport puts a transport on a panel: a tile per section (tap one to play it next, tap its
// switch to turn it on or off; the section playing shows how far it is), a switch to repeat the
// section playing and a choice of when a section asked for starts (at the end of the section
// playing, or at the next bar). The sections that are on, the repeat and the jump are kept in
// presets. Name is the name of the tiles; the switch and the choice are "<name> repeat" and
// "<name> jump" (shown as Repeat and Jump at). Every tile is a button too, "<name>/<section>": bind
// it to a pad of a MIDI controller (MIDI learn on the page, or ctl.Param("Song/Chorus").BindNote)
func Transport(ctl *panel.Panel, t *arrange.Transport, name string) *arrange.Transport {
	ctl.Cues(name, cuer{t})
	ctl.Toggle(name+" repeat", panel.Func(func(v float64) { t.SetRepeat(v >= 0.5) }),
		panel.Label("Repeat"), panel.Default(boolValue(t.Repeat())))
	ctl.Select(name+" jump", []string{"section end", "next bar"}, func(i int) { t.SetJump(arrange.JumpAt(i)) },
		panel.Label("Jump at"), panel.Default(float64(t.Jump())))
	return t
}

func boolValue(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// cuer shows a transport as a cue list on a panel
type cuer struct{ t *arrange.Transport }

func (c cuer) CueNames() []string { return c.t.Sections() }

func (c cuer) CueState() panel.CueState {
	st := c.t.State()
	return panel.CueState{Playing: st.Playing, Queued: st.Queued, Progress: st.Progress, Enabled: st.Enabled}
}

func (c cuer) QueueCue(i int) { c.t.QueueAt(i) }

func (c cuer) EnableCue(i int, on bool) { c.t.EnableAt(i, on) }

// Parts puts the parts of a form on a panel: a tile per part, tap it to switch the part off or on;
// the parts that play in the section playing light up. Which parts are on is kept in presets. Every
// tile is a button too, "<name>/<part>", for a pad of a MIDI controller
func Parts(ctl *panel.Panel, f *arrange.Form, name string) *arrange.Form {
	ctl.Cues(name, PartCues(func() *arrange.Form { return f }), panel.CueToggles())
	return f
}

// PartCues shows the parts of a form as a cue list of toggles (panel.Cuer); form gives the form, nil
// for none (a playlist gives the form of the song playing)
func PartCues(form func() *arrange.Form) panel.Cuer { return partCuer{form} }

// partCuer is the parts of a form as a cue list: every cue on or off, the ones playing active
type partCuer struct{ form func() *arrange.Form }

func (c partCuer) parts() []arrange.PartState {
	if f := c.form(); f != nil {
		return f.PartStates()
	}
	return nil
}

func (c partCuer) CueNames() []string {
	var names []string
	for _, p := range c.parts() {
		names = append(names, p.Name)
	}
	return names
}

func (c partCuer) CueState() panel.CueState {
	st := panel.CueState{Playing: -1, Queued: -1}
	for _, p := range c.parts() {
		st.Enabled = append(st.Enabled, p.Enabled)
		st.Active = append(st.Active, p.Active)
	}
	return st
}

func (c partCuer) QueueCue(int) {} // parts are switched, not asked for

func (c partCuer) EnableCue(i int, on bool) {
	if f := c.form(); f != nil {
		f.EnablePartAt(i, on)
	}
}
