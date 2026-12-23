package generators

import (
	"fmt"
	"strings"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/panel/chordmodel"
	"github.com/almerlucke/psalm/modules/patchbay"
)

// ChordModelKind is the chord model: a matrix of how likely each chord is to follow another, a progression drawn from it, and a button that writes it into the harmony of
// the patch; it plays the progression through the synths its notes output is cabled to
func ChordModelKind() patchbay.Kind {
	return patchbay.Kind{Name: "chordmodel", Group: "Song", Outs: []patchbay.Port{{Name: "notes", Type: patchbay.Notes}},
		Make: func(string) (*patchbay.Made, error) {
			m := newChordModel()
			return &patchbay.Made{Module: m,
				State:    func() (string, error) { return m.StateText(), nil },
				SetState: m.SetStateText,
				Notes:    func(targets []psalm.Receiver) { m.SetTargets(targets...) }}, nil
		}}
}

// newChordModel is a chord model that knows the song of its patch and writes into its harmony
func newChordModel() *chordmodel.Module {
	m := chordmodel.New()
	m.SetLink(chordmodel.Link{
		Sections: func() []chordmodel.Section {
			tr := SongOf(m.Env()).Transport()
			if tr == nil {
				return nil
			}
			var out []chordmodel.Section
			for _, s := range tr.Form().Sections {
				out = append(out, chordmodel.Section{Name: s.Name, Bars: s.Bars})
			}
			return out
		},
		Bake: func(section, chords string) error { return bakeChords(m.Env(), section, chords) },
		Where: func(tick psalm.CtrlTick) (string, bool) {
			pos, ok := SongOf(m.Env()).At(tick, m.Config().PPQ)
			if !ok || pos.Ended {
				return "", false
			}
			return pos.Section.Name, true
		},
	})
	return m
}

// NoSettings is the settings of a module that keeps its sound as a state
type NoSettings struct{}

// Values returns none
func (NoSettings) Values() map[string]float64 { return map[string]float64{} }

// Apply takes none
func (NoSettings) Apply(map[string]float64) {}

// bakeChords writes chords into the harmony of the patch: the line of a section (the others keep theirs), or what is not a section's line
func bakeChords(env *psalm.Env, section, chords string) error {
	pt, ok := patchbay.Of(env)
	if !ok {
		return fmt.Errorf("this module is not in a patch")
	}
	nodes, _ := pt.View()
	id, text := "", ""
	for _, kind := range []string{"harmony", "song"} { // a harmony of its own first, else the chords of the song
		for _, n := range nodes {
			if t, has := n.Texts["chords"]; has && n.Kind == kind && id == "" {
				id, text = n.ID, t
			}
		}
	}
	if id == "" {
		return fmt.Errorf("the patch has no song or harmony to write the chords to: add one")
	}
	if err := pt.SetText(id, "chords", mergeChords(text, section, chords)); err != nil {
		return err
	}
	if e := pt.TextError(id, "chords"); e != "" {
		return fmt.Errorf("the harmony would not take the chords: %s", e)
	}
	return nil
}

// mergeChords puts chords in the text of a harmony: in the line of a section (added when it has none), or, for no section, in place of the lines that are no section's
func mergeChords(text, section, chords string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if section == "" {
		out := []string{chords}
		for _, l := range lines {
			if sectionLabel.MatchString(l) {
				out = append(out, l)
			}
		}
		return strings.Join(out, "\n")
	}
	done := false
	for i, l := range lines {
		if m := sectionLabel.FindStringSubmatch(l); m != nil && m[1] == section {
			lines[i], done = section+": "+chords, true
			break
		}
	}
	if !done {
		if strings.TrimSpace(strings.Join(lines, "")) == "" {
			lines = nil
		}
		lines = append(lines, section+": "+chords)
	}
	return strings.Join(lines, "\n")
}
