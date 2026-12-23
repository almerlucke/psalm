package patchbay

import (
	"maps"
	"sync"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/params"
)

// valueSettings are the settings of a module that the bay keeps itself (a front end with an editor keeps them otherwise): the values by key, from where its description has
// them, and every one that is set is sent to the module as a message ("cutoff": 800). Nothing is sent until one is set, so a module keeps its own sound
type valueSettings struct {
	to  psalm.Modular
	do  func(func()) // sends between two buffers
	set params.Set
	mu  sync.Mutex
	val map[string]float64
}

// the stages of an envelope, by the letter of the description
var stageKeys = map[byte]string{'A': "Attack", 'D': "Decay", 'S': "Sustain", 'R': "Release"}

func newValues(to psalm.Modular, set params.Set, do func(func())) *valueSettings {
	v := &valueSettings{to: to, set: set, do: do}
	v.place(set)
	return v
}

// place sets the values to those a description has, and sends nothing
func (v *valueSettings) place(set params.Set) {
	vals := map[string]float64{}
	for _, p := range set.Params {
		vals[p.Key] = p.Value
	}
	for _, e := range set.Envelopes {
		stages := map[byte]float64{'A': e.Attack, 'D': e.Decay, 'S': e.Sustain, 'R': e.Release}
		for i := range len(e.Stages) {
			if name, ok := stageKeys[e.Stages[i]]; ok {
				vals[e.Prefix+name] = stages[e.Stages[i]]
			}
		}
	}
	v.mu.Lock()
	v.val = vals
	v.set = set
	v.mu.Unlock()
}

// load sets the values to those of a description and sends them all
func (v *valueSettings) load(set params.Set) {
	v.place(set)
	v.mu.Lock()
	vals := maps.Clone(v.val)
	v.mu.Unlock()
	v.Apply(vals)
}

// Values returns the settings as they are, by key
func (v *valueSettings) Values() map[string]float64 {
	v.mu.Lock()
	defer v.mu.Unlock()
	return maps.Clone(v.val)
}

// Apply sets settings by key (a key the module does not describe is left out) and sends them to the module
func (v *valueSettings) Apply(values map[string]float64) {
	v.mu.Lock()
	var send []psalm.Message
	for key, x := range values {
		if _, ok := v.val[key]; !ok {
			continue
		}
		v.val[key] = x
		send = append(send, psalm.Message{key: x})
	}
	v.mu.Unlock()
	if len(send) > 0 {
		v.do(func() {
			for _, m := range send {
				v.to.Receive(m, 0)
			}
		})
	}
}

// Show sets the values and sends nothing (the module has them already)
func (v *valueSettings) Show(values map[string]float64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for key, x := range values {
		if _, ok := v.val[key]; ok {
			v.val[key] = x
		}
	}
}
