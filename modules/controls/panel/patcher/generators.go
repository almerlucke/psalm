package patcher

import (
	"encoding/json"
	"slices"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/arrange"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/panel/chordmodel"
	cmpage "github.com/almerlucke/psalm/modules/controls/panel/chordmodel/page"
	g "github.com/almerlucke/psalm/modules/patchbay/generators"
)

// The clocks, sequences, voices, the song and its harmony, the lanes and gates, automation and the chord model are the
// patchbay's (modules/patchbay/generators), which need no page; this puts the page on the ones that have one.

// noSettings is the settings of a module that keeps its sound as a state
type noSettings = g.NoSettings

// paged is a kind of the patchbay with a page: page gets what Make made and returns the page parts (the zero Page: none)
func paged(k Kind, page func(m *Made) Page) Kind {
	make := k.Make
	k.Make = func(preset string) (*Made, error) {
		m, err := make(preset)
		if err != nil {
			return nil, err
		}
		m.Front = page(m)
		return m, nil
	}
	return k
}

// ChordModelKind is the chord model: a matrix of how likely each chord is to follow another, a progression drawn from it, and a button that writes it into the harmony of
// the patch; it plays the progression through the synths its notes output is cabled to
func ChordModelKind() Kind {
	return paged(g.ChordModelKind(), func(m *Made) Page {
		cm, ok := m.Module.(*chordmodel.Module)
		if !ok {
			return Page{}
		}
		return Page{Edit: func(page *panel.Panel, name, _ string) Settings {
			page.Section("Chords")
			cmpage.Add(page, name, cm)
			return noSettings{}
		}}
	})
}

// songCues shows the transport of the song a module made as a cue list (whatever transport it
// has now: typed again, the sections change)
type songCues struct{ s *g.SongForm }

func (c songCues) CueNames() []string {
	if tr := c.s.Transport(); tr != nil {
		return tr.Sections()
	}
	return nil
}

func (c songCues) CueState() panel.CueState {
	st := panel.CueState{Playing: -1, Queued: -1}
	tr := c.s.Transport()
	if tr == nil {
		return st
	}
	names := tr.Sections()
	st.Names = names
	playing, progress := tr.Playing()
	st.Playing, st.Progress = slices.Index(names, playing), progress
	st.Queued = slices.Index(names, tr.Queued())
	for _, n := range names {
		st.Enabled = append(st.Enabled, tr.Enabled(n))
	}
	return st
}

func (c songCues) QueueCue(i int) {
	tr := c.s.Transport()
	if tr == nil {
		return
	}
	if names := tr.Sections(); i >= 0 && i < len(names) {
		tr.Queue(names[i])
	} else {
		tr.Queue("")
	}
}

func (c songCues) EnableCue(i int, on bool) {
	if tr := c.s.Transport(); tr != nil {
		if names := tr.Sections(); i >= 0 && i < len(names) {
			tr.SetEnabled(names[i], on)
		}
	}
}

// partCues shows the gates of a song as tiles: a tap switches one on or off, those letting through
// now light up
type partCues struct{ s *g.Song }

func (c partCues) CueNames() []string {
	var names []string
	for _, gate := range c.s.Gates() {
		names = append(names, gate.Name())
	}
	return names
}

func (c partCues) CueState() panel.CueState {
	st := panel.CueState{Playing: -1, Queued: -1}
	for _, gate := range c.s.Gates() {
		st.Names = append(st.Names, gate.Name())
		st.Enabled = append(st.Enabled, gate.On())
		st.Active = append(st.Active, gate.Open())
	}
	return st
}

func (c partCues) QueueCue(int) {}

func (c partCues) EnableCue(i int, on bool) {
	if gs := c.s.Gates(); i >= 0 && i < len(gs) {
		gs[i].SetOn(on)
	}
}

// songSettings are the settings of a song module kept with a patch: repeat, jump, loop
type songSettings struct {
	repeat, jump, loop, key, scale, low *panel.Param
}

func (st songSettings) params() map[string]*panel.Param {
	all := map[string]*panel.Param{"repeat": st.repeat, "jump": st.jump, "loop": st.loop, "key": st.key, "scale": st.scale, "low": st.low}
	for k, p := range all {
		if p == nil {
			delete(all, k)
		}
	}
	return all
}

func (st songSettings) Values() map[string]float64 {
	out := map[string]float64{}
	for k, p := range st.params() {
		out[k] = p.Value()
	}
	return out
}

func (st songSettings) Apply(values map[string]float64) {
	for key, p := range st.params() {
		if v, ok := values[key]; ok {
			p.Set(v)
		}
	}
}

