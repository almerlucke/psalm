// Package patchbay is the patch of a modular synth made of psalm modules, without a page: modules of kinds (synths, effects, sources), cables between their ports (audio,
// notes, modulation, triggers and values), the settings of every module (numbers and texts), saved patches as JSON, and changes made to a patch as it plays (between two
// buffers). Nothing here knows of a panel or a web page: the web patcher (modules/controls/panel/patcher) is a front end on top of it, and a program of another kind
// (a native audio workstation) can be another.
package patchbay

import (
	"math"
	"sync/atomic"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/params"
)

// PortType is what goes through a port: sound, notes or modulation
type PortType string

const (
	Audio   PortType = "audio"
	Notes   PortType = "notes"
	Mod     PortType = "mod"
	Trigger PortType = "trigger" // a moment (an Event), on a value connection
	Value   PortType = "value"   // a number (or a chord: []float64), on a value connection
)

// Event is what a trigger cable carries: the control tick it falls on (its sample offset in the
// buffer), the step of the clock that sent it and how long a step lasts
type Event struct {
	Tick    psalm.CtrlTick
	Step    int64
	Seconds float64
	Vel     float64 // a factor on the velocity a lane or a groove gave this hit (0: none)
}

// Text is a setting of text, typed on the module itself (a pattern, a list of values)
type Text struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
	Lines int    `json:"lines,omitempty"` // more than one: a box of that many lines (a script)
	// Help is what to know to type it, shown above its box: a point a line, `code` in backquotes
	Help string `json:"help,omitempty"`
	// Hidden keeps the box out of the module's window (a view of its own edits the text: the shaper's chain rack); the text is still kept and saved
	Hidden bool `json:"hidden,omitempty"`
	// Choose lists values to pick from (a file picker: the files of a folder), asked when the page is updated; the window shows them in a list above the box, a pick
	// is typed into the box. Choices is what the page gets
	Choose  func() []string `json:"-"`
	Choices []string        `json:"choices,omitempty"`
	// Uploads says the window has a button to send a file from the computer (the module's Upload keeps it)
	Uploads bool `json:"uploads,omitempty"`
}

// Port is a port of a kind of module: its name on the page, what goes through it, its index
// (the module's input or output, for audio; the notes or mod output it is)
type Port struct {
	Name  string   `json:"name"`
	Type  PortType `json:"type"`
	Index int      `json:"-"`
}

// Kind is a kind of module the patch can have
type Kind struct {
	Name    string
	Group   string   // where it is in the palette ("Synths", "Effects", "Sources", "Modulation", "Mix")
	Presets []string // to choose from when it is added (none: it has none)
	// Categories is the kind of sound of each of Presets ("Bass", "Pad", ...: one for each, in the same order; none: the presets are not sorted into kinds)
	Categories []string
	Ins        []Port
	Outs       []Port
	// Make makes one at a preset (off the audio thread)
	Make func(preset string) (*Made, error)
}

// Action is a button of a module's window: Key names it, Title is what it does when the pointer rests on it
type Action struct {
	Key, Label, Title string
	Do                func() error `json:"-"`
}

// ActionInfo is an action as the page gets it
type ActionInfo struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Title string `json:"title"`
}

