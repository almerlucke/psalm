package psalm

import "slices"

type Connection struct {
	Module Modular
	Index  int

	// a connection that closes a loop reads what the module gave a buffer ago, however long the
	// runs are: a ring of the buffer size, made when the loop is first found
	ring, view Channels
	written    int // frames put in the ring so far
	gone       bool
}

func (c *Connection) OutputChannels() Channels {
	return c.Module.Output(c.Index).Channels
}

// ConnectionDesc for quick connecting multiple module/control outputs to inputs of module/control
type ConnectionDesc struct {
	Module   Modular
	OutIndex int
	InIndex  int
}

// ParseConnectionDescs parse args to []*ConnectionDesc, args need to be in the following order:
// - required module whose output is routed to input index
// - optional outIndex of module (default 0)
// - if outIndex is given follows an optional inIndex (otherwise index of count of IConn's parsed so far)
// - repeat...
func ParseConnectionDescs(args ...any) []*ConnectionDesc {
	var (
		conns      []*ConnectionDesc
		inIndex    int
		outIndex   int
		argIndex   int
		inIndexCnt int
		n          = len(args)
	)

	for argIndex < n {
		mod := args[argIndex].(Modular)
		argIndex++

		outIndex = 0
		inIndex = inIndexCnt

		if argIndex < n {
			if givenOutIndex, ok := args[argIndex].(int); ok {
				outIndex = givenOutIndex
				argIndex++
			}
		}

		if argIndex < n {
			if givenInIndex, ok := args[argIndex].(int); ok {
				inIndex = givenInIndex
				argIndex++
			}
		}

		conns = append(conns, &ConnectionDesc{Module: mod, OutIndex: outIndex, InIndex: inIndex})

		inIndexCnt++
	}

	return conns
}

// feedback is the connections that read a module in a loop
type feedback []*Connection

// inFlight is implemented by modules (what embeds a Module): whether one is being run, so that
// what pulls it is a loop
type inFlight interface{ isRunning() bool }

func (m *Module) isRunning() bool { return m.running }

// channels returns what the connection brings in: the output of the module, or, when the module
// is in the middle of its run (the connection closes a loop), the output it gave a buffer ago
// (Config().BufferSize frames before), the same whatever the lengths of the runs
func (c *Connection) channels() Channels {
	src, ok := c.Module.(inFlight)
	if !ok || !src.isRunning() {
		return c.OutputChannels()
	}
	out := c.OutputChannels()
	if len(out) == 0 {
		return out
	}
	n := out.BufLen()
	m := moduleOf(c.Module)
	if m == nil {
		return out
	}
	if c.ring == nil || len(c.ring) != len(out) || n > len(c.ring[0]) { // not made when connected: made now
		c.makeRing(m, len(out), n)
	}
	size := len(c.ring[0])
	for ch := range c.view {
		dst := c.view[ch][:n:cap(c.view[ch])]
		k := copy(dst, c.ring[ch][c.written:min(c.written+n, size)]) // up to the end of the ring, then from its start
		copy(dst[k:], c.ring[ch])
		c.view[ch] = dst
	}
	return c.view
}

// makeRing makes the ring of a connection that reads module m in a loop (it is on the list of m
// from then on)
func (c *Connection) makeRing(m *Module, channels, frames int) {
	if c.ring == nil {
		m.feedback = append(slices.Clone(m.feedback), c) // a new list: a push going on keeps the one it has
	}
	size := max(m.config.BufferSize, frames, 1)
	c.ring, c.view, c.written = NewChannels(channels, size), NewChannels(channels, size), 0
}

// loopConn is a connection in a loop, with the module whose input it is
type loopConn struct {
	owner *Module
	c     *Connection
}

