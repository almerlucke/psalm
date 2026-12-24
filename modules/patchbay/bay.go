package patchbay

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/effects/gain"
	"github.com/almerlucke/psalm/modules/poly"
	"github.com/almerlucke/psalm/params"
)

// Node is a module of the patch: what it is (its kind and preset), what its owner calls it and where it is on the page of the patch. Its json is what a patch
// keeps of it
type Node struct {
	ID     string  `json:"id"`
	Kind   string  `json:"kind"`
	Preset string  `json:"preset,omitempty"`
	Name   string  `json:"name,omitempty"` // what its owner calls it (the grid of the sections and the head show it)
	X      float64 `json:"x"`
	Y      float64 `json:"y"`

	kind     *Kind
	made     *Made
	settings Settings
	swap     *poly.Swap        // a factory preset makes the module again (nil: it moves the settings)
	set      params.Set        // its settings described (for modulation: their ranges)
	texts    map[string]string // its settings of text as they are
	textErr  map[string]string // what was wrong with one typed (it kept the one before)
	all      []psalm.Modular   // every module it put in the patch, taken out with it
}

// Bay is a patch: its modules, the cables between them and the settings of both, made and changed as it plays (between two buffers). Its output is Out. Everything
// may be called from any goroutine, except the audio thread's
type Bay struct {
	p      *psalm.Psalm
	lit    sync.Map // the time a note last went through a notes cable (an *atomic.Int64), by the id of the cable
	clip   *File    // the modules copied (Copy), to paste
	pastes int      // how often they were pasted: every paste a little further
	kinds  []Kind
	out    *gain.Gain // the output: what the patch plays
	sinks  *gain.Gain // silent, into out: it pulls the modules that are only a tap (Made.Sink)
	front  Front

	bpm    func() float64 // the tempo of the patch, kept with it
	setBPM func(float64)

	mu      sync.Mutex // the patch as a front end sees it (the audio thread has its own copies)
	nodes   []*Node
	cables  []*Cable
	next    int
	dir     string // patches kept here
	current string // the patch loaded or saved last

	mods    atomic.Pointer[[]*modConn] // read on the audio thread
	late    *lateStep                  // kept last in the patch
	journal *Journal                   // the log of the patch
}

// Option sets something of the bay
type Option func(*Bay)

// Keep keeps patches in a folder (made when it isn't there)
func Keep(dir string) Option { return func(b *Bay) { b.dir = dir } }

// WithFront gives the bay a front end: it is asked for what a module needs on a page when one is made
func WithFront(f Front) Option { return func(b *Bay) { b.front = f } }

// Tempo says where the tempo of the patch is kept (a patch keeps it): get reads it, set changes it. Without it the tempo of the engine is
func Tempo(get func() float64, set func(float64)) Option {
	return func(b *Bay) { b.bpm, b.setBPM = get, set }
}

// Front is what a front end (a web page) gives the bay: what a module has on a page. All of it is optional
type Front interface {
	// Attach is called off the audio thread when a module has been made, before it is in the patch: it makes the page of the module and returns its settings (nil:
	// the bay keeps them itself) and the modules to add to the patch with it (the page)
	Attach(s *Slot) (Settings, []psalm.Modular, error)
	// Every method of a front end must be quick and must not wait for the patch (Detach runs on the audio thread, between two buffers).
	//
	// Detach is called, between two buffers, when a module is taken out of the patch: it returns the modules of the page, which are taken out last
	Detach(id string) []psalm.Modular
	// Removed is called, off the audio thread, once a module is gone
	Removed(id string)
}

// Slot is a module as a front end sees it while it is made
type Slot struct {
	ID         string
	Kind       string
	Preset     string
	Presets    []string // of its kind
	Categories []string // the kind of sound of each of Presets (none: not sorted)
	Made       *Made
	Set        params.Set // its settings described (empty: none)

	bay *Bay
	n   *Node
}

// Swap returns what makes the module again at a factory preset of its kind (nil: it can't be: its settings move instead); a front end asks once, when it makes the page
func (s *Slot) Swap() *poly.Swap {
	if s.n.swap == nil && s.Made.Rebuild != nil {
		s.n.swap = s.bay.newSwap(s.Made)
	}
	if s.n.swap == nil || !s.n.swap.Can() {
		return nil
	}
	return s.n.swap
}

// LoadPreset makes the module at a factory preset of its kind (off the audio thread, swapped in between two buffers), and keeps what a patch needs of it: the preset it is
// made at and the texts of the preset. A front end calls it when a preset is chosen, after it has moved its own settings to the preset's
func (s *Slot) LoadPreset(name string) { s.bay.loadPreset(s.n, name) }

// newSwap makes the swap of a module: the module made again at a preset
func (b *Bay) newSwap(made *Made) *poly.Swap {
	return poly.NewSwap(b.p.Do, made.Module, func(name string) psalm.Modular {
		var m psalm.Modular
		b.p.Within(func() { m = made.Rebuild(name) })
		return m
	})
}

