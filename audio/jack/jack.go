package jackengine

import (
	"fmt"

	"github.com/almerlucke/go-jack"
	"github.com/almerlucke/psalm/audio"
	"github.com/almerlucke/psalm/midi"
)

// maxBlock is the most frames the callback gets at a time. A buffer of JACK may be that small
// without psalm having to render more than it delivers, and the usual larger ones (a power of two)
// are whole blocks: no delay
const maxBlock = 256

// blockSize returns the block for a buffer size of the server: one that goes into it a whole number
// of times, so that there is no delay (480 is two blocks of 240). maxBlock where there is none of
// a fair size
func blockSize(server int) int {
	if server <= maxBlock {
		return server
	}
	for n := maxBlock; n >= maxBlock/4; n-- {
		if server%n == 0 {
			return n
		}
	}
	return maxBlock
}

type Engine struct {
	client     *jack.Client
	portsIn    []*jack.Port
	portsOut   []*jack.Port
	inBuffers  [][]float32
	outBuffers [][]float32
	midiIns    []*MidiInput
	size       int           // the frames psalm renders at a time
	blocks     *audio.Blocks // gives the callback that size, whatever JACK delivers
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

// GetBufferSize returns the number of frames the callback gets: the buffer size of the server when
// first asked, at most maxBlock. It stays so when the server's size changes, or differs from what it
// delivers
func (e *Engine) GetBufferSize() int {
	if e.size == 0 {
		e.size = blockSize(int(e.client.GetBufferSize()))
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
	in := &MidiInput{port: port}
	e.midiIns = append(e.midiIns, in)
	return in, nil
}

// MidiInput is a JACK MIDI input port, a midi.Input
type MidiInput struct {
	port    *jack.Port
	events  []*jack.MidiData // of the buffer JACK delivers, shared out over the blocks
	pending []midi.Event
	stale   int // how many of the pending events are from buffers before the last
}

// gather takes the events of the frames that go into the block being collected (from, n of them),
// at their place in it (at). Events not read in an earlier block stay, at the start of this one
func (m *MidiInput) gather(from, at, n int) {
	if at == 0 { // a new block: what was not read is from before
		m.stale = len(m.pending)
	}
	for _, ev := range m.events {
		if t := int(ev.Time); t >= from && t < from+n {
			m.pending = append(m.pending, midi.Event{Message: midi.Message(ev.Buffer), Offset: at + t - from})
		}
	}
}

// Read implements midi.Input
func (m *MidiInput) Read(events []midi.Event, frames int, _ float64) []midi.Event {
	for i, ev := range m.pending {
		if i < m.stale {
			ev.Offset = 0
		}
		ev.Offset = max(0, min(ev.Offset, frames-1))
		events = append(events, ev)
	}
	clear(m.pending)
	m.pending = m.pending[:0]
	m.stale = 0
	return events
}

func (e *Engine) process(nframes uint32) int {
	for _, in := range e.midiIns {
		in.events = in.port.GetMidiEvents(nframes) // go-jack copies the bytes
	}
	if e.blocks != nil {
		for i, in := range e.portsIn {
			e.inBuffers[i] = in.GetBuffer(nframes)
		}
		for i, out := range e.portsOut {
			e.outBuffers[i] = out.GetBuffer(nframes)
		}
		e.blocks.Process(e.inBuffers, e.outBuffers)
	}
	return 0
}

func (e *Engine) gatherMIDI(from, at, n int) {
	for _, m := range e.midiIns {
		m.gather(from, at, n)
	}
}

// SetCallback sets the callback, which gets blocks of GetBufferSize frames
func (e *Engine) SetCallback(callback func(in, out [][]float32)) {
	e.blocks = audio.NewBlocks(e.GetBufferSize(), callback, e.gatherMIDI)
}

func (e *Engine) Init() error {
	// STUB
	return nil
}

func (e *Engine) Start() error {
	if e.blocks != nil { // nothing left from before a stop
		e.blocks.Reset()
	}
	for _, m := range e.midiIns {
		clear(m.pending)
		m.pending, m.stale = m.pending[:0], 0
	}
	status := e.client.Activate()
	if status != 0 {
		return jack.StrError(status)
	}
	return nil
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
