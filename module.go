package psalm

import (
	"math"
	"math/rand/v2"
	"sync/atomic"
	"time"
)

// CtrlTick is a control tick of a patch's clock. Its timestamps count from 0 since the patch
// started (or restarted): the sample it falls on and the tick; SampleOffset is its sample in the
// buffer
type CtrlTick struct {
	SampleTimestamp int64
	TickTimestamp   int64
	SampleOffset    int
	BPM             float64
	PPQ             int
}

// RunStart tells where a run starts (see Modular.StartRun)
type RunStart struct {
	SampleTimestamp int64   // its first sample
	TickTimestamp   int64   // the tick still to come: the first the run has, when it has one
	BPM             float64 // the tempo as the run starts: a StartRun that changes it counts from the next run
	PPQ             int
	// TickPosition is where the first sample is, in ticks and parts of one: tick N falls at
	// position N (0 before the first one)
	TickPosition float64
}

// Tick makes a CtrlTick for a sample of the run, for what happens there between two ticks, like an
// event of an input. Its TickTimestamp is the tick still to come, not one that has fired, whatever
// the offset
func (r RunStart) Tick(offset int) CtrlTick {
	return CtrlTick{
		SampleTimestamp: r.SampleTimestamp + int64(offset),
		TickTimestamp:   r.TickTimestamp,
		SampleOffset:    offset,
		BPM:             r.BPM,
		PPQ:             r.PPQ,
	}
}

type Receiver interface {
	Receive(any, int)
	ReceiveMessage(Message)
}

type Modular interface {
	Selfie[Modular]
	Receiver
	ID() string
	SetID(string) Modular
	HasRun() bool
	SetHasRun(bool)
	Run()
	ResetRun()
	Synthesize()
	NumInputs() int
	NumOutputs() int
	Input(int) *Socket
	Output(int) *Socket
	Inputs() []*Socket
	Outputs() []*Socket
	Connect(int, Modular, int)
	AddInputConnection(int, *Connection)
	AddOutputConnection(int, *Connection)
	In(...any) Modular
	ValueConnect(int, Modular, int)
	ValueIn(...any) Modular
	Disconnect(int, Modular, int) bool
	ValueDisconnect(int, Modular, int) bool
	DisconnectAll()
	AddTo(Patcher) Modular
	Config() Config
	// StartRun comes once every run, before its ticks and before it is rendered: for what is done
	// every run, like reading an input. CtrlTick is for what follows the clock: a run can be
	// shorter than the time between two ticks. Like the ticks it does not come while the clock is
	// held
	StartRun(RunStart)
	CtrlTick(CtrlTick)
	Send(any, int)
	Muted() bool
	SetMuted(bool) Modular
}

type Module struct {
	running      bool     // it is pulling its inputs or synthesizing: whatever pulls it now is a feedback loop
	feedback     feedback // the connections that read it in a loop, delayed
	hasRun       bool
	muted        bool
	id           string
	self         Modular
	inputs       []*Socket
	outputs      []*Socket
	valueOutputs map[int][]*Connection
	valueInputs  []valueLink // who sends values to the module, to disconnect it
	config       Config
	frames       int           // the length of the sockets now (fit)
	env          *Env          // the environment of the patch the module belongs to
	rng          *rand.Rand    // the module's own random stream, taken on first use
	cpu          time.Duration // time spent in Synthesize while profiling
	quietIn      int           // samples the input and output have been silent (modules with a tail)
	quietOut     bool          // the last output was silent
	skipping     bool          // skipping its work while silent

	fadeReq atomic.Pointer[fadeRequest] // a fade asked for (FadeOut, FadeIn)
	fade    *fading                     // the fade going on, on the audio thread
	silent  bool                        // faded out

	ordinal uint64 // the number of the module in its environment, in the order of creation
	job     *job   // the job of Parallel the module runs in, nil for the audio thread
}

// Tailer is a module that can skip its work while it is silent: when its input and output have
// been silent for longer than its tail (in seconds), it stops synthesizing and outputs silence,
// until the input sounds again. The tail is the longest silence after which sound can still come
// out, like the echo time of a delay or the pre delay of a reverb (a ringing reverb keeps
// sounding, so it keeps working until its tail is silent anyway).
// A negative tail never skips, for example a frozen granulator
type Tailer interface {
	Tail() float64
}

// TailInputs is a Tailer whose silence depends on some of its inputs only: a vocoder is silent
// when its carrier is, whatever its modulator does
type TailInputs interface {
	TailInputs() []int
}

// Latent is a module whose whole signal comes out late (a vocoder sounds a frame late): the mixer
// delays the other strips to line them up. Modules that are only partly late (a reverb mixed with
// its dry signal) report 0, their latency is a pre delay
type Latent interface {
	SignalLatency() int
}

