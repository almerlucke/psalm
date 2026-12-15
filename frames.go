package psalm

// The buffers of a patch have a length that may differ from one run to the next, up to
// Config().BufferSize: a device may deliver any number of frames. The sockets are allocated at
// that size once and sliced to the frames of the run, so a module that goes over its sockets
// (range out[0]) needs nothing else. One that counts samples without them asks Frames. What is
// beyond the length of a socket is kept silent

// Frames returns the number of frames the patch renders in this run, at most Config().BufferSize
// (see Psalm.SetFrames). A patch within a patch renders what its host does
func (m *Module) Frames() int {
	if n := m.env.host.frames; n > 0 && n < m.config.BufferSize {
		return n
	}
	return m.config.BufferSize
}

// Fit slices the sockets of the module to the frames of the run. A module is fitted when it runs;
// call it to render outside a run (an Adopt does, before the patch has run in this buffer). Only on
// the audio thread, between runs
func (m *Module) Fit() { m.fit() }

// fit slices the sockets of the module to the frames of the run
func (m *Module) fit() {
	n := m.Frames()
	if n == m.frames {
		return
	}
	for _, sockets := range [2][]*Socket{m.inputs, m.outputs} {
		for _, s := range sockets {
			for i, ch := range s.Channels {
				if n < len(ch) {
					ch[n:].Clear()
				}
				s.Channels[i] = ch[:n]
			}
		}
	}
	m.frames = n
}

// SetFrames sets the number of frames of the next runs, from 1 to Config().BufferSize (a number
// outside that is brought within). Call it between two runs, on the thread that runs the patch,
// before ResetRun and Run; the audio engine does it for every buffer of its device. The input of
// the patch has this length right after, to be filled. A patch within a patch follows its host:
// there it does nothing
func (p *Psalm) SetFrames(n int) {
	if p.host != nil {
		return
	}
	p.Env().host.frames = max(1, min(n, p.config.BufferSize))
	for _, in := range p.inputModules {
		in.fit()
	}
}

// Glide keeps the time of a glide over runs of any length: a setting that changes glides to its
// target over a buffer (Config().BufferSize frames), however many runs that takes, as one run of
// a whole buffer does. Make one per glided group of settings
type Glide struct{ left int }

// Step is called for a run of n frames that glides, when the setting is not at its target yet. It
// returns the part of the distance that is left to the target the run goes, and in how many of its
// frames (ramp, at most n): 1 reaches the target (a run of a whole buffer does), less leaves the
// rest to the runs after, and the frames after the ramp hold. A target that moves on meanwhile is
// followed, without starting over
func (g *Glide) Step(n, buffer int) (frac float64, ramp int) {
	if n <= 0 { // nothing renders: nothing moves
		return 0, 0
	}
	if g.left <= 0 {
		g.left = buffer
	}
	if n >= g.left {
		ramp, g.left = g.left, 0
		return 1, ramp
	}
	frac = float64(n) / float64(g.left)
	g.left -= n
	return frac, n
}

// Done tells the glide that its settings are at their target
func (g *Glide) Done() { g.left = 0 }
