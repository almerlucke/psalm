// Package patcher is a plugin of the panel (modules/controls/panel): a modular patch made on the
// page. Add modules from a palette (any kind given: synths, effects, a keyboard, LFOs, a mixer),
// move them around, and draw cables between their ports:
//
//   - audio, from an output to an input (the sound),
//   - notes, from a keyboard to the synths it plays,
//   - modulation, from an LFO, a random source or the mod wheel to any setting of a module (what
//     it describes of itself, params), over a part of its range.
//
// Double-tap a module for its side panel: its settings (its editor) and its script; click a cable to take
// it away, Delete takes the modules chosen away. Patches are kept by name in a folder: the modules, where they are,
// the cables and every setting. Every change is made between two buffers while it plays.
//
// The patch itself (the modules, the cables, the settings, the patches kept, the changes made while it plays) is the patchbay package's, which knows of no page: this
// package is the page of it, a front end that gives every module a panel of its own, and the kinds that need one. A Patcher is a patchbay.Bay and has all of its methods.
//
//	pt := patcher.New(p, ctl, "Patch", catalog.Kinds(), patcher.Keep("patches"))
//	mix.Channel("patch", pt.Out(), mixer.StripConfig{})
package patcher

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/panel/editor"
	"github.com/almerlucke/psalm/modules/patchbay"
	"github.com/almerlucke/psalm/synths/category"
)

//go:embed patcher.js
var script string

//go:embed patcher.css
var styles string

//go:embed lanes.js
var lanesScript string

//go:embed sectiongrid.js
var gridScript string

//go:embed sectiongrid.css
var gridStyles string

// the window of a module (a double click opens it): its page, styles and script, served under plugins/patcher/; and the help of the kinds (help/<kind>.md, what the ? of a module
// shows)
//
//go:embed module.html module.css module.js help
var moduleFiles embed.FS

// Plugin is the plugin (New uses it)
var Plugin = panel.Plugin{Name: "patcher", JS: lanesScript + "\n" + gridScript + "\n" + script, CSS: styles + "\n" + gridStyles, Files: moduleFiles}

// ViewHost is what a module's view (Made.View) gets to work with. Every function may be called from any goroutine except the audio thread's (a view
// handles its messages off it)
type ViewHost struct {
	// Text is a text of the module (a chain), TextErr why it could not be read ("" it could)
	Text    func(key string) string
	TextErr func(key string) string
	// SetText sets a text; the error is why it could not be read
	SetText func(key, value string) error
	// Values are the settings of the module's editor by key, Apply sets some of them
	Values func() map[string]float64
	Apply  func(values map[string]float64)
	// Play plays a note (a MIDI pitch) of a duration in seconds on the module
	Play func(pitch, seconds float64)
}

// Patcher is a patch made on the page: a patchbay.Bay (the patch itself) and the page of it
type Patcher struct {
	*patchbay.Bay
	*panel.Param
	ctl      *panel.Panel
	tempo    *panel.Param             // the tempo of the patch, in the bar at the top of the page
	recs     map[string]*laneRecorder // the lanes being recorded, by the module they are of
	recEvery time.Duration            // how often a lane being recorded looks at its setting (0: every 25 ms)
	theme    panel.Theme
	dir      string // patches kept here
	presets  string // presets of your own of the modules' editors, a folder for every kind

	wmu      sync.Mutex // what the page shows besides the patch
	pages    map[string]*panel.Panel
	selected string
	note     string
	pasted   []string // the modules the last paste made (the page chooses them)
	pasteN   int      // the pastes so far

	selectedPage atomic.Pointer[panel.Panel]
	work         chan json.RawMessage
}

// Option sets something of the patcher
type Option func(*Patcher)

// Keep keeps patches in a folder (made when it isn't there)
func Keep(dir string) Option { return func(pt *Patcher) { pt.dir = dir } }

// RecordEvery sets how often a lane being recorded looks at the setting it records (25 ms unless said): a test makes it long and calls StepRecording as it runs the patch
func RecordEvery(d time.Duration) Option { return func(pt *Patcher) { pt.recEvery = d } }