// valueLink is a value connection seen from the module receiving: the module sending, its output
// and the input
type valueLink struct {
	from    Modular
	out, in int
}

// moduleOf returns the Module of a modular (every module embeds one), nil for none
func moduleOf(m Modular) *Module {
	if b, ok := m.(interface{ base() *Module }); ok {
		return b.base()
	}
	return nil
}

func (m *Module) base() *Module { return m }

// silence is the level below which audio counts as silent (-120 dB)
const silence = 1e-6

// channelsSilent returns true when every sample of the sockets is silent
func channelsSilent(sockets []*Socket) bool {
	for _, s := range sockets {
		for _, ch := range s.Channels {
			for _, x := range ch {
				if x > silence || x < -silence {
					return false
				}
			}
		}
	}
	return true
}

// profiling makes every module measure the time it spends synthesizing
var profiling bool

// SetProfiling turns the measuring of the time every module spends synthesizing on or off (off
// by default, it costs a little time itself). Read it with CPUTime
func SetProfiling(on bool) {
	profiling = on
}

// CPUTime returns the time the module spent synthesizing while profiling was on
func (m *Module) CPUTime() time.Duration {
	return m.cpu
}

// ResetCPUTime sets the measured time back to 0
func (m *Module) ResetCPUTime() {
	m.cpu = 0
}

func NewModule(ins []int, outs []int) *Module {
	env := CurrentEnv()
	config := env.Config()

	m := &Module{
		env:          env,
		inputs:       make([]*Socket, len(ins)),
		outputs:      make([]*Socket, len(outs)),
		valueOutputs: make(map[int][]*Connection),
		config:       config,
		frames:       config.BufferSize,
		ordinal:      env.made.Add(1),
	}

	for i, n := range ins {
		m.inputs[i] = &Socket{
			Channels: NewChannels(n, config.BufferSize),
		}
	}

	for i, n := range outs {
		m.outputs[i] = &Socket{
			Channels: NewChannels(n, config.BufferSize),
		}
	}

	m.self = m

	return m
}

func NewControl() *Module {
	return NewModule(nil, nil)
}

func (m *Module) ID() string {
	return m.id
}

func (m *Module) SetID(id string) Modular {
	m.id = id
	return m.self
}

func (m *Module) Self() Modular {
	return m.self
}

func (m *Module) SetSelf(self Modular) {
	m.self = self
}

func (m *Module) Muted() bool {
	return m.muted
}

func (m *Module) SetMuted(muted bool) Modular {
	m.muted = muted
	return m.self
}

func (m *Module) HasRun() bool {
	return m.hasRun
}

func (m *Module) SetHasRun(hasRun bool) {
	m.hasRun = hasRun
}

func (m *Module) Run() {
	if m.hasRun {
		m.fit() // one that is not reset with the patch (never added to it) still follows its length
		return
	}
	func() {
		m.running = true
		defer func() { m.running = false }() // also when it panics and the host recovers
		m.run()
	}()
	m.feedback.push(m)
}

func (m *Module) run() {
	m.hasRun = true
	m.fit() // before the inputs: on a feedback loop one of them reads this module now

	for _, input := range m.inputs {
		input.pull()
	}

	// a module with a tail skips its work while its input and its output are silent
	tailer, quiet := m.self.(Tailer)
	if quiet {
		inputs := m.inputs
		if ti, ok := m.self.(TailInputs); ok {
			inputs = inputs[:0:0]
			for _, i := range ti.TailInputs() {
				inputs = append(inputs, m.inputs[i])
			}
		}
		if channelsSilent(inputs) {
			m.quietIn += m.frames
		} else {
			m.quietIn = 0
		}
		tail := tailer.Tail()
		if tail >= 0 && m.quietOut && float64(m.quietIn) > tail*m.config.SampleRate {
			if !m.skipping {
				for _, out := range m.outputs {
					out.Clear()
				}
				m.skipping = true
			}
			m.applyFade() // silent: a fade goes on (and ends) all the same
			return
		}
		m.skipping = false
	}

	if profiling {
		start := time.Now()
		m.self.Synthesize()
		m.cpu += time.Since(start)
	} else {
		m.self.Synthesize()
	}

	if quiet {
		m.quietOut = channelsSilent(m.outputs)
		if !m.quietOut {
			m.quietIn = 0 // the tail counts from the last sound in or out (a delay between echoes)
		}
	}

	if m.muted {
		for _, out := range m.outputs {
			out.Clear()
		}
	}
	m.applyFade()
}

// fading is a fade of the module's output: from one gain to another over a number of samples
type fading struct {
	from, to float64
	pos, len int64
	then     func()
}