// keepPreset keeps what a patch needs of a module at a factory preset: the preset it is made at, and the texts of the preset
func (b *Bay) keepPreset(n *Node, name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n.Preset = name // what the module is made at, for a patch kept
	if n.made.PresetTexts != nil {
		for key, text := range n.made.PresetTexts(name) {
			n.texts[key] = text
			delete(n.textErr, key)
		}
	}
}

// loadPreset swaps in the module made at a factory preset
func (b *Bay) loadPreset(n *Node, name string) {
	b.keepPreset(n, name)
	b.mu.Lock()
	sw := n.swap
	b.mu.Unlock()
	if sw != nil {
		sw.Load(name)
	}
}

// bays are the patches by the environment of their psalm, for a module to find the patch it is in (to write into another of its modules)
var bays sync.Map // *psalm.Env -> *Bay

// Of returns the patch a module is in, by its environment; false when it is in none. A psalm has one patch: a second bay on it takes the place of the first, and the entry lives as long as the process
func Of(env *psalm.Env) (*Bay, bool) {
	v, ok := bays.Load(env)
	if !ok {
		return nil, false
	}
	return v.(*Bay), true
}

// New makes a patch of the kinds, in the patch of p: its output Out is what it plays
func New(p *psalm.Psalm, kinds []Kind, opts ...Option) *Bay {
	b := &Bay{p: p, kinds: kinds, out: gain.New(0), journal: NewJournal(), bpm: p.BPM, setBPM: p.Env().SetBPM}
	for _, o := range opts {
		o(b)
	}
	bays.Store(p.Env(), b)
	b.out.AddTo(p)
	b.sinks = gain.New(-120)
	b.sinks.AddTo(p)
	b.sinks.Connect(0, b.out, 0)
	empty := []*modConn{}
	b.mods.Store(&empty)
	(&engine{Module: psalm.NewControl(), b: b}).init().AddTo(p)
	b.late = &lateStep{Module: psalm.NewControl()}
	b.late.SetSelf(b.late)
	b.late.AddTo(p)
	if b.dir != "" {
		_ = os.MkdirAll(b.dir, 0o755)
	}
	// the output, always there
	b.nodes = append(b.nodes, &Node{ID: "out", Kind: "output", X: 900, Y: 220,
		kind: &Kind{Name: "output", Ins: []Port{{Name: "in", Type: Audio}}}, made: &Made{Module: b.out}})
	return b
}

// Out is what the patch plays: connect it to a mixer, or the output of the engine
func (b *Bay) Out() psalm.Modular { return b.out }

// Kinds are the kinds of module the patch can have
func (b *Bay) Kinds() []Kind { return b.kinds }

// Psalm is the patch's engine
func (b *Bay) Psalm() *psalm.Psalm { return b.p }

// build makes a module of a kind and what a front end gives it (off the audio thread), not in the patch yet
func (b *Bay) build(id, kindName, preset string) (*Node, []psalm.Modular, error) {
	k := b.kind(kindName)
	if k == nil {
		return nil, nil, fmt.Errorf("no kind of module %q", kindName)
	}
	if preset == "" && len(k.Presets) > 0 {
		preset = k.Presets[0]
	}
	var made *Made
	var err error
	b.p.Within(func() { made, err = k.Make(preset) }) // made in the patch's environment: its tempo, its song
	if err != nil {
		return nil, nil, err
	}
	n := &Node{ID: id, Kind: kindName, Preset: preset, kind: k, made: made, texts: map[string]string{}, textErr: map[string]string{}}
	for _, t := range made.Texts {
		n.texts[t.Key] = t.Value
	}
	if made.Attach != nil {
		made.Attach(b.journal, kindName+" "+id)
	}
	add := append([]psalm.Modular{made.Module}, made.Extra...)
	if made.Describe != nil {
		n.set = made.Describe(preset) // what a mod cable can move
	}
	if b.front != nil {
		settings, extra, err := b.front.Attach(&Slot{ID: id, Kind: kindName, Preset: preset, Presets: k.Presets, Categories: k.Categories, Made: made, Set: n.set, bay: b, n: n})
		if err != nil {
			return nil, nil, err
		}
		n.settings = settings
		add = append(add, extra...)
	}
	if n.settings == nil && made.Describe != nil && b.front == nil { // no page: the bay keeps the settings
		n.settings = newValues(made.Module, n.set, b.p.Do)
		if len(k.Presets) > 0 && made.Rebuild != nil {
			n.swap = b.newSwap(made)
		}
	}
	if made.Bind != nil && n.settings != nil {
		settings := n.settings
		made.Bind(func(values map[string]float64) {
			if sh, ok := settings.(interface{ Show(map[string]float64) }); ok {
				sh.Show(values) // the module has them: the knobs follow, nothing is sent back
			} else {
				settings.Apply(values)
			}
		}, func(labels map[string]string) {
			if r, ok := settings.(interface{ Relabel(map[string]string) }); ok {
				r.Relabel(labels)
			}
		})
	}
	n.all = add
	return n, add, nil
}

