package jackengine

import (
	"fmt"
	"log"
	"slices"
	"syscall"

	"github.com/almerlucke/go-jack"
	"github.com/almerlucke/psalm/midi"
)

type Engine struct {
	client     *jack.Client
	portsIn    []*jack.Port
	portsOut   []*jack.Port
	inBuffers  [][]float32
	outBuffers [][]float32
	midiIns    []*MidiInput
	// NoAutoConnect leaves the outputs where they are: by default the first Start connects them to
	// the first physical outputs, which is the default device where the server lists that first
	// (PipeWire does). Later starts leave what the patchbay made of them
	NoAutoConnect bool
	// SinkPorts are the ports the outputs go to instead, in turn (the left output to the first; not
	// used with NoAutoConnect): for a server that does not list the default device first, or to play to a device of choice
	SinkPorts []string
	connected bool // the outputs were connected
	size      int  // the most frames of a run: the buffer size of the server when first asked
	callback  func(in, out [][]float32)
}

func New(name string) *Engine {
	client, status := jack.ClientOpen(name, jack.NoStartServer)
	if status != 0 {
		panic(jack.StrError(status))
	}

	portsIn := make([]*jack.Port, 2)
	portsOut := make([]*jack.Port, 2)

	for i := range 2 {
		portIn := client.PortRegister(fmt.Sprintf("in_%d", i), jack.DEFAULT_AUDIO_TYPE, jack.PortIsInput, 0)
		portOut := client.PortRegister(fmt.Sprintf("out_%d", i), jack.DEFAULT_AUDIO_TYPE, jack.PortIsOutput, 0)
		portsIn[i] = portIn
		portsOut[i] = portOut
	}

	e := &Engine{
		client:     client,
		portsIn:    portsIn,
		portsOut:   portsOut,
		inBuffers:  make([][]float32, 2),
		outBuffers: make([][]float32, 2),
	}

	client.SetProcessCallback(e.process)

	return e
}

func (e *Engine) GetSampleRate() float64 {
	return float64(e.client.GetSampleRate())
}

// GetBufferSize returns the most frames psalm renders at a time: the buffer size of the server when
// first asked. JACK may deliver another number later (PipeWire does); the callback gets that many,
// which psalm renders in runs of at most this size, of any length
func (e *Engine) GetBufferSize() int {
	if e.size == 0 {
		e.size = int(e.client.GetBufferSize())
	}
	return e.size
}

// MidiIn registers a MIDI input port (call it before Start). Its events come with the frame they
// fall on in the buffer: sample accurate
func (e *Engine) MidiIn(name string) (*MidiInput, error) {
	port := e.client.PortRegister(name, jack.DEFAULT_MIDI_TYPE, jack.PortIsInput, 0)
	if port == nil {
		return nil, fmt.Errorf("jack: can't register midi port %q", name)
	}
	in := &MidiInput{port: port, reader: newReader(), hold: int(e.GetSampleRate())}
	e.midiIns = append(e.midiIns, in)
	return in, nil
}

// MidiInput is a JACK MIDI input port, a midi.Input. Read it from one place; Tap makes another
// reader of the same events
type MidiInput struct {
	port   *jack.Port
	events []*jack.MidiData // of the buffer JACK delivers, read in the runs that render it
	reader                  // the reading of Read
	taps   []*MidiTap
	hold   int // the frames of a held clock after which keys pressed in it are forgotten
}

// MidiTap is another reader of a MidiInput, with a place of its own in the buffers: what reads a
// tap and what reads the input each get every event
type MidiTap struct {
	in *MidiInput
	reader
}

// reader is where a reader of the events is: what it has read of the buffer, and the events it
// was not there for
type reader struct {
	pos     int          // the frames of the buffer read
	pending []midi.Event // not read in the buffer before: they come at the start of the next run
	read    bool         // Read was called in this buffer
	held    int          // the frames since it last read
}

func newReader() reader { return reader{pending: make([]midi.Event, 0, maxPending)} }

// Tap makes a reader of the events of the port that has its own place in them: for a second
// consumer, which would take events from the first reading the same input (call it before Start)
func (m *MidiInput) Tap() *MidiTap {
	t := &MidiTap{in: m, reader: newReader()}
	m.taps = append(m.taps, t)
	return t
}

// begin is called for a buffer JACK delivers, with its events
func (m *MidiInput) begin(events []*jack.MidiData) {
	m.events, m.pos = events, 0
	for _, t := range m.taps {
		t.pos = 0
	}
}

// Read implements midi.Input: the events of the frames of this run (the bytes of a message are
// shared with the other readers: read them, don't change them), at their place in it. Events
// of an earlier buffer that was not read come first, at their place in that buffer counted from
// where the reading stopped. Call it once per run, as the keyboard does; another reader takes a Tap
func (m *MidiInput) Read(events []midi.Event, frames int, _ float64) []midi.Event {
	return m.reader.take(m.events, events, frames)
}

// Read is the Read of the input, for this reader
func (t *MidiTap) Read(events []midi.Event, frames int, _ float64) []midi.Event {
	return t.reader.take(t.in.events, events, frames)
}

// take adds the events of the run to events
func (r *reader) take(src []*jack.MidiData, events []midi.Event, frames int) []midi.Event {
	r.read, r.held = true, 0
	for _, ev := range r.pending {
		ev.Offset = min(ev.Offset, frames-1)
		events = append(events, ev)
	}
	clear(r.pending)
	r.pending = r.pending[:0]
	for _, ev := range src {
		if t := int(ev.Time); t >= r.pos && t < r.pos+frames {
			events = append(events, midi.Event{Message: midi.Message(ev.Buffer), Offset: t - r.pos})
		}
	}
	r.pos += frames
	return events
}