// loopConnections returns the connections in a loop with the connection from `from` (the module
// that gives) to `to`: the ones between the modules that can be reached from `to` and that can
// reach `from`. Whichever of them closes the loop depends on where the pulling starts. The
// connection itself is among them (when it is made). Nil when there is no loop
func loopConnections(from, to Modular) []loopConn {
	if m := moduleOf(to); m == nil || !hasConnections(m.outputs) {
		return nil // nothing goes on from there: no loop
	}
	// the modules reached from `to`, following the sound on
	ahead, order := reached(to, true)
	if !ahead[from] {
		return nil
	}
	// the modules that reach `from`, following the sound back
	behind, _ := reached(from, false)
	var found []loopConn
	for _, b := range order { // (in the order they are reached: the same every time)
		if mb := moduleOf(b); mb != nil && behind[b] {
			for _, sock := range mb.inputs {
				for _, ic := range sock.Connections {
					if ahead[ic.Module] && behind[ic.Module] {
						found = append(found, loopConn{mb, ic})
					}
				}
			}
		}
	}
	return found
}

// reached returns the modules that can be reached from a module, with the sound (along the
// outputs) or against it (along the inputs): the module itself too
func reached(from Modular, with bool) (map[Modular]bool, []Modular) {
	seen := map[Modular]bool{from: true}
	order := []Modular{from}
	for queue := []Modular{from}; len(queue) > 0; queue = queue[1:] {
		m := moduleOf(queue[0])
		if m == nil {
			continue
		}
		sockets := m.inputs
		if with {
			sockets = m.outputs
		}
		for _, sock := range sockets {
			for _, c := range sock.Connections {
				if !seen[c.Module] {
					seen[c.Module] = true
					queue = append(queue, c.Module)
					order = append(order, c.Module)
				}
			}
		}
	}
	return seen, order
}

// prepareLoop makes the rings of the connections of a loop when the connection that closes it is
// made, not in the middle of a run: from `from` (the module that gives) to `to`, all the
// connections in a loop with this one (in) get a ring
func prepareLoop(from Modular, in *Connection, to Modular) {
	loop := loopConnections(from, to)
	if loop == nil {
		return
	}
	in.prepare()
	for _, lc := range loop {
		lc.c.prepare()
	}
}

// dropRings takes the rings from the connections of a loop that is no longer one (a connection
// of it was taken away): they would go on being filled with every run for nothing. A loop made
// again gets new ones
func dropRings(loop []loopConn) {
	for _, lc := range loop {
		c := lc.c
		if c.ring == nil || c.gone {
			continue
		}
		src := moduleOf(c.Module)
		if ahead, _ := reached(lc.owner.self, true); src == nil || ahead[c.Module] {
			continue // still in a loop
		}
		src.feedback = slices.DeleteFunc(slices.Clone(src.feedback), func(x *Connection) bool { return x == c })
		c.ring, c.view, c.written = nil, nil, 0
	}
}

func hasConnections(sockets []*Socket) bool {
	for _, s := range sockets {
		if len(s.Connections) > 0 {
			return true
		}
	}
	return false
}

// prepare makes the ring of a connection in a loop
func (c *Connection) prepare() {
	m := moduleOf(c.Module)
	if m == nil || c.ring != nil || c.Index >= len(m.outputs) {
		return
	}
	if out := m.outputs[c.Index].Channels; len(out) > 0 {
		c.makeRing(m, len(out), out.BufLen())
	}
}

// push puts the output the module has now in the rings of the connections that read it in a loop
func (f feedback) push(m *Module) {
	if len(f) == 0 {
		return
	}
	for _, c := range f { // (a connection taken away is taken off the list by RemoveConnection)
		if c.gone {
			continue
		}
		out := m.outputs[c.Index].Channels
		if len(out) == 0 || len(out) != len(c.ring) || out.BufLen() > len(c.ring[0]) {
			continue // the reader makes a ring that fits the next time
		}
		size := len(c.ring[0])
		n := out.BufLen()
		for ch := range c.ring {
			k := copy(c.ring[ch][c.written:], out[ch][:n]) // up to the end of the ring, then from its start
			copy(c.ring[ch], out[ch][k:n])
		}
		c.written = (c.written + n) % size
	}
}

// clear forgets what the rings hold (the patch starts over)
func (f feedback) clear() {
	for _, c := range f {
		for _, ch := range c.ring {
			clear(ch)
		}
		c.written = 0
	}
}