// SetPreset makes a module the bay keeps the settings of at a factory preset of its kind: its settings go to the preset's (a module made again at the preset, when it can be,
// else the settings of the preset sent to it)
func (b *Bay) SetPreset(id, preset string) error {
	b.mu.Lock()
	n := b.node(id)
	b.mu.Unlock()
	if n == nil {
		return errors.New("no such module")
	}
	vs, ok := n.settings.(*valueSettings)
	if !ok || n.made.Describe == nil || !slices.Contains(n.kind.Presets, preset) {
		return fmt.Errorf("no preset %q", preset)
	}
	set := n.made.Describe(preset)
	if n.swap != nil && n.swap.Can() {
		vs.place(set)
		b.loadPreset(n, preset)
		return nil
	}
	b.keepPreset(n, preset)
	vs.load(set)
	return nil
}

// Send sends a message to the module of a node, between two buffers (a note on a synth, a value into a source)
func (b *Bay) Send(id string, msg psalm.Message) error {
	b.mu.Lock()
	n := b.node(id)
	b.mu.Unlock()
	if n == nil {
		return errors.New("no such module")
	}
	b.do(func() { n.made.Module.Receive(msg, 0) })
	return nil
}

// NodeView is a module of the patch as a front end draws it: a copy
type NodeView struct {
	ID, Kind, Preset, Name string
	X, Y                   float64
	Ins, Outs              []Port // the inputs with a mod input when it has settings to modulate
	Made                   *Made
	Settings               Settings
	Set                    params.Set        // its settings described
	Texts                  map[string]string // its settings of text, as they are
	Errors                 map[string]string // what was wrong with one typed
}

func (n *Node) view() NodeView {
	ins, outs := n.ins(), n.outPorts()
	return NodeView{ID: n.ID, Kind: n.Kind, Preset: n.Preset, Name: n.Name, X: n.X, Y: n.Y, Ins: ins, Outs: slices.Clone(outs), Made: n.made, Settings: n.settings, Set: n.set,
		Texts: maps.Clone(n.texts), Errors: maps.Clone(n.textErr)}
}

// View returns the modules of the patch (the output first) and its cables, as they are now
func (b *Bay) View() ([]NodeView, []Cable) {
	b.mu.Lock()
	defer b.mu.Unlock()
	nodes := make([]NodeView, 0, len(b.nodes))
	for _, n := range b.nodes {
		nodes = append(nodes, n.view())
	}
	cables := make([]Cable, 0, len(b.cables))
	for _, c := range b.cables {
		cables = append(cables, *c)
	}
	return nodes, cables
}

// Node returns a module of the patch by its id
func (b *Bay) Node(id string) (NodeView, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n := b.node(id); n != nil {
		return n.view(), true
	}
	return NodeView{}, false
}

// Current is the name of the patch loaded or saved last
func (b *Bay) Current() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.current
}

// Keeps says whether patches are kept in a folder
func (b *Bay) Keeps() bool { return b.dir != "" }

// modConn is a mod cable on the audio thread
type modConn struct {
	value  func() float64
	target psalm.Modular
	key    string
	at     func(v float64) float64 // the setting at a value 0-1
	last   float64
}

// kind returns a kind by name
func (b *Bay) kind(name string) *Kind {
	for i := range b.kinds {
		if b.kinds[i].Name == name {
			return &b.kinds[i]
		}
	}
	return nil
}

// Add adds a module of a kind at a preset (the kind's first without), at a place on the patch; it
// returns its id. From any goroutine
func (b *Bay) Add(kindName, preset string, x, y float64) (string, error) {
	b.mu.Lock()
	b.next++
	id := "m" + strconv.Itoa(b.next)
	b.mu.Unlock()
	n, add, err := b.build(id, kindName, preset)
	if err != nil {
		return "", err
	}
	n.X, n.Y = x, y
	b.do(func() {
		for _, m := range add {
			b.p.Add(m)
		}
		b.p.Remove(b.late) // the late step last again
		b.p.Add(b.late)
		if n.made.Late != nil {
			b.late.add(n.ID, n.made.Late)
		}
		if n.made.Sink {
			n.made.Module.Connect(0, b.sinks, 0)
		}
	})
	b.mu.Lock()
	b.nodes = append(b.nodes, n)
	b.mu.Unlock()
	return id, nil
}

// do makes a change to the patch between two buffers, and waits for it
func (b *Bay) do(f func()) {
	done := make(chan struct{})
	b.p.Do(func() { f(); close(done) })
	<-done
}

// node returns a module by id (with the lock held)
func (b *Bay) node(id string) *Node {
	for _, n := range b.nodes {
		if n.ID == id {
			return n
		}
	}
	return nil
}

// Move moves a module on the page
func (b *Bay) Move(id string, x, y float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n := b.node(id); n != nil {
		n.X, n.Y = x, y
	}
}

// SetName gives a module a name of its own ("" takes it away): the head of the module and the grid of the sections show it, a patch kept has it
func (b *Bay) SetName(id, name string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := b.node(id)
	if n == nil {
		return errors.New("no such module")
	}
	n.Name = strings.TrimSpace(name)
	return nil
}