// SongKind is the kind of song modules: the song of the patch (one at a time: the last made), with its harmony (the chords per section, which the parts, melodists and rolls follow)
// and the chord model that draws them inside it. Without chords it has no harmony; the chords the others follow are the first ones typed
func SongKind() Kind {
	return paged(g.SongKind(), func(m *Made) Page {
		s, ok := m.Module.(*g.SongForm)
		if !ok {
			return Page{}
		}
		h, cm := s.Harmony(), s.Model()
		var st songSettings
		// the chord model is the state of a song (a patch keeps it, and the settings of the editor with it: a module with a state does not have them set again)
		m.State = func() (string, error) {
			b, err := json.Marshal(map[string]any{"model": cm.StateText(), "settings": st.Values()})
			return string(b), err
		}
		m.SetState = func(text string) error {
			var v struct {
				Model    string             `json:"model"`
				Settings map[string]float64 `json:"settings"`
			}
			if err := json.Unmarshal([]byte(text), &v); err != nil {
				return err
			}
			st.Apply(v.Settings)
			return cm.SetStateText(v.Model)
		}
		return Page{Edit: func(page *panel.Panel, name, _ string) Settings {
			page.Section("Song")
			page.Cues(name+" sections", songCues{s}, panel.CueSlots(32))
			page.Cues(name+" parts", partCues{s.Song()}, panel.CueSlots(32), panel.CueToggles()) // its gates: a tap switches one
			st = songSettings{
				repeat: page.Toggle(name+" repeat", panel.Func(func(v float64) {
					if tr := s.Transport(); tr != nil {
						tr.SetRepeat(v >= 0.5)
					}
				}), panel.Label("Repeat")),
				jump: page.Select(name+" jump", []string{"section end", "next bar"}, func(i int) {
					if tr := s.Transport(); tr != nil {
						tr.SetJump(arrange.JumpAt(i))
					}
				}, panel.Label("Jump at")),
				loop: page.Toggle(name+" loop", panel.Func(func(v float64) { s.SetLoop(v >= 0.5) }), panel.Label("Loop"), panel.Default(1)),
			}
			page.Section("Harmony")
			st.key = page.Select(name+" key", Keys, func(i int) { h.ReceiveMessage(psalm.Message{"key": i}) }, panel.Label("Key (of the numerals)"))
			st.scale = page.Select(name+" scale", Scales, func(i int) { h.ReceiveMessage(psalm.Message{"scale": i}) }, panel.Label("Scale (of the numerals)"), panel.Default(float64(slices.Index(Scales, "major"))))
			st.low = page.Knob(name+" low", 24, 84, panel.Linear, panel.Func(func(v float64) { h.ReceiveMessage(psalm.Message{"low": v}) }), panel.Label("Lowest note"), panel.Step(1), panel.Default(48))
			page.Section("Chords")
			cmpage.Add(page, name+" chords", cm)
			return st
		}}
	})
}

// gateSettings are a gate's settings kept with a patch: on or off
type gateSettings struct{ g *g.Gate }

func (st gateSettings) Values() map[string]float64 {
	if st.g.On() {
		return map[string]float64{"on": 1}
	}
	return map[string]float64{"on": 0}
}

func (st gateSettings) Apply(values map[string]float64) {
	if v, ok := values["on"]; ok {
		st.g.SetOn(v >= 0.5)
	}
}

// gateKind is the kind of gates, with its switch on the page: the tile in the song's side panel sets it too
func gateKind(k Kind) Kind {
	return paged(k, func(m *Made) Page {
		gate, ok := m.Module.(*g.Gate)
		if !ok {
			return Page{}
		}
		return Page{Edit: func(page *panel.Panel, name, _ string) Settings {
			page.Section("Gate")
			on := page.Toggle(name+" on", panel.Func(func(v float64) { gate.Switch(v >= 0.5) }), panel.Label("On"), panel.Default(1))
			gate.Follow(func(v bool) {
				x := 0.0
				if v {
					x = 1
				}
				on.Set(x)
			})
			return gateSettings{gate}
		}}
	})
}

// Generators are the kinds of module that make notes and values: clocks, sequences, voices, the song, lanes, automation, parts, the harmony, the chord model, the melodist, the log, the note roll, the arpeggiator, the looper, quantize
func Generators() []Kind {
	var out []Kind
	for _, k := range g.Generators() {
		switch k.Name {
		case "song":
			k = SongKind()
		case "gate":
			k = gateKind(k)
		case "chordmodel":
			k = ChordModelKind()
		}
		out = append(out, k)
		switch k.Name {
		case "chordmodel":
			out = append(out, melodistKind(), LogKind(), NoteRollKind())
		case "arp":
			out = append(out, LooperKind())
		}
	}
	return out
}

// AddVoice adds what plays one thing in the sections of the song and gives it a name: a rhythm (a voice: a pattern, pitches and the notes that play them), a melody (a part, notes
// written per section) or a melodist (a melody made while it plays). It plays on the instrument when it is given (an id of the patch), and the ids of the modules it made come back
func (pt *Patcher) AddVoice(kind, name, instrument string) ([]string, error) {
	return g.AddVoice(pt.Bay, kind, name, instrument)
}

// Chords is what the grid asks of the chord model: "draw" new chords for a section ("" the lines without a section) and write them to the harmony, "live" to have them drawn again
// every time the song leaves a section (on) or not. The model and the harmony are added when the patch has none; the key and scale of the harmony are the model's
func (pt *Patcher) Chords(action, section string, on bool) error {
	return g.Chords(pt.Bay, action, section, on)
}