// gain returns the gain of the fade a number of samples on: a quarter of a sine (cosine out), so
// it eases in and keeps the loudness of two modules fading over each other
func (f *fading) gain(ahead int64) float64 {
	if f.pos+ahead >= f.len {
		return f.to
	}
	x := float64(f.pos+ahead) / float64(f.len) * math.Pi / 2
	return f.from*math.Cos(x) + f.to*math.Sin(x)
}

// fadeRequest is a fade asked for (from any goroutine), started at the next run
type fadeRequest struct {
	to, seconds float64
	then        func()
}

// FadeOut fades the output of the module to silence over some seconds, then calls then (on the
// audio thread, nil for nothing); the module stays silent until FadeIn. It can be called from any
// goroutine, the fade starts at the next buffer. Patch.FadeRemove fades a module out and removes it
func (m *Module) FadeOut(seconds float64, then func()) {
	m.fadeReq.Store(&fadeRequest{to: 0, seconds: seconds, then: then})
}

// FadeIn fades the output of the module in over some seconds, from where it is (silent after
// FadeOut); start a module silent and fade it in with SetFaded(true) first
func (m *Module) FadeIn(seconds float64) {
	m.fadeReq.Store(&fadeRequest{to: 1, seconds: seconds})
}

// SetFaded makes the module silent (true) or sound (false) at once, as after a fade; set it before
// the patch plays (or on the audio thread)
func (m *Module) SetFaded(silent bool) {
	m.fade, m.silent = nil, silent
}

// Faded tells whether the module is silent after a fade out
func (m *Module) Faded() bool { return m.silent && m.fade == nil }

// applyFade applies the fade to the outputs (a fade asked for starts here)
func (m *Module) applyFade() {
	if r := m.fadeReq.Swap(nil); r != nil {
		from := 1.0
		switch {
		case m.fade != nil:
			from = m.fade.gain(0)
		case m.silent:
			from = 0
		}
		m.fade = &fading{from: from, to: r.to, len: max(1, int64(math.Round(r.seconds*m.config.SampleRate))), then: r.then}
	}
	f := m.fade
	if f == nil {
		if m.silent {
			for _, out := range m.outputs {
				out.Clear()
			}
		}
		return
	}
	n := int64(m.frames)
	for _, out := range m.outputs {
		for _, ch := range out.Channels {
			for i := range ch {
				ch[i] *= float32(f.gain(int64(i)))
			}
		}
	}
	f.pos += n
	if f.pos >= f.len {
		m.fade, m.silent = nil, f.to == 0
		if f.then != nil {
			m.onAudioThread(f.then)
		}
	}
}

// connectionChanged counts a change of the connections with another module, for Psalm.Parallel. One
// between two patches (NewSub) counts for the host too: there the branches are grouped
func (m *Module) connectionChanged(other Modular) {
	m.env.graph.Add(1)
	if o := moduleOf(other); o != nil && o.env != m.env {
		m.env.host.graph.Add(1)
		o.env.host.graph.Add(1)
	}
}

// OnThreads says whether the patch may run modules on several threads at once (Psalm.Parallel). A
// module that draws from a stream it shares with others while it runs takes its own (Rand) then
func (m *Module) OnThreads() bool { return m.env.host.keyed.Load() }

// onAudioThread calls f, which changes the patch: at once, or from a worker after all have run
func (m *Module) onAudioThread(f func()) {
	if j := m.job; j != nil && j.running {
		j.later = append(j.later, f)
		return
	}
	f()
}

func (m *Module) ResetRun() {
	m.hasRun = false
	m.running = false // a run that panicked and was recovered leaves it set
}

func (m *Module) Synthesize() {
}

func (m *Module) NumInputs() int {
	return len(m.inputs)
}

func (m *Module) NumOutputs() int {
	return len(m.outputs)
}

func (m *Module) Input(index int) *Socket {
	return m.inputs[index]
}

func (m *Module) Output(index int) *Socket {
	return m.outputs[index]
}

func (m *Module) Inputs() []*Socket {
	return m.inputs
}

func (m *Module) Outputs() []*Socket {
	return m.outputs
}

// Connect connects an output of the module to an input of another. A connection that closes a
// loop reads what its module gave a buffer ago, and gets its ring here (not in a run). Change the
// connections of a patch that plays on the audio thread: with Psalm.Do
func (m *Module) Connect(outIndex int, to Modular, inIndex int) {
	m.self.AddOutputConnection(outIndex, &Connection{
		Index:  inIndex,
		Module: to,
	})
	in := &Connection{
		Index:  outIndex,
		Module: m.self,
	}
	to.AddInputConnection(inIndex, in)
	prepareLoop(m.self, in, to)
}

func (m *Module) AddInputConnection(index int, conn *Connection) {
	m.connectionChanged(conn.Module)
	m.inputs[index].AddConnection(conn)
}

func (m *Module) AddOutputConnection(index int, conn *Connection) {
	m.outputs[index].AddConnection(conn)
}