// Remove takes a module and its cables away (the output stays). From any goroutine
func (b *Bay) Remove(id string) error {
	if id == "out" {
		return errors.New("the output stays")
	}
	b.mu.Lock()
	n := b.node(id)
	var cables []string
	for _, c := range b.cables {
		if c.From == id || c.To == id {
			cables = append(cables, c.ID)
		}
	}
	b.mu.Unlock()
	if n == nil {
		return nil
	}
	for _, c := range cables {
		b.Disconnect(c)
	}
	b.do(func() {
		b.late.remove(n.ID)
		if n.made.Sink {
			n.made.Module.Disconnect(0, b.sinks, 0)
		}
		var last []psalm.Modular
		if b.front != nil {
			last = b.front.Detach(n.ID) // the page is taken out last, once
		}
		for _, m := range n.all {
			if !slices.Contains(last, m) {
				b.p.Remove(m)
			}
		}
		for _, m := range last {
			b.p.Remove(m)
		}
	})
	if n.made.Close != nil {
		n.made.Close()
	}
	b.mu.Lock()
	b.nodes = slices.DeleteFunc(b.nodes, func(o *Node) bool { return o == n })
	b.mu.Unlock()
	if b.front != nil {
		b.front.Removed(id)
	}
	return nil
}

// inPorts and outPorts are the ports of a module: its own, else its kind's
func (n *Node) inPorts() []Port {
	if n.made != nil && n.made.Ins != nil {
		return n.made.Ins
	}
	return n.kind.Ins
}

func (n *Node) outPorts() []Port {
	if n.made != nil && n.made.Outs != nil {
		return n.made.Outs
	}
	return n.kind.Outs
}

// ports returns the inputs of a module as the page sees them: its kind's, and a mod input when it
// has settings to modulate
func (n *Node) ins() []Port {
	ins := slices.Clone(n.inPorts())
	if len(n.set.Params) > 0 {
		ins = append(ins, Port{Name: "mod", Type: Mod, Index: -1})
	}
	return ins
}

// Connect draws a cable (its id given back); an audio or notes cable joins ports of the same type,
// a mod cable an output of a modulation source to a setting (Key) of a module. From any goroutine
func (b *Bay) Connect(c Cable) (string, error) {
	b.mu.Lock()
	from, to := b.node(c.From), b.node(c.To)
	if from == nil || to == nil {
		b.mu.Unlock()
		return "", errors.New("no such module")
	}
	if c.Out < 0 || c.Out >= len(from.outPorts()) {
		b.mu.Unlock()
		return "", errors.New("no such output")
	}
	out := from.outPorts()[c.Out]
	ins := to.ins()
	if c.In < 0 || c.In >= len(ins) {
		b.mu.Unlock()
		return "", errors.New("no such input")
	}
	in := ins[c.In]
	if out.Type != in.Type {
		b.mu.Unlock()
		return "", fmt.Errorf("%s doesn't go into %s", out.Type, in.Type)
	}
	if from == to && out.Type != Mod {
		b.mu.Unlock()
		return "", errors.New("a module can't play into itself")
	}
	for _, o := range b.cables {
		if o.From == c.From && o.Out == c.Out && o.To == c.To && o.In == c.In && o.Key == c.Key && out.Type != Mod {
			b.mu.Unlock()
			return o.ID, nil // there already
		}
	}
	c.Type = out.Type
	if c.Type == Mod {
		p, ok := to.set.Find(c.Key)
		if c.Key == "" || !ok {
			// the first setting by default (the page asks which)
			if len(to.set.Params) == 0 {
				b.mu.Unlock()
				return "", errors.New("nothing to modulate")
			}
			p = to.set.Params[0]
			c.Key = p.Key
		}
		if c.Lo == 0 && c.Hi == 0 {
			c.Lo, c.Hi = 0, 1
		}
	}
	b.next++
	c.ID = "c" + strconv.Itoa(b.next)
	cc := c
	b.cables = append(b.cables, &cc)
	b.mu.Unlock()
	b.wire(&cc, true)
	return cc.ID, nil
}

// wire makes or takes away what a cable does in the patch
func (b *Bay) wire(c *Cable, on bool) {
	b.mu.Lock()
	from, to := b.node(c.From), b.node(c.To)
	b.mu.Unlock()
	if from == nil || to == nil {
		return
	}
	switch c.Type {
	case Audio:
		outIdx, inIdx := from.outPorts()[c.Out].Index, to.inPorts()[c.In].Index
		b.do(func() {
			if on {
				from.made.Module.Connect(outIdx, to.made.Module, inIdx)
			} else {
				from.made.Module.Disconnect(outIdx, to.made.Module, inIdx)
			}
		})
	case Notes:
		b.renote(from)
	case Trigger, Value:
		outIdx, inIdx := from.outPorts()[c.Out].Index, to.inPorts()[c.In].Index
		target := to.made.Module
		if to.made.ValueIn != nil {
			target = to.made.ValueIn()
		}
		b.do(func() {
			if on {
				from.made.Module.ValueConnect(outIdx, target, inIdx)
			} else {
				from.made.Module.ValueDisconnect(outIdx, target, inIdx)
			}
		})
	case Mod:
		b.remod()
	}
}

