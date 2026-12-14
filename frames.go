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
