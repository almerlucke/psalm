package patcher

import (
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/patchbay"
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
