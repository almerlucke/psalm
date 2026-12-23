package arrange

import "fmt"

// part is a part of the form, written (Part) or a stream (Stream), that can be switched on and off
// while the song plays
type part struct {
	name    string
	enable  func(on bool)
	enabled func() bool
	active  func() bool // it plays in the section playing
}

// addPart keeps a part of the form
func (f *Form) addPart(p *part) {
	f.partsMu.Lock()
	defer f.partsMu.Unlock()
	f.parts = append(f.parts, p)
}

// partList returns the parts
func (f *Form) partList() []*part {
	f.partsMu.Lock()
	defer f.partsMu.Unlock()
	return append([]*part(nil), f.parts...)
}

// part returns a part by name, panicking on a name the form doesn't have
func (f *Form) part(name string) *part {
	for _, p := range f.partList() {
		if p.name == name {
			return p
		}
	}
	panic(fmt.Sprintf("arrange: the form has no part %q", name))
}

// Parts returns the names of the parts of the form (Part, Stream), in the order they were added
func (f *Form) Parts() []string {
	var names []string
	for _, p := range f.partList() {
		names = append(names, p.name)
	}
	return names
}

// SetPartEnabled switches a part on or off while the song plays (from any goroutine): a part that is
// off starts no new notes (what sounds rings out) and keeps its place, so it comes back in time. It
// stays off, through the sections, until it is switched on. It panics on a name the form doesn't have
func (f *Form) SetPartEnabled(name string, on bool) *Form {
	f.part(name).enable(on)
	return f
}

// PartEnabled tells whether a part is on
func (f *Form) PartEnabled(name string) bool { return f.part(name).enabled() }

// PartPlaying tells whether a part plays in the section playing (it has notes there, or a stream)
func (f *Form) PartPlaying(name string) bool { return f.part(name).active() }

// PartState is a part of the form as a view shows it: whether it is on, and whether it plays in
// the section playing
type PartState struct {
	Name    string
	Enabled bool
	Active  bool
}

// PartStates returns the state of every part, in the order they were added
func (f *Form) PartStates() []PartState {
	var out []PartState
	for _, p := range f.partList() {
		out = append(out, PartState{Name: p.name, Enabled: p.enabled(), Active: p.active()})
	}
	return out
}

// EnablePartAt switches the part with this index on or off, like SetPartEnabled; an index the form
// doesn't have is ignored
func (f *Form) EnablePartAt(i int, on bool) {
	if ps := f.partList(); i >= 0 && i < len(ps) {
		ps[i].enable(on)
	}
}