// litFor is how long a cable stays lit after a note went through it
const litFor = 300 * time.Millisecond

// tap is what a notes cable delivers to: the receiver, noting the time a note started through it (the page lights the cable)
type tap struct {
	psalm.Receiver
	at *atomic.Int64
}

func (t tap) ReceiveMessage(m psalm.Message) {
	if m["command"] == "trigger" {
		if _, off := m["noteOff"]; !off {
			t.at.Store(time.Now().UnixNano())
		}
	}
	t.Receiver.ReceiveMessage(m)
}

// tapFor wraps the module a notes cable goes to (the patcher's lock held)
func (b *Bay) tapFor(c *Cable, r psalm.Receiver) psalm.Receiver {
	at, _ := b.lit.LoadOrStore(c.ID, new(atomic.Int64))
	return tap{r, at.(*atomic.Int64)}
}

// LitCables returns the cables a note went through a moment ago
func (b *Bay) LitCables() []string {
	lit := []string{}
	now := time.Now().UnixNano()
	b.lit.Range(func(k, v any) bool {
		if now-v.(*atomic.Int64).Load() < int64(litFor) {
			lit = append(lit, k.(string))
		}
		return true
	})
	return lit
}

// renote gives a notes source the synths its cables go to
func (b *Bay) renote(from *Node) {
	if from.made.NotesOut != nil {
		b.mu.Lock()
		groups := map[int][]psalm.Receiver{}
		for _, c := range b.cables {
			if c.Type == Notes && c.From == from.ID {
				if to := b.node(c.To); to != nil && c.Out >= 0 && c.Out < len(from.outPorts()) {
					idx := from.outPorts()[c.Out].Index
					groups[idx] = append(groups[idx], b.tapFor(c, to.made.Module))
				}
			}
		}
		var outs []int
		for _, p := range from.outPorts() {
			if p.Type == Notes {
				outs = append(outs, p.Index)
			}
		}
		b.mu.Unlock()
		b.do(func() {
			for _, o := range outs {
				from.made.NotesOut(o, groups[o])
			}
		})
		return
	}
	if from.made.Notes == nil {
		return
	}
	b.mu.Lock()
	var targets []psalm.Receiver
	for _, c := range b.cables {
		if c.Type == Notes && c.From == from.ID {
			if to := b.node(c.To); to != nil {
				targets = append(targets, b.tapFor(c, to.made.Module))
			}
		}
	}
	b.mu.Unlock()
	b.do(func() { from.made.Notes(targets) })
}

// remod gives the audio thread the mod cables as they are
func (b *Bay) remod() {
	b.mu.Lock()
	var conns []*modConn
	for _, c := range b.cables {
		if c.Type != Mod {
			continue
		}
		from, to := b.node(c.From), b.node(c.To)
		if from == nil || to == nil || from.made.Mod == nil {
			continue
		}
		p, ok := to.set.Find(c.Key)
		if !ok {
			continue
		}
		lo, hi := c.Lo, c.Hi
		at := func(v float64) float64 {
			x := lo + (hi-lo)*max(0, min(v, 1)) // along the travel
			if p.Exp && p.Min > 0 {
				return p.Clamp(p.Min * math.Pow(p.Max/p.Min, x))
			}
			return p.Clamp(p.Min + (p.Max-p.Min)*x)
		}
		conns = append(conns, &modConn{value: from.made.Mod(from.outPorts()[c.Out].Index), target: to.made.Module, key: c.Key, at: at, last: math.NaN()})
	}
	b.mu.Unlock()
	b.mods.Store(&conns)
}

// Disconnect takes a cable away. From any goroutine
func (b *Bay) Disconnect(id string) {
	b.mu.Lock()
	var c *Cable
	for _, o := range b.cables {
		if o.ID == id {
			c = o
		}
	}
	if c == nil {
		b.mu.Unlock()
		return
	}
	b.cables = slices.DeleteFunc(b.cables, func(o *Cable) bool { return o == c })
	b.mu.Unlock()
	b.wire(c, false)
}

// SetRange sets the setting a mod cable moves and the part of its range (0-1, low to high)
func (b *Bay) SetRange(id, key string, lo, hi float64) error {
	b.mu.Lock()
	var c *Cable
	for _, o := range b.cables {
		if o.ID == id && o.Type == Mod {
			c = o
		}
	}
	if c == nil {
		b.mu.Unlock()
		return errors.New("no such mod cable")
	}
	if to := b.node(c.To); to != nil && key != "" {
		if _, ok := to.set.Find(key); !ok {
			b.mu.Unlock()
			return fmt.Errorf("no setting %q", key)
		}
		c.Key = key
	}
	c.Lo, c.Hi = max(0, min(lo, 1)), max(0, min(hi, 1))
	b.mu.Unlock()
	b.remod()
	return nil
}