func (m *Module) In(args ...any) Modular {
	for _, conn := range ParseConnectionDescs(args...) {
		conn.Module.Connect(conn.OutIndex, m.self, conn.InIndex)
	}

	return m.self
}

func (m *Module) ValueConnect(outIndex int, to Modular, inIndex int) {
	m.connectionChanged(to)
	m.valueOutputs[outIndex] = append(m.valueOutputs[outIndex], &Connection{Index: inIndex, Module: to})
	if b := moduleOf(to); b != nil {
		b.valueInputs = append(b.valueInputs, valueLink{from: m.self, out: outIndex, in: inIndex})
	}
}

// Disconnect takes away the audio connection from an output of the module to an input of another
// (every one, when they were connected more than once), and tells whether there was one. Change
// the connections of a patch that plays on the audio thread: with Psalm.Do
func (m *Module) Disconnect(outIndex int, to Modular, inIndex int) bool {
	if outIndex < 0 || outIndex >= len(m.outputs) || inIndex < 0 || inIndex >= to.NumInputs() {
		return false
	}
	m.connectionChanged(to)
	loop := loopConnections(m.self, to) // the loop it is in, if any: it may be none after
	out := m.outputs[outIndex].RemoveConnection(to, inIndex)
	in := to.Input(inIndex).RemoveConnection(m.self, outIndex)
	if out || in {
		dropRings(loop)
	}
	return out || in
}

// ValueDisconnect takes away the value connection from a value output of the module to a value
// input of another, and tells whether there was one
func (m *Module) ValueDisconnect(outIndex int, to Modular, inIndex int) bool {
	conns := m.valueOutputs[outIndex]
	kept := make([]*Connection, 0, len(conns))
	for _, c := range conns {
		if c.Module != to || c.Index != inIndex {
			kept = append(kept, c)
		}
	}
	if len(kept) == len(conns) {
		return false
	}
	m.connectionChanged(to)
	m.valueOutputs[outIndex] = kept // a new list: a Send going on keeps the one it has
	if b := moduleOf(to); b != nil {
		links := make([]valueLink, 0, len(b.valueInputs))
		for _, l := range b.valueInputs {
			if l.from != m.self || l.out != outIndex || l.in != inIndex {
				links = append(links, l)
			}
		}
		b.valueInputs = links
	}
	return true
}

// DisconnectAll takes away every connection of the module: the audio coming in and going out, the
// values it sends and the values sent to it. The module is on its own afterwards, ready to be
// removed from its patch (Patch.Remove does both) or connected elsewhere
func (m *Module) DisconnectAll() {
	for i, in := range m.inputs {
		for _, c := range in.Connections {
			c.Module.Disconnect(c.Index, m.self, i)
		}
	}
	for i, out := range m.outputs {
		for _, c := range out.Connections {
			m.Disconnect(i, c.Module, c.Index)
		}
	}
	for i, conns := range m.valueOutputs {
		for _, c := range conns {
			m.ValueDisconnect(i, c.Module, c.Index)
		}
	}
	for _, l := range m.valueInputs {
		l.from.ValueDisconnect(l.out, m.self, l.in)
	}
}

func (m *Module) ValueIn(args ...any) Modular {
	for _, conn := range ParseConnectionDescs(args...) {
		conn.Module.ValueConnect(conn.OutIndex, m.self, conn.InIndex)
	}

	return m.self
}

// Env returns the environment of the patch the module belongs to (the current one when it was
// created)
func (m *Module) Env() *Env {
	return m.env
}

// BPM returns the current tempo of the module's patch
// Live says whether the patch plays in real time (through an audio engine), or renders: what a module does on the audio
// thread only has a deadline when it plays
func (m *Module) Live() bool { return m.env.Live() }

func (m *Module) BPM() float64 {
	return m.env.BPM()
}

// Rand returns the module's own random stream, from its environment's seed
func (m *Module) Rand() *rand.Rand {
	if m.rng == nil {
		if m.OnThreads() {
			m.rng = m.env.keyedRand(m.ordinal)
		} else {
			m.rng = m.env.NewRand()
		}
	}
	return m.rng
}

// Config returns the config of the module when it was created (sample rate, buffer size, PPQ;
// read the live tempo with BPM)
func (m *Module) Config() Config {
	return m.config
}

func (m *Module) AddTo(p Patcher) Modular {
	p.Add(m.self)
	return m.self
}

func (m *Module) StartRun(run RunStart) {
	// STUB
}

func (m *Module) CtrlTick(tick CtrlTick) {
	// STUB
}

func (m *Module) Receive(value any, index int) {
	// STUB
}

func (m *Module) Send(value any, index int) {
	for _, conn := range m.valueOutputs[index] {
		conn.Module.Receive(value, conn.Index)
	}
}

func (m *Module) ReceiveMessage(msg Message) {

}
