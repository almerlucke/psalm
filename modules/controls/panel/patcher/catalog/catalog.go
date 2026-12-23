// Package catalog is every synth and effect of psalm as a kind of module of the patcher
// (modules/controls/panel/patcher), each with its presets and its settings, and a keyboard to
// play them from. Most of the kinds are the patchbay's (modules/patchbay/kinds), which need no
// page; this wraps the ones that take one (the editor of the DX7, the loop view, the views of
// the shaper) and adds the drum machine, the MIDI player and the patcher's own: sources,
// generators and scripts.
//
//	kinds := catalog.Kinds(catalog.Config{Input: keys, IR: hall})
//	pt := patcher.New(p, ctl, "Patch", kinds)
package catalog

import (
	"fmt"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/midi"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/panel/dxeditor"
	"github.com/almerlucke/psalm/modules/controls/panel/editor"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher/script"
	"github.com/almerlucke/psalm/modules/controls/panel/shapeview"
	"github.com/almerlucke/psalm/modules/effects/looper"
	"github.com/almerlucke/psalm/modules/patchbay/kinds"
	"github.com/almerlucke/psalm/modules/poly"
	"github.com/almerlucke/psalm/synths/dx"
	"github.com/almerlucke/psalm/synths/shaper"
)

// Config is what the kinds need from outside
type Config struct {
	// Input is what keyboards play from: a MIDI device, the page's keys (nil: keyboards play nothing)
	Input midi.Input
	// IR is an impulse response for a hall (the convolver), nil leaves it out
	IR [][]float64
	// Voices is how many notes a synth plays at once (0 is 12)
	Voices int
	// Drums is the folder of the drum samples of the drum machine (see drummachine.go); "" is
	// assets/sounds/drums. Without the samples the drum machine is left out
	Drums string
	// SysEx is the folder of SysEx files of the DX7 editor (list, load as the bank, save into); ""
	// leaves it off
	SysEx string
	// MIDI is the folder of MIDI files the MIDI player offers to pick from; "" is assets/midi
	MIDI string
	// Audio is the sound input of the engine (Psalm.PatchInput(0)) that the input kind reads: a microphone to sing over the piece. nil
	// leaves the input silent (a render)
	Audio psalm.Modular
}

var (
	ins  = []patcher.Port{{Name: "in", Type: patcher.Audio}}
	outs = []patcher.Port{{Name: "out", Type: patcher.Audio}}
	note = []patcher.Port{{Name: "notes", Type: patcher.Notes}}
)

// Kinds returns the kinds of the patcher: the patchbay's (a keyboard, every synth with its
// presets, every effect), in the order they have there, with the page parts of some wrapped
// round them, and in their places the MIDI player, the patcher's own (LFO, random, mixer;
// clock, sequence, notes, quantize), scripts (of JavaScript, all of them in one runtime: one
// Kinds for a patch) and the drum machine
func Kinds(cfg Config) []patcher.Kind {
	v := cfg.Voices
	if v <= 0 {
		v = 12
	}
	var out []patcher.Kind
	for _, k := range kinds.Kinds(kinds.Config{Input: cfg.Input, IR: cfg.IR, Voices: cfg.Voices, Audio: cfg.Audio}) {
		switch k.Name {
		case "dx":
			k = dxKind(v, cfg.SysEx)
		case "audiolooper":
			k = audioLooperKind()
		case "shaper":
			k = shaperKind(k)
		}
		out = append(out, k)
		switch k.Name {
		case "keyboard":
			out = append(out, midiPlayerKind(cfg.MIDI))
		case "audiolooper":
			out = append(out, patcher.Sources()...)
			out = append(out, patcher.Generators()...)
			out = append(out, script.Kind(script.NewRuntime()))
		}
	}
	if k, ok := drumMachineKind(cfg.Drums); ok {
		out = append(out, k)
	}
	return out
}

// shaperKind is the shaper with its views: the plots and the chain rack on its page
func shaperKind(k patcher.Kind) patcher.Kind {
	make := k.Make
	k.Make = func(preset string) (*patcher.Made, error) {
		made, err := make(preset)
		if made != nil {
			made.Front = patcher.Page{View: func(page *panel.Panel, name string, h *patcher.ViewHost) {
				var keys [8]string
				copy(keys[:], shaper.ChainKeys[:])
				copy(keys[4:], shaper.ChainKeys2[:])
				shapeview.Add(page, name, shapeview.Host{ChainKeys: keys, Text: h.Text, TextErr: h.TextErr, SetText: h.SetText,
					Values: h.Values, Apply: h.Apply, Play: h.Play})
			}}
		}
		return made, err
	}
	return k
}

// audioLooperKind is the looper for sound: what goes through it is recorded into a loop of bars on the beat of the patch, layer on layer, and plays on;
// its page shows the bars and the layers, each to take away alone
func audioLooperKind() patcher.Kind {
	k := kinds.AudioLooper()
	make := k.Make
	k.Make = func(preset string) (*patcher.Made, error) {
		made, err := make(preset)
		if made != nil {
			m, ok := made.Module.(*looper.Looper)
			if !ok {
				return nil, fmt.Errorf("audiolooper: a %T, not a looper", made.Module)
			}
			made.Front = patcher.Page{Edit: func(page *panel.Panel, name, _ string) patcher.Settings {
				ed := editor.Add(page, name, m, looper.Describe(m.Settings()), panel.NoDefault())
				m.OnRelease(func(key string) { // undo, clear and export let go by themselves
					patcher.Release(ed.Setting(key))
				})
				page.Section("Loop")
				patcher.AddLoopView(page, name, m.State, m.Drop)
				return ed
			}}
		}
		return made, err
	}
	return k
}

// dxKind is the DX7, with its own editor
func dxKind(voices int, sysex string) patcher.Kind {
	k := kinds.DX(voices)
	names := k.Presets
	patch := func(n string) dx.Patch {
		p := dx.Presets[n]()
		p.Name = n
		return p
	}
	make := k.Make
	k.Make = func(preset string) (*patcher.Made, error) {
		made, err := make(preset)
		if made != nil {
			synth, ok := made.Module.(*poly.Poly[*dx.Voice])
			if !ok {
				return nil, fmt.Errorf("dx: a %T, not a poly of DX voices", made.Module)
			}
			made.Front = patcher.Page{Edit: func(page *panel.Panel, name, preset string) patcher.Settings {
				var bank []dx.Patch
				for _, n := range names {
					bank = append(bank, patch(n))
				}
				opts := []dxeditor.Option{dxeditor.Bank(bank)}
				if sysex != "" {
					opts = append(opts, dxeditor.SysExFolder(sysex))
				}
				return dxeditor.Add(page, name, synth, patch(preset), opts...)
			}}
		}
		return made, err
	}
	return k
}