// Presets keeps the presets of your own of the modules' editors in a folder, a folder for every
// kind (the same as the editors example's: editors-presets)
func Presets(dir string) Option { return func(pt *Patcher) { pt.presets = dir } }

// Theme gives the modules' pages a theme
func Theme(t panel.Theme) Option { return func(pt *Patcher) { pt.theme = t } }

// kindDesc is a kind as the page sees it
type kindDesc struct {
	Name    string   `json:"name"`
	Group   string   `json:"group"`
	Presets []string `json:"presets"`
	// Categories is the kind of sound of each preset, and Groups the kinds in the order they are listed (none: the presets are one list)
	Categories []string `json:"categories,omitempty"`
	Groups     []string `json:"groups,omitempty"`
	Ins        []Port   `json:"ins"`
	Outs       []Port   `json:"outs"`
}

// New adds a patcher to a panel (with its plugin): the patch, a module's settings (its editor, its
// script) in a side panel when it is chosen; its output Out
func New(p *psalm.Psalm, ctl *panel.Panel, name string, kinds []Kind, opts ...Option) *Patcher {
	ctl.Use(Plugin)
	pt := &Patcher{ctl: ctl, work: make(chan json.RawMessage, 256), theme: panel.Themes["default"], pages: map[string]*panel.Panel{}}
	for _, o := range opts {
		o(pt)
	}
	pt.Bay = patchbay.New(p, kinds, patchbay.Keep(pt.dir), patchbay.WithFront(pt),
		patchbay.Tempo(func() float64 { return pt.tempo.Value() }, func(v float64) { pt.tempo.Set(v) }))
	var d struct {
		Kinds []kindDesc `json:"kinds"`
		Mount string     `json:"mount"` // where the page of the module chosen is served (mount/<it>/)
	}
	d.Mount = name + " module"
	for _, k := range kinds {
		d.Kinds = append(d.Kinds, kindDesc{Name: k.Name, Group: k.Group, Presets: k.Presets, Categories: k.Categories, Groups: categoryGroups(k.Categories), Ins: k.Ins, Outs: k.Outs})
	}
	pt.Param = ctl.Custom("patcher", name, nil, panel.Data(d), panel.NoDefault(),
		panel.Live(pt.state), panel.OnMessage(func(raw json.RawMessage) {
			select {
			case pt.work <- append(json.RawMessage(nil), raw...):
			default: // too much at once: dropped
			}
		}))
	ctl.Mount(d.Mount, selection{pt}).Hide() // the settings of the module chosen: in the side panel
	pt.tempo = ctl.Fader(name+" tempo", 30, 300, panel.Linear, panel.Func(p.Env().SetBPM),
		panel.Label("Tempo"), panel.Unit("bpm"), panel.Step(1), panel.Default(math.Round(p.BPM()))).Top()
	song := SongOf(p.Env())
	ctl.Custom("songbar", name+" song", nil, panel.NoDefault(), panel.Live(func() any { // where the song is, when the patch has one
		if now := song.Now(); now != nil {
			return now
		}
		return struct{}{}
	})).Top()
	go pt.worker()
	return pt
}

// Tempo is the control of the patch's tempo (in the bar at the top of the page; kept with a patch)
func (pt *Patcher) Tempo() *panel.Param { return pt.tempo }

