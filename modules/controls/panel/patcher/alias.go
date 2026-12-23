package patcher

import (
	"math"
	"sync/atomic"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/patchbay"
	pk "github.com/almerlucke/psalm/modules/patchbay/kinds"
)

// The patch itself is the patchbay package's (no page, no panel): the types of a patch are named here as they always were.
type (
	// PortType is what goes through a port: sound, notes or modulation
	PortType = patchbay.PortType
	// Event is what a trigger cable carries
	Event = patchbay.Event
	// Text is a setting of text, typed on the module itself
	Text = patchbay.Text
	// Port is a port of a kind of module
	Port = patchbay.Port
	// Kind is a kind of module the patch can have
	Kind = patchbay.Kind
	// Action is a button of a module's window
	Action = patchbay.Action
	// ActionInfo is an action as the page gets it
	ActionInfo = patchbay.ActionInfo
	// Made is a module made: what the patch adds, and what the patcher asks of it. What is of the page (Edit, View, Added) is in its Front, a Page
	Made = patchbay.Made
	// Settings are the settings of a module's editor
	Settings = patchbay.Settings
	// Cable is a cable between two ports
	Cable = patchbay.Cable
	// NodeInfo is a module of the patch: its id, kind, preset and place
	NodeInfo = patchbay.NodeInfo
	// NodeView is a module of the patch as a page draws it
	NodeView = patchbay.NodeView
	// Journal is the log of a patch
	Journal = patchbay.Journal
	// Point is a point of a lane
	Point = patchbay.Point
	// LaneData is a lane
	LaneData = patchbay.LaneData
	// LanesView is what the page draws of the lanes
	LanesView = patchbay.LanesView
	// LaneHead is where the lanes are now
	LaneHead = patchbay.LaneHead
	// SectionView is a section of the song on the ruler of the lanes
	SectionView = patchbay.SectionView
)

const (
	Audio   = patchbay.Audio
	Notes   = patchbay.Notes
	Mod     = patchbay.Mod
	Trigger = patchbay.Trigger
	Value   = patchbay.Value
)

// MaxUpload is the most bytes of a file a page can send to a module
const MaxUpload = patchbay.MaxUpload

// NewJournal returns an empty log
func NewJournal() *Journal { return patchbay.NewJournal() }

// ParseLanes reads lanes typed (see patchbay.ParseLanes)
func ParseLanes(text string) ([]LaneData, error) { return patchbay.ParseLanes(text) }

// FormatLanes writes lanes as ParseLanes reads them
func FormatLanes(lanes []LaneData) string { return patchbay.FormatLanes(lanes) }

// Page is what a kind of module keeps in its Made.Front for the web patcher: what takes a page
type Page struct {
	// Edit makes an editor of its own on its page instead (the DX7's); it returns the settings
	Edit func(page *panel.Panel, name, preset string) Settings
	// View adds a view of its own to the page above the usual settings (the shaper's plots and chain rack): the host reads and sets the module's texts and settings and plays a
	// note on it
	View func(page *panel.Panel, name string, host *ViewHost)
	// Added returns the modules its editor added to the patch (a step sequencer playing the module), asked once, right after Edit
	Added func() []psalm.Modular
}

// pageOf is the page parts of a module made (none: the zero Page); false: its Front is not a Page
func pageOf(m *Made) (Page, bool) {
	switch f := m.Front.(type) {
	case nil:
		return Page{}, true
	case Page:
		return f, true
	case *Page:
		if f != nil {
			return *f, true
		}
		return Page{}, true
	}
	return Page{}, false
}

// the modulation sources, the mixer and the log are the patchbay's (modules/patchbay/kinds): they take no page. The log is not among kinds.Kinds: the patcher lists it with
// its generators
type (
	// LFO is a modulation source: a wave at a rate (or a number of beats of the patch's tempo), its value 0-1
	LFO = pk.LFO
	// Random is a modulation source: a new value 0-1 at a rate
	Random = pk.Random
	// Mixer is the mixer of the patch
	Mixer = pk.Mixer
	// Log is the log module
	Log = pk.Log
)

var (
	// LFOWaves are the waves of an LFO
	LFOWaves = pk.LFOWaves
	// NewLFO makes an LFO at a rate in Hz
	NewLFO = pk.NewLFO
	// NewRandom makes a random source at a rate in Hz
	NewRandom = pk.NewRandom
	// NewMixer makes a mixer of channels
	NewMixer = pk.NewMixer
	// NewLog makes a log module
	NewLog = pk.NewLog
)

// LogHelp is what to know about the log
const LogHelp = pk.LogHelp

// Sources are the kinds of modulation and mixing: an LFO, a random source, a mixer
func Sources() []Kind { return pk.Sources() }

// LogKind is the log module: a value and a trigger in, the same out, and what came in shown
func LogKind() Kind { return pk.LogKind() }

// atomicFloat is a float64 the audio thread writes and anything reads (the same as the one of the sources in patchbay/kinds, which the patcher's automation and sections use)
type atomicFloat struct{ bits atomic.Uint64 }

func (a *atomicFloat) Store(v float64) { a.bits.Store(math.Float64bits(v)) }
func (a *atomicFloat) Load() float64   { return math.Float64frombits(a.bits.Load()) }
