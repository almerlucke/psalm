package jackengine

import (
	"fmt"
	"log"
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
	connected     bool // the outputs were connected
	size          int  // the most frames of a run: the buffer size of the server when first asked
	callback      func(in, out [][]float32)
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
	in := &MidiInput{port: port, pending: make([]midi.Event, 0, maxPending)}
	e.midiIns = append(e.midiIns, in)
	return in, nil
}

// MidiInput is a JACK MIDI input port, a midi.Input
type MidiInput struct {
	port    *jack.Port
	events  []*jack.MidiData // of the buffer JACK delivers, read in the runs that render it
	pos     int              // the frames of that buffer rendered
	pending []midi.Event     // not read in the buffer before: they come at the start of the next run
}

// begin is called for a buffer JACK delivers, with its events
func (m *MidiInput) begin(events []*jack.MidiData) {
	m.events, m.pos = events, 0
}

// Read implements midi.Input: the events of the frames of this run, at their place in it. Events
// of an earlier buffer that was not read come first, at their place in that buffer counted from
// where the reading stopped. Call it once per run, as the keyboard does
func (m *MidiInput) Read(events []midi.Event, frames int, _ float64) []midi.Event {
	for _, ev := range m.pending {
		ev.Offset = min(ev.Offset, frames-1)
		events = append(events, ev)
	}
	clear(m.pending)
	m.pending = m.pending[:0]
	for _, ev := range m.events {
		if t := int(ev.Time); t >= m.pos && t < m.pos+frames {
			events = append(events, midi.Event{Message: midi.Message(ev.Buffer), Offset: t - m.pos})
		}
	}
	m.pos += frames
	return events
}

// maxPending is the most events kept for a patch that does not read (a held clock): the oldest go
const maxPending = 256

// keep holds the events of the buffer that were not read (the patch did not run for all of it)
func (m *MidiInput) keep() {
	for _, ev := range m.events {
		if t := int(ev.Time); t >= m.pos {
			if len(m.pending) == maxPending {
				m.pending = append(m.pending[:0], m.pending[1:]...)
			}
			m.pending = append(m.pending, midi.Event{Message: midi.Message(ev.Buffer), Offset: t - m.pos})
		}
	}
	m.events = nil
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
		in.keep()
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
		clear(m.pending)
		m.pending, m.events = m.pending[:0], nil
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
	sinks := e.client.GetPorts("", jack.DEFAULT_AUDIO_TYPE, jack.PortIsPhysical|jack.PortIsInput)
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