// Made is a module made: what the patch adds, and what the patcher asks of it
type Made struct {
	Module psalm.Modular // its audio ports are the module's inputs and outputs
	// Sink says the module is to run also when nothing is cabled on from it (a recorder tapping a voice): the patch pulls it through a silent gain into the output
	Sink  bool
	Extra []psalm.Modular // more for the patch (a keyboard's own modules)
	// Describe describes its settings at a preset (nil: it has none to edit or modulate); the
	// presets of the kind are its factory presets in its editor
	Describe func(preset string) params.Set
	// Rebuild makes another module of the kind at a preset (off the audio thread; nil: none): choosing a
	// factory preset in the editor swaps what it made into Module (poly.Swap: the voices of a Poly,
	// the state of the organ and the piano), so Module is what the preset makes and not Module as the
	// settings of the preset move it; a Module that is no poly.Adopter keeps the settings moving
	Rebuild func(preset string) psalm.Modular
	// ValueIn is the module that takes the value and trigger cables into the module, when it isn't
	// Module (a drum machine's sequencer); asked when a cable is drawn
	ValueIn func() psalm.Modular
	// Notes plays the targets of its notes output (a keyboard), on the audio thread
	Notes func(targets []psalm.Receiver)
	// NotesOut is Notes for a module of several notes outputs (a MIDI player's): the targets of the output whose port has the index out, asked for every
	// notes output whenever a cable changes
	NotesOut func(out int, targets []psalm.Receiver)
	// Mod returns what a mod output is now, 0-1 (asked on the audio thread, once a run)
	Mod func(out int) func() float64
	// Close lets go of what it holds when it is taken away (a MIDI device)
	Close func()
	// Ins and Outs are its ports when they aren't its kind's (a mixer of as many channels as its
	// preset says); nil: the kind's
	Ins, Outs []Port
	// Texts are its settings of text, as they start; SetText changes one (off the audio thread: it
	// parses there, the module takes what it made on the audio thread); an error leaves it as it was
	Texts   []Text
	SetText func(key, value string) error
	// TextMessage is SetText for a module that takes its text as a message on the audio thread (a
	// synth's chains): it reads the text off the audio thread and returns the message to send to
	// the module between two buffers; an error leaves the module as it was
	TextMessage func(key, value string) (psalm.Message, error)
	// PresetTexts gives the texts a preset of the kind has (by key), asked when a factory preset is
	// chosen in the editor, so the boxes show the text of the new sound
	PresetTexts func(preset string) map[string]string
	// State is what the module keeps of its sound besides its settings (a plugin's own state), as a text a patch keeps; SetState gives it back (off the audio
	// thread). A module with a state has it before its texts and settings are set: when it has one, the settings kept are not set again (the state is the sound)
	State    func() (string, error)
	SetState func(state string) error
	// Upload keeps a file the page sent for a text (an upload button next to a list to pick from): it returns what the text becomes (the path it kept it at);
	// off the audio thread. nil: it takes none
	Upload func(key, name string, data []byte) (string, error)
	// Bind is called once the module has its editor, with a function that sets the settings of the editor (the knobs and the controls) to values by key, and one that
	// changes the labels of settings by key (the page has them when it asks for the panel next): for a module that changes its own settings, or what they are called
	// (a plugin that loads a preset), and tells the editor
	Bind func(set func(values map[string]float64), relabel func(labels map[string]string))
	// Open shows the module's own window (a plugin's): what a double click opens in place of the settings window, which a double click with Alt held opens. nil: it has none
	Open func() error
	// Late is called on every control tick after every module had its own (a Notes module plays the
	// triggers of the tick there, when the values feeding it are up to date)
	Late func(tick psalm.CtrlTick)
	// Attach is called once, when the module is made, with the log of the patch and the name of the module (its kind and
	// id), for a module that writes to the log (a script's log)
	Attach func(j *Journal, name string)
	// Actions are buttons in the module's window (below its texts): what a click does (off the audio thread); an error is shown on the page
	Actions []Action
	// Status is a line shown on the module (a script's error or what it logged; "" nothing), asked
	// when the page is updated
	Status func() string
	// Log is a log shown in a box of the side panel (a log module's), not on the module; asked when
	// the page is updated
	Log func() string
	// Lanes is what the page draws in its lanes at the bottom of the patch (an automation module's): lanes of points over the bars, edited there (nil: it has none)
	Lanes func() *LanesView
	// Front is what a front end keeps on the module (the web patcher's editor and views: the core never looks inside)
	Front any
}

// Settings are the settings of a module's editor: what a patch saves of it
type Settings interface {
	Values() map[string]float64
	Apply(values map[string]float64)
}

// Cable is a cable between two ports: the output Out of From, the input In of To (for a mod
// cable: the setting Key of To, moved from Lo to Hi of its range, 0-1)
type Cable struct {
	ID   string   `json:"id"`
	Type PortType `json:"type"`
	From string   `json:"from"`
	Out  int      `json:"out"`
	To   string   `json:"to"`
	In   int      `json:"in"`
	Key  string   `json:"key,omitempty"`
	Lo   float64  `json:"lo,omitempty"`
	Hi   float64  `json:"hi,omitempty"`
}

// AtomicFloat is a float64 the audio thread writes and anything reads
type AtomicFloat struct{ bits atomic.Uint64 }

// Store sets the value
func (a *AtomicFloat) Store(v float64) { a.bits.Store(math.Float64bits(v)) }

// Load returns the value
func (a *AtomicFloat) Load() float64 { return math.Float64frombits(a.bits.Load()) }