// maxPending is the most events kept for a patch that does not read (a held clock): the oldest go
const maxPending = 256

// keep holds the events of the buffer that were not read (the patch did not run for all of it).
// After a clock held for longer than hold frames the keys pressed in it are forgotten (what plays
// when it runs again is not a burst of notes from long ago), their releases are kept
func (r *reader) keep(src []*jack.MidiData, frames, hold int) {
	if r.read {
		r.held = 0
	} else {
		r.held += frames
	}
	r.read = false
	stale := hold > 0 && r.held > hold
	if stale {
		kept := r.pending[:0]
		for _, ev := range r.pending {
			if !noteOn(ev.Message) {
				kept = append(kept, ev)
			}
		}
		clear(r.pending[len(kept):])
		r.pending = kept
	}
	for _, ev := range src {
		if t := int(ev.Time); t >= r.pos {
			msg := midi.Message(ev.Buffer)
			if stale && noteOn(msg) {
				continue
			}
			r.add(midi.Event{Message: msg, Offset: t - r.pos})
		}
	}
}

// keep holds what each reader did not read of the buffer
func (m *MidiInput) keep(frames int) {
	m.reader.keep(m.events, frames, m.hold)
	for _, t := range m.taps {
		t.keep(m.events, frames, m.hold)
	}
	m.events = nil
}

// reset forgets what was kept, of all readers
func (m *MidiInput) reset() {
	m.reader.reset()
	for _, t := range m.taps {
		t.reset()
	}
	m.events = nil
}

// add keeps an event. When there are too many the oldest key pressed goes (the oldest event when
// none is): a release is not lost for a note that is kept, which would sound for ever
func (r *reader) add(ev midi.Event) {
	if len(r.pending) == maxPending {
		drop := 0
		for i, p := range r.pending {
			if noteOn(p.Message) {
				drop = i
				break
			}
		}
		r.pending = slices.Delete(r.pending, drop, drop+1)
	}
	r.pending = append(r.pending, ev)
}

// noteOn says whether a message presses a key
func noteOn(msg midi.Message) bool { return len(msg) >= 3 && msg[0]&0xF0 == 0x90 && msg[2] > 0 }

// reset forgets what was kept
func (r *reader) reset() {
	clear(r.pending)
	r.pending, r.pos, r.read, r.held = r.pending[:0], 0, false, 0
}

func (e *Engine) process(nframes uint32) int {
	for _, in := range e.midiIns {
		in.begin(in.port.GetMidiEvents(nframes)) // go-jack copies the bytes
	}
	if e.callback != nil {
		for i, in := range e.portsIn {
			e.inBuffers[i] = in.GetBuffer(nframes)
		}
		for i, out := range e.portsOut {
			e.outBuffers[i] = out.GetBuffer(nframes)
		}
		e.callback(e.inBuffers, e.outBuffers)
	}
	for _, in := range e.midiIns {
		in.keep(int(nframes))
	}
	return 0
}

// SetCallback sets the callback, which gets the buffer JACK delivers, of whatever length
func (e *Engine) SetCallback(callback func(in, out [][]float32)) {
	e.callback = callback
}

func (e *Engine) Init() error {
	// STUB
	return nil
}

func (e *Engine) Start() error {
	for _, m := range e.midiIns { // nothing left from before a stop
		m.reset()
	}
	status := e.client.Activate()
	if status != 0 {
		return jack.StrError(status)
	}
	if !e.NoAutoConnect && !e.connected {
		e.connected = e.connectOutputs()
	}
	return nil
}

// connectOutputs connects the outputs to the first physical audio outputs, the default device: left
// to left, right to right. An output that a server or the user has connected already stays as it
// is. It tells whether it is done: with no output to go to yet, or a connection that failed, the
// next Start tries again
func (e *Engine) connectOutputs() bool {
	sinks := e.SinkPorts
	if len(sinks) == 0 {
		sinks = e.client.GetPorts("", jack.DEFAULT_AUDIO_TYPE, jack.PortIsPhysical|jack.PortIsInput)
	}
	var outs, to []string
	for i, out := range e.portsOut {
		if len(out.GetConnections()) == 0 && i < len(sinks) {
			outs, to = append(outs, out.GetName()), append(to, sinks[i])
		}
	}
	done := true
	for _, pair := range pairPorts(outs, to) {
		if status := e.client.Connect(pair[0], pair[1]); status != 0 && status != int(syscall.EEXIST) {
			log.Printf("jack: can't connect %s to %s: %v", pair[0], pair[1], jack.StrError(status))
			done = false
		}
	}
	return done && len(sinks) > 0
}

// pairPorts pairs the outputs with the sinks in turn: as many as there are of both (a device with
// one port gets the left output)
func pairPorts(outs, sinks []string) [][2]string {
	var pairs [][2]string
	for i, out := range outs {
		if i >= len(sinks) {
			break
		}
		pairs = append(pairs, [2]string{out, sinks[i]})
	}
	return pairs
}

func (e *Engine) Stop() error {
	status := e.client.Deactivate()
	if status != 0 {
		return jack.StrError(status)
	}
	return nil
}

func (e *Engine) Close() error {
	status := e.client.Close()
	if status != 0 {
		return jack.StrError(status)
	}
	return nil
}