// Attach makes the page of a module (the Bay asks when it has made one): what it takes to edit its settings, or its own editor; the modules the page is made of go in the patch
func (pt *Patcher) Attach(s *patchbay.Slot) (patchbay.Settings, []psalm.Modular, error) {
	made := s.Made
	pg, ok := pageOf(made)
	if !ok {
		return nil, nil, fmt.Errorf("%s: Made.Front is a %T, not a patcher.Page", s.Kind, made.Front)
	}
	if made.Describe == nil && pg.Edit == nil {
		return nil, nil, nil
	}
	l := &later{}
	title := s.Kind
	if s.Preset != "" {
		title += " · " + s.Preset
	}
	page := panel.New(l, title)
	page.SetTheme(pt.theme)
	if pg.View != nil {
		pg.View(page, s.Kind, pt.viewHost(s.ID))
	}
	var settings Settings
	if pg.Edit != nil {
		settings = pg.Edit(page, s.Kind, s.Preset)
	} else {
		ed := editor.Add(page, s.Kind, made.Module, s.Set, panel.NoDefault())
		if len(s.Presets) > 0 {
			if s.Swap() == nil {
				ed.Factory(s.Presets, made.Describe)
				ed.FactoryCategories(s.Categories, categoryGroups(s.Categories))
			} else {
				ed.FactoryApply(s.Presets, made.Describe, s.LoadPreset)
				ed.FactoryCategories(s.Categories, categoryGroups(s.Categories))
			}
		}
		if pt.presets != "" {
			_ = ed.Keep(filepath.Join(pt.presets, s.Kind))
		}
		settings = ed
	}
	add := l.added
	if pg.Added != nil {
		add = append(add, pg.Added()...)
	}
	pt.wmu.Lock()
	pt.pages[s.ID] = page
	pt.wmu.Unlock()
	return settings, add, nil
}

// Detach gives the page of a module that goes (the Bay takes it out of the patch last)
func (pt *Patcher) Detach(id string) []psalm.Modular {
	pt.wmu.Lock()
	defer pt.wmu.Unlock()
	if page := pt.pages[id]; page != nil {
		return []psalm.Modular{page}
	}
	return nil
}

// Removed forgets the page of a module that went, and the choice of it
func (pt *Patcher) Removed(id string) {
	pt.wmu.Lock()
	defer pt.wmu.Unlock()
	delete(pt.pages, id)
	if pt.selected == id {
		pt.selected = ""
		pt.selectedPage.Store(nil)
	}
}

// selection is the mount of the page of the module chosen
type selection struct{ pt *Patcher }

func (s selection) Mounted() *panel.Panel { return s.pt.selectedPage.Load() }

// MountedAs is the page of one module, by its id (mount/<name>@<id>/): the window of a module has its own
func (s selection) MountedAs(id string) *panel.Panel {
	s.pt.wmu.Lock()
	defer s.pt.wmu.Unlock()
	return s.pt.pages[id]
}

// Select chooses the module whose settings the side panel shows (its page, served by the
// patcher's hidden mount; "" none)
func (pt *Patcher) Select(id string) {
	pt.wmu.Lock()
	defer pt.wmu.Unlock()
	_, ok := pt.Node(id) // with the page's lock held: a module that goes is forgotten under it (Removed)
	pt.selected = ""
	pt.selectedPage.Store(nil)
	if ok {
		pt.selected = id
		pt.selectedPage.Store(pt.pages[id])
	}
}

// Paste makes the modules copied again, with the cables between them: every paste a little further down and to the right of where they were copied. It returns their ids
func (pt *Patcher) Paste() ([]string, error) {
	made, err := pt.Bay.Paste()
	if !errors.Is(err, patchbay.ErrNothingCopied) {
		pt.wmu.Lock()
		pt.pasted, pt.pasteN = made, pt.pasteN+1
		pt.wmu.Unlock()
	}
	return made, err
}

// SongClock is the time of the song of the patch as a line for the top of the page (widgets.Readout): "1:23 / 4:00"; "" without a song
func (pt *Patcher) SongClock() string { return SongOf(pt.Psalm().Env()).Clock() }

// worker does what the page asks, in order (off the audio thread: making modules, reading files)
func (pt *Patcher) worker() {
	for raw := range pt.work {
		if err := pt.handle(raw); err != nil {
			pt.wmu.Lock()
			pt.note = err.Error()
			pt.wmu.Unlock()
		}
	}
}