// Act does what a button of a module's window does
func (b *Bay) Act(id, key string) error {
	b.mu.Lock()
	n := b.node(id)
	b.mu.Unlock()
	if n == nil {
		return errors.New("no such module")
	}
	for _, a := range n.made.Actions {
		if a.Key == key && a.Do != nil {
			return a.Do()
		}
	}
	return errors.New("no such button")
}

// MaxUpload is the most bytes of a file a page can send to a module
const MaxUpload = 8 << 20

// Upload gives a module a file the page sent (a file picker's): the module keeps it and says what to put in the text it was for, which is set
func (b *Bay) Upload(id, key, name string, data []byte) error {
	b.mu.Lock()
	n := b.node(id)
	b.mu.Unlock()
	if n == nil || n.made.Upload == nil {
		return errors.New("this module takes no files")
	}
	if len(data) == 0 || len(data) > MaxUpload {
		return fmt.Errorf("a file of 1 byte to %d MB", MaxUpload>>20)
	}
	value, err := n.made.Upload(key, name, data)
	if err != nil {
		b.mu.Lock()
		n.textErr[key] = err.Error()
		b.mu.Unlock()
		return err
	}
	return b.SetText(id, key, value)
}

// SetText changes a setting of text of a module (a pattern, a list of values); what can't be read
// is kept to show on the module, the module going on with the one before
func (b *Bay) SetText(id, key, value string) error {
	b.mu.Lock()
	n := b.node(id)
	b.mu.Unlock()
	if n == nil || (n.made.SetText == nil && n.made.TextMessage == nil) {
		return errors.New("no such setting")
	}
	var err error
	if n.made.TextMessage != nil {
		var msg psalm.Message
		if msg, err = n.made.TextMessage(key, value); err == nil {
			b.do(func() { n.made.Module.Receive(msg, 0) })
		}
	} else {
		err = n.made.SetText(key, value)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	n.texts[key] = value
	if err != nil {
		n.textErr[key] = err.Error()
	} else {
		delete(n.textErr, key)
	}
	return nil
}

// LoadExample loads an example of the help into a module: its texts (by key) and its settings (by key); a text or a setting the module does not have is an error and nothing is
// loaded
func (b *Bay) LoadExample(id string, texts map[string]string, settings map[string]float64) error {
	b.mu.Lock()
	n := b.node(id)
	b.mu.Unlock()
	if n == nil {
		return errors.New("no such module")
	}
	if len(settings) > 0 {
		s := b.SettingsOf(id)
		if s == nil {
			return errors.New("this module has no settings")
		}
		have := s.Values()
		for k := range settings {
			if _, ok := have[k]; !ok {
				return fmt.Errorf("no setting %q", k)
			}
		}
	}
	for k := range texts {
		if !slices.ContainsFunc(n.made.Texts, func(t Text) bool { return t.Key == k }) {
			return fmt.Errorf("no text %q", k)
		}
	}
	if len(settings) > 0 {
		b.SettingsOf(id).Apply(settings)
	}
	for k, v := range texts {
		if err := b.SetText(id, k, v); err != nil {
			return err
		}
	}
	return nil
}

// SetLanes sets the lanes of an automation module as drawn on the page: they are kept as the text of its lanes, which is what a patch saves
func (b *Bay) SetLanes(id string, lanes []LaneData) error {
	b.mu.Lock()
	n := b.node(id)
	b.mu.Unlock()
	if n == nil || n.made.Lanes == nil {
		return errors.New("no lanes in that module")
	}
	for i := range lanes {
		if len(lanes[i].Points) > 2048 {
			lanes[i].Points = lanes[i].Points[:2048]
		}
	}
	return b.SetText(id, "lanes", FormatLanes(lanes))
}

// Texts returns the settings of text of a module, as they are
func (b *Bay) Texts(id string) []Text {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := b.node(id)
	if n == nil {
		return nil
	}
	var ts []Text
	for _, t := range n.made.Texts {
		ts = append(ts, Text{Key: t.Key, Label: t.Label, Value: n.texts[t.Key], Lines: t.Lines})
	}
	return ts
}

// TextError returns what was wrong with the text last typed into a setting ("" nothing)
func (b *Bay) TextError(id, key string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n := b.node(id); n != nil {
		return n.textErr[key]
	}
	return ""
}

// Status returns what a module says of itself (a script: its error, what it logged; "" nothing)
func (b *Bay) Status(id string) string {
	b.mu.Lock()
	n := b.node(id)
	b.mu.Unlock()
	if n == nil {
		return ""
	}
	if n.made.Log != nil {
		return n.made.Log()
	}
	if n.made.Status == nil {
		return ""
	}
	return n.made.Status()
}

// Journal is the log of the patch: what the modules write to it (a script's log), a line each, from the bar at the top of the page
func (b *Bay) Journal() *Journal { return b.journal }

// Clear takes every module away (the output stays)
func (b *Bay) Clear() {
	b.mu.Lock()
	var ids []string
	for _, n := range b.nodes {
		if n.ID != "out" {
			ids = append(ids, n.ID)
		}
	}
	b.mu.Unlock()
	for _, id := range ids {
		_ = b.Remove(id)
	}
}

// patchName is what a patch may be called
var patchName = regexp.MustCompile(`^[\pL\pN _.-]{1,64}$`)

// File is a patch on disk
type File struct {
	Nodes  []FileNode `json:"nodes"`
	Cables []*Cable   `json:"cables"`
	BPM    float64    `json:"bpm,omitempty"` // the tempo
}

// FileNode is a module of a patch on disk: what it is and where, and its settings, texts and state
type FileNode struct {
	Node
	Settings map[string]float64 `json:"settings,omitempty"`
	Texts    map[string]string  `json:"texts,omitempty"`
	State    string             `json:"state,omitempty"`
}

func (b *Bay) file(name string) (string, error) {
	name = strings.TrimSpace(name)
	if b.dir == "" {
		return "", errors.New("no folder for patches")
	}
	if !patchName.MatchString(name) || strings.HasPrefix(name, ".") {
		return "", fmt.Errorf("%q can't be the name of a patch: use letters, digits, spaces, - _ and .", name)
	}
	return filepath.Join(b.dir, name+".json"), nil
}

// Patches returns the names of the patches kept, sorted
func (b *Bay) Patches() []string {
	if b.dir == "" {
		return nil
	}
	entries, err := os.ReadDir(b.dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if n, ok := strings.CutSuffix(e.Name(), ".json"); ok && !e.IsDir() {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return names
}

// snapshot is the patch as it is kept: the modules (all, or those keep has) with their settings
// and texts, the cables between them. With the lock held
func (b *Bay) snapshot(keep map[string]bool) File {
	var f File
	for _, n := range b.nodes {
		if keep != nil && !keep[n.ID] {
			continue
		}
		e := FileNode{Node: *n}
		if n.settings != nil {
			e.Settings = n.settings.Values()
		}
		if n.made != nil && n.made.State != nil {
			if st, err := n.made.State(); err == nil {
				e.State = st
			}
		}
		if len(n.texts) > 0 {
			e.Texts = maps.Clone(n.texts)
		}
		f.Nodes = append(f.Nodes, e)
	}
	for _, c := range b.cables {
		if keep == nil || keep[c.From] && keep[c.To] {
			cc := *c
			f.Cables = append(f.Cables, &cc)
		}
	}
	return f
}

// place makes the modules of a patch kept, moved by dx, dy (the output there is moved to its place
// when out), and the cables between them: the ids in f, the ids now; what went wrong
func (b *Bay) place(f File, dx, dy float64, out bool) (map[string]string, []string) {
	ids := map[string]string{"out": "out"}
	var failed []string
	for _, n := range f.Nodes {
		if n.ID == "out" {
			if out {
				b.Move("out", n.X, n.Y)
			}
			continue
		}
		id, err := b.Add(n.Kind, n.Preset, n.X+dx, n.Y+dy)
		if err != nil {
			failed = append(failed, n.Kind+": "+err.Error())
			continue
		}
		ids[n.ID] = id
		if n.Name != "" {
			_ = b.SetName(id, n.Name)
		}
		hasState := false
		if n.State != "" {
			b.mu.Lock()
			made := b.node(id)
			b.mu.Unlock()
			if made != nil && made.made != nil && made.made.SetState != nil {
				if err := made.made.SetState(n.State); err != nil {
					failed = append(failed, n.Kind+": "+err.Error())
				} else {
					hasState = true // the sound is the state's: the settings kept are those of the knobs of that time
				}
			}
		}
		for key, value := range n.Texts {
			_ = b.SetText(id, key, value)
		}
		if len(n.Settings) > 0 && !hasState {
			b.mu.Lock()
			made := b.node(id)
			b.mu.Unlock()
			if made != nil && made.settings != nil {
				made.settings.Apply(n.Settings)
			}
		}
	}
	for _, c := range f.Cables {
		from, ok1 := ids[c.From]
		to, ok2 := ids[c.To]
		if !ok1 || !ok2 {
			continue
		}
		cc := *c
		cc.ID, cc.From, cc.To = "", from, to
		if _, err := b.Connect(cc); err != nil {
			failed = append(failed, err.Error())
		}
	}
	return ids, failed
}

// Copy keeps modules to paste (Paste): their kind, preset, settings and texts, the cables between
// them; the output can't be copied. It returns how many it keeps (from any goroutine)
func (b *Bay) Copy(ids ...string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	keep := map[string]bool{}
	for _, id := range ids {
		if id != "out" && b.node(id) != nil {
			keep[id] = true
		}
	}
	if len(keep) == 0 {
		return 0
	}
	f := b.snapshot(keep)
	b.clip, b.pastes = &f, 0
	return len(keep)
}

// Paste makes the modules copied again, with the cables between them: every paste a little further
// down and to the right of where they were copied. It returns their ids (from any goroutine)
func (b *Bay) Paste() ([]string, error) {
	b.mu.Lock()
	clip := b.clip
	b.pastes++
	d := 30 * float64(b.pastes)
	b.mu.Unlock()
	if clip == nil {
		return nil, ErrNothingCopied
	}
	ids, failed := b.place(*clip, d, d, false)
	var made []string
	for _, n := range clip.Nodes {
		if id, ok := ids[n.ID]; ok && id != "out" {
			made = append(made, id)
		}
	}
	if len(failed) > 0 {
		return made, errors.New("pasted, but: " + strings.Join(failed, "; "))
	}
	return made, nil
}

// Save keeps the patch under a name: its modules, where they are, its cables, every setting
func (b *Bay) Save(name string) error {
	path, err := b.file(name)
	if err != nil {
		return err
	}
	b.mu.Lock()
	f := b.snapshot(nil)
	f.BPM = b.bpm()
	data, err := json.MarshalIndent(f, "", "\t")
	b.mu.Unlock()
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	b.mu.Lock()
	b.current = strings.TrimSpace(name)
	b.mu.Unlock()
	return nil
}

// Load makes the patch kept under a name (the modules there now go)
func (b *Bay) Load(name string) error {
	path, err := b.file(name)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	b.Clear()
	if f.BPM > 0 {
		b.setBPM(f.BPM)
	}
	_, failed := b.place(f, 0, 0, true)
	b.mu.Lock()
	b.current = strings.TrimSpace(name)
	b.mu.Unlock()
	if len(failed) > 0 {
		return errors.New("loaded, but: " + strings.Join(failed, "; "))
	}
	return nil
}

// DeletePatch deletes a patch kept
func (b *Bay) DeletePatch(name string) error {
	path, err := b.file(name)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// lateStep calls the late functions of the modules (a Notes module playing the triggers of the
// tick) at the end of every control tick: it is kept the last module of the patch
type lateStep struct {
	*psalm.Module
	funcs atomic.Pointer[[]lateFunc]
}

type lateFunc struct {
	id string
	f  func(psalm.CtrlTick)
}

// add and remove change the late functions (on the audio thread, between buffers)
func (l *lateStep) add(id string, f func(psalm.CtrlTick)) {
	var fs []lateFunc
	if old := l.funcs.Load(); old != nil {
		fs = slices.Clone(*old)
	}
	fs = append(fs, lateFunc{id, f})
	l.funcs.Store(&fs)
}

func (l *lateStep) remove(id string) {
	old := l.funcs.Load()
	if old == nil {
		return
	}
	fs := slices.DeleteFunc(slices.Clone(*old), func(f lateFunc) bool { return f.id == id })
	l.funcs.Store(&fs)
}

func (l *lateStep) CtrlTick(tick psalm.CtrlTick) {
	if fs := l.funcs.Load(); fs != nil {
		for _, f := range *fs {
			f.f(tick)
		}
	}
}

// engine sends the mod cables' values to their settings once a run
type engine struct {
	*psalm.Module
	b *Bay
}

func (e *engine) init() *engine {
	e.SetSelf(e)
	return e
}

func (e *engine) StartRun(psalm.RunStart) {
	for _, c := range *e.b.mods.Load() {
		v := c.at(c.value())
		if v == c.last {
			continue
		}
		c.last = v
		c.target.Receive(psalm.Message{c.key: v}, 0)
	}
}

// NodeInfo is a module of the patch: its id, kind, preset and place
type NodeInfo struct {
	ID, Kind, Preset, Name string
	X, Y                   float64
}

// Nodes returns the modules of the patch (the output first)
func (b *Bay) Nodes() []NodeInfo {
	b.mu.Lock()
	defer b.mu.Unlock()
	var ns []NodeInfo
	for _, n := range b.nodes {
		ns = append(ns, NodeInfo{ID: n.ID, Kind: n.Kind, Preset: n.Preset, Name: n.Name, X: n.X, Y: n.Y})
	}
	return ns
}

// Cables returns the cables of the patch
func (b *Bay) Cables() []Cable {
	b.mu.Lock()
	defer b.mu.Unlock()
	var cs []Cable
	for _, c := range b.cables {
		cs = append(cs, *c)
	}
	return cs
}

// Wait waits for the factory presets chosen in the editors to be in: a module is made at the
// preset off the audio thread, then swapped in between two buffers
func (b *Bay) Wait() {
	b.mu.Lock()
	var swaps []*poly.Swap
	for _, n := range b.nodes {
		if n.swap != nil {
			swaps = append(swaps, n.swap)
		}
	}
	b.mu.Unlock()
	for _, s := range swaps {
		s.Wait()
	}
}

// Module returns the module of a node (nil for none)
func (b *Bay) Module(id string) psalm.Modular {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n := b.node(id); n != nil {
		return n.made.Module
	}
	return nil
}

// SettingsOf returns the settings of a module (its editor), nil for one without
func (b *Bay) SettingsOf(id string) Settings {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n := b.node(id); n != nil && n.settings != nil {
		return n.settings
	}
	return nil
}

// ErrNothingCopied is what Paste says when nothing was copied
var ErrNothingCopied = errors.New("nothing copied")

// Text returns the text of a setting of a module as it is ("" for one that isn't there)
func (b *Bay) Text(id, key string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if n := b.node(id); n != nil {
		return n.texts[key]
	}
	return ""
}