// handle does one thing the page asks
func (pt *Patcher) handle(raw json.RawMessage) error {
	var m struct {
		Add    string                           `json:"add"`
		Preset string                           `json:"preset"`
		Move   string                           `json:"move"`
		Name   *struct{ ID, Value string }      `json:"name"`
		Voice  *struct{ Kind, Name, To string } `json:"voice"`
		Chords *struct {
			Action, Section string
			On              bool
		} `json:"chords"`
		Remove string  `json:"remove"`
		Select *string `json:"select"`
		Cable  *Cable  `json:"connect"`
		Unplug string  `json:"disconnect"`
		Range  *Cable  `json:"range"`
		Text   *struct {
			ID, Key, Value string
		} `json:"text"`
		Action *struct {
			ID, Key string
		} `json:"action"`
		Upload *struct {
			ID, Key, Name string
			Data          []byte // a file the page sent (base64 in the JSON)
		} `json:"upload"`
		Example *struct {
			ID       string
			Texts    map[string]string
			Settings map[string]float64
		} `json:"example"`
		Lanes *struct {
			ID    string     `json:"id"`
			Lanes []LaneData `json:"lanes"`
		} `json:"lanes"`
		ArmLane *struct {
			ID   string `json:"id"`
			Lane int    `json:"lane"`
		} `json:"armLane"`
		Save     *string     `json:"save"`
		Load     *string     `json:"load"`
		Delete   *string     `json:"delete"`
		Clear    bool        `json:"clear"`
		ClearLog bool        `json:"clearLog"`
		Pos      *[2]float64 `json:"pos"`
		Copy     []string    `json:"copy"`
		Paste    bool        `json:"paste"`
		Open     string      `json:"open"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	pt.wmu.Lock()
	pt.note = ""
	pt.wmu.Unlock()
	switch {
	case m.Add != "":
		x, y := 100.0, 100.0
		if m.Pos != nil {
			x, y = m.Pos[0], m.Pos[1]
		}
		_, err := pt.Add(m.Add, m.Preset, x, y)
		return err
	case m.Voice != nil:
		_, err := pt.AddVoice(m.Voice.Kind, m.Voice.Name, m.Voice.To)
		return err
	case m.Chords != nil:
		return pt.Chords(m.Chords.Action, m.Chords.Section, m.Chords.On)
	case m.Name != nil:
		return pt.SetName(m.Name.ID, m.Name.Value)
	case m.Move != "" && m.Pos != nil:
		pt.Move(m.Move, m.Pos[0], m.Pos[1])
	case m.Open != "":
		if n, ok := pt.Node(m.Open); ok && n.Made != nil && n.Made.Open != nil {
			return n.Made.Open()
		}
	case m.Remove != "":
		return pt.Remove(m.Remove)
	case m.Select != nil:
		pt.Select(*m.Select)
	case m.Cable != nil:
		_, err := pt.Connect(*m.Cable)
		return err
	case m.Unplug != "":
		pt.Disconnect(m.Unplug)
	case m.Range != nil:
		return pt.SetRange(m.Range.ID, m.Range.Key, m.Range.Lo, m.Range.Hi)
	case m.Text != nil:
		return pt.SetText(m.Text.ID, m.Text.Key, m.Text.Value)
	case m.Action != nil:
		return pt.Act(m.Action.ID, m.Action.Key)
	case m.Upload != nil:
		return pt.Upload(m.Upload.ID, m.Upload.Key, m.Upload.Name, m.Upload.Data)
	case m.Example != nil:
		return pt.LoadExample(m.Example.ID, m.Example.Texts, m.Example.Settings)
	case m.Lanes != nil:
		return pt.SetLanes(m.Lanes.ID, m.Lanes.Lanes)
	case m.ArmLane != nil:
		return pt.ArmLane(m.ArmLane.ID, m.ArmLane.Lane)
	case m.Save != nil:
		return pt.Save(*m.Save)
	case m.Load != nil:
		return pt.Load(*m.Load)
	case m.Delete != nil:
		return pt.DeletePatch(*m.Delete)
	case m.Clear:
		pt.Clear()
	case m.ClearLog:
		pt.Journal().Clear()
	case len(m.Copy) > 0:
		if n := pt.Copy(m.Copy...); n > 0 {
			pt.wmu.Lock()
			pt.note = fmt.Sprintf("%d copied: Ctrl+V pastes", n)
			pt.wmu.Unlock()
		}
	case m.Paste:
		_, err := pt.Paste()
		return err
	}
	return nil
}

// later is a patch that keeps what is added to it, to add it to the real one between two buffers
type later struct {
	psalm.Patcher
	added []psalm.Modular
}

func (l *later) Add(m psalm.Modular) psalm.Patcher {
	l.added = append(l.added, m)
	return l
}

// nodeState is a module as the page sees it
type nodeState struct {
	ID       string            `json:"id"`
	Kind     string            `json:"kind"`
	Preset   string            `json:"preset,omitempty"`
	Name     string            `json:"name,omitempty"`
	X        float64           `json:"x"`
	Y        float64           `json:"y"`
	Ins      []Port            `json:"ins"`
	Outs     []Port            `json:"outs"`
	Settings []string          `json:"settings,omitempty"` // what a mod cable can move: key, label
	Labels   []string          `json:"labels,omitempty"`
	Texts    []Text            `json:"texts,omitempty"`   // its settings of text, as they are
	Actions  []ActionInfo      `json:"actions,omitempty"` // its buttons
	Errors   map[string]string `json:"errors,omitempty"`  // what was wrong with one typed
	Status   string            `json:"status,omitempty"`
	Log      *string           `json:"log,omitempty"`    // a log for the side panel (nil: it has none)
	Page     bool              `json:"page,omitempty"`   // it has settings to show (its editor)
	Native   bool              `json:"native,omitempty"` // it has a window of its own (a plugin's): a double click opens that
	Lanes    *LanesView        `json:"lanes,omitempty"`  // lanes to draw and edit at the bottom of the patch (an automation module's)
}

// SectionInfo is a section of the song for the page: its name and its bars
type SectionInfo struct {
	Name string `json:"name"`
	Bars int    `json:"bars"`
}

// sectionTexts are the texts that can say something per section ("Chorus: x . x x"), by the kind that has them: the rows of the grid of the sections
var sectionTexts = map[string][]string{"clock": {"pattern"}, "voice": {"pattern", "values"}, "part": {"notes"}, "sequence": {"values"}, "harmony": {"chords"}, "song": {"chords"}}

type state struct {
	Nodes        []nodeState          `json:"nodes"`
	Cables       []*Cable             `json:"cables"`
	Selected     string               `json:"selected"`
	Patches      []string             `json:"patches"`
	Current      string               `json:"current"`
	Keeps        bool                 `json:"keeps"`
	Note         string               `json:"note"`
	Pasted       []string             `json:"pasted,omitempty"` // the modules the last paste made
	PasteN       int                  `json:"pasteN,omitempty"` // the pastes so far: another one, the page chooses them
	Journal      string               `json:"journal"`          // the log of the patch, the newest lines
	Lines        int                  `json:"lines"`            // how many lines it has had
	Lit          []string             `json:"lit"`              // the cables a note went through a moment ago (the page lights them; changes all the time)
	Heads        map[string]*LaneHead `json:"heads,omitempty"`  // where the lanes of the automation modules are
	Sections     []SectionInfo        `json:"sections"`         // the sections of the song, for the grid
	Chords       *ChordsInfo          `json:"chords,omitempty"` // the chord model of the patch, for the grid
	SectionTexts map[string][]string  `json:"sectionTexts"`     // the kinds that have a text per section, and which texts
}

func (pt *Patcher) state() any {
	patches := pt.Patches()
	nodes, cables := pt.View()
	pt.wmu.Lock()
	selected, note, pasted, pasteN := pt.selected, pt.note, pt.pasted, pt.pasteN
	pages := make(map[string]bool, len(pt.pages))
	for id := range pt.pages {
		pages[id] = true
	}
	pt.wmu.Unlock()
	j := pt.Journal()
	st := state{Cables: []*Cable{}, Selected: selected, Patches: patches, Current: pt.Current(), Keeps: pt.Keeps(), Note: note,
		Lit: pt.LitCables(), Pasted: pasted, PasteN: pasteN, Journal: j.Text(), Lines: j.Len(), Sections: []SectionInfo{}, SectionTexts: sectionTexts}
	for _, n := range nodes {
		if cm := ChordModelOf(n.Made.Module); cm != nil {
			st.Chords = &ChordsInfo{Live: cm.State().Live}
			break
		}
	}
	if tr := SongOf(pt.Psalm().Env()).Transport(); tr != nil {
		for _, s := range tr.Form().Sections {
			st.Sections = append(st.Sections, SectionInfo{Name: s.Name, Bars: s.Bars})
		}
	}
	for _, c := range cables {
		cc := c
		st.Cables = append(st.Cables, &cc)
	}
	for _, n := range nodes {
		ns := nodeState{ID: n.ID, Kind: n.Kind, Preset: n.Preset, Name: n.Name, X: n.X, Y: n.Y, Ins: n.Ins, Outs: n.Outs}
		if ns.Ins == nil { // lists, also empty ones, for the page
			ns.Ins = []Port{}
		}
		if ns.Outs == nil {
			ns.Outs = []Port{}
		}
		for _, t := range n.Made.Texts {
			ns.Texts = append(ns.Texts, Text{Key: t.Key, Label: t.Label, Value: n.Texts[t.Key], Lines: t.Lines, Help: t.Help, Hidden: t.Hidden, Uploads: n.Made.Upload != nil && t.Choose != nil})
			if t.Choose != nil {
				ns.Texts[len(ns.Texts)-1].Choices = t.Choose()
			}
		}
		for _, a := range n.Made.Actions {
			ns.Actions = append(ns.Actions, ActionInfo{Key: a.Key, Label: a.Label, Title: a.Title})
		}
		if len(n.Errors) > 0 {
			ns.Errors = n.Errors
		}
		ns.Page = pages[n.ID]
		ns.Native = n.Made.Open != nil
		if n.Made.Status != nil {
			ns.Status = n.Made.Status()
		}
		if n.Made.Log != nil {
			log := n.Made.Log()
			ns.Log = &log
		}
		if n.Made.Lanes != nil {
			ns.Lanes = n.Made.Lanes()
			for _, c := range cables { // where the mod cable of every lane goes
				if c.Type == Mod && c.From == n.ID && c.Out >= 0 && c.Out < len(ns.Lanes.Targets) {
					ns.Lanes.Targets[c.Out] = c.To + " · " + c.Key
				}
			}
			if st.Heads == nil {
				st.Heads = map[string]*LaneHead{}
			}
			st.Heads[n.ID], ns.Lanes.Head = ns.Lanes.Head, nil // where they are changes all the time: apart from the rest
		}
		for _, p := range n.Set.Params {
			label := p.Label
			if label == "" {
				label = p.Key
			}
			ns.Settings = append(ns.Settings, p.Key)
			ns.Labels = append(ns.Labels, p.Group+" · "+label)
		}
		st.Nodes = append(st.Nodes, ns)
	}
	return st
}

// viewHost is what the view of a module works with
func (pt *Patcher) viewHost(id string) *ViewHost {
	return &ViewHost{
		Text:    func(key string) string { return pt.Text(id, key) },
		TextErr: func(key string) string { return pt.TextError(id, key) },
		SetText: func(key, value string) error {
			if err := pt.Bay.SetText(id, key, value); err != nil {
				return err
			}
			if e := pt.TextError(id, key); e != "" {
				return errors.New(e)
			}
			return nil
		},
		Values: func() map[string]float64 {
			if s := pt.SettingsOf(id); s != nil {
				return s.Values()
			}
			return nil
		},
		Apply: func(values map[string]float64) {
			if s := pt.SettingsOf(id); s != nil {
				s.Apply(values)
			}
		},
		Play: func(pitch, seconds float64) {
			_ = pt.Send(id, psalm.Message{"command": "trigger", "duration": seconds, "amplitude": 0.8, "tick": psalm.CtrlTick{},
				"message": psalm.Message{"pitch": pitch, "velocity": 0.8}})
		},
	}
}

// categoryGroups are the kinds of sound of some presets, each once, in the order they are listed in (none for no kinds)
func categoryGroups(cats []string) []string {
	var out []string
	for _, c := range cats {
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b string) int {
		return category.Rank(category.Category(a)) - category.Rank(category.Category(b))
	})

	return out
}
