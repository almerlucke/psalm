// Package kinds is every synth and effect of psalm as a kind of module of a patchbay (modules/patchbay), each with its presets and its settings, and a keyboard to play
// them from: the kinds that need no page. The web patcher's catalog (modules/controls/panel/patcher/catalog) adds the ones that do.
//
//	bay := patchbay.New(p, kinds.Kinds(kinds.Config{Input: keys}))
package kinds

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/shapechain"
	"github.com/almerlucke/psalm/midi"
	"github.com/almerlucke/psalm/modules/audioin"
	"github.com/almerlucke/psalm/modules/controls/keyboard"
	"github.com/almerlucke/psalm/modules/effects/chorus"
	"github.com/almerlucke/psalm/modules/effects/compressor"
	"github.com/almerlucke/psalm/modules/effects/convolver"
	"github.com/almerlucke/psalm/modules/effects/crusher"
	"github.com/almerlucke/psalm/modules/effects/eq"
	"github.com/almerlucke/psalm/modules/effects/fdnreverb"
	"github.com/almerlucke/psalm/modules/effects/flanger"
	"github.com/almerlucke/psalm/modules/effects/follower"
	"github.com/almerlucke/psalm/modules/effects/gate"
	"github.com/almerlucke/psalm/modules/effects/granulator"
	"github.com/almerlucke/psalm/modules/effects/looper"
	"github.com/almerlucke/psalm/modules/effects/phaser"
	"github.com/almerlucke/psalm/modules/effects/pingpong"
	"github.com/almerlucke/psalm/modules/effects/pitchshift"
	"github.com/almerlucke/psalm/modules/effects/recorder"
	"github.com/almerlucke/psalm/modules/effects/ringmod"
	"github.com/almerlucke/psalm/modules/effects/rotary"
	"github.com/almerlucke/psalm/modules/effects/saturate"
	"github.com/almerlucke/psalm/modules/effects/shimmer"
	"github.com/almerlucke/psalm/modules/effects/tape"
	"github.com/almerlucke/psalm/modules/effects/transient"
	"github.com/almerlucke/psalm/modules/effects/tremolo"
	"github.com/almerlucke/psalm/modules/effects/vocoder"
	"github.com/almerlucke/psalm/modules/effects/widener"
	"github.com/almerlucke/psalm/modules/patchbay"
	"github.com/almerlucke/psalm/params"
	"github.com/almerlucke/psalm/synths/category"
	"github.com/almerlucke/psalm/synths/drumsynth"
	"github.com/almerlucke/psalm/synths/dx"
	"github.com/almerlucke/psalm/synths/grains"
	"github.com/almerlucke/psalm/synths/modal"
	"github.com/almerlucke/psalm/synths/organ"
	"github.com/almerlucke/psalm/synths/piano"
	"github.com/almerlucke/psalm/synths/pulsar"
	"github.com/almerlucke/psalm/synths/sampler"
	"github.com/almerlucke/psalm/synths/shaper"
	"github.com/almerlucke/psalm/synths/streamer"
	"github.com/almerlucke/psalm/synths/subtractive"
	"github.com/almerlucke/psalm/synths/supersaw"
	"github.com/almerlucke/psalm/synths/vocal"
	"github.com/almerlucke/psalm/synths/waveguide"
	"github.com/almerlucke/psalm/synths/wavesequence"
	"github.com/almerlucke/psalm/synths/wavetable"
	"github.com/almerlucke/psalm/synths/wavetable/gen"
	"github.com/almerlucke/sndfile"
)

// Config is what the kinds need from outside
type Config struct {
	// Input is what keyboards play from: a MIDI device (nil: keyboards play nothing)
	Input midi.Input
	// IR is an impulse response for a hall (the convolver), nil leaves it out
	IR [][]float64
	// Voices is how many notes a synth plays at once (0 is 12)
	Voices int
	// Audio is the sound input of the engine (Psalm.PatchInput(0)) that the input kind reads: a microphone to sing over the piece. nil
	// leaves the input silent (a render)
	Audio psalm.Modular
}

// synth is a kind of synth: its presets (sorted), how one is made at a preset and described
func synth(name string, presets []string, make func(preset string, voices int) psalm.Modular, describe func(preset string) params.Set, voices int) patchbay.Kind {
	return patchbay.Kind{Name: name, Group: "Synths", Presets: presets, Ins: note, Outs: outs, Make: func(preset string) (*patchbay.Made, error) {
		return &patchbay.Made{Module: make(preset, voices), Describe: describe,
			Rebuild: func(preset string) psalm.Modular { return make(preset, voices) }}, nil
	}}
}

// shaperKind is the shaper synth: the usual presets and settings, and the four chains it morphs
// through as text in its side panel
func shaperKind(voices int) patchbay.Kind {
	texts := func(preset string) map[string]string {
		cfg := shaper.Presets[preset]()
		out := map[string]string{}
		for i, key := range shaper.ChainKeys {
			out[key] = cfg.Chains[i]
		}
		for i, key := range shaper.ChainKeys2 {
			out[key] = cfg.Chains2[i]
		}
		return out
	}
	return patchbay.Kind{Name: "shaper", Group: "Synths", Presets: sorted(shaper.Presets), Ins: note, Outs: outs,
		Make: func(preset string) (*patchbay.Made, error) {
			mk := func(name string, v int) psalm.Modular { return shaper.NewPoly(shaper.Presets[name](), v) }
			made := &patchbay.Made{Module: mk(preset, voices),
				Describe:    func(n string) params.Set { return shaper.Describe(shaper.Presets[n]()) },
				Rebuild:     func(n string) psalm.Modular { return mk(n, voices) },
				PresetTexts: texts,
				TextMessage: func(key, value string) (psalm.Message, error) {
					if !slices.Contains(shaper.ChainKeys[:], key) && !slices.Contains(shaper.ChainKeys2[:], key) {
						return nil, errors.New("no such chain")
					}
					if strings.TrimSpace(value) == "" {
						if key == shaper.ChainKeys[0] {
							return nil, errors.New("chain A can't be empty")
						}
						return psalm.Message{key: ""}, nil
					}
					c, err := shapechain.Parse(value)
					if err != nil {
						return nil, err
					}
					return psalm.Message{key: c}, nil
				}}
			t := texts(preset)
			for i, key := range shaper.ChainKeys {
				made.Texts = append(made.Texts, patchbay.Text{Key: key, Label: "chain " + string(rune('A'+i)), Value: t[key], Lines: 3, Help: shaper.ChainHelp, Hidden: true})
			}
			for i, key := range shaper.ChainKeys2 {
				made.Texts = append(made.Texts, patchbay.Text{Key: key, Label: "line 2 chain " + string(rune('A'+i)), Value: t[key], Lines: 3, Help: shaper.ChainHelp, Hidden: true})
			}
			return made, nil
		}}
}

func sorted[T any](m map[string]T) []string { return slices.Sorted(maps.Keys(m)) }

// effect is a kind of effect: how one is made, and described as it is
func effect(name string, make func() (psalm.Modular, func() params.Set)) patchbay.Kind {
	return patchbay.Kind{Name: name, Group: "Effects", Ins: ins, Outs: outs, Make: func(string) (*patchbay.Made, error) {
		m, set := make()
		return &patchbay.Made{Module: m, Describe: func(string) params.Set { return set() }}, nil
	}}
}

// compressorKind is the compressor: the sound on its first input and, if something is cabled to the second (a kick),
// that sound drives the compression instead, so the kick ducks the sound (the pump of dance music)
func compressorKind() patchbay.Kind {
	return patchbay.Kind{Name: "compressor", Group: "Effects", Outs: outs,
		Ins: []patchbay.Port{{Name: "in", Type: patchbay.Audio, Index: 0}, {Name: "sidechain", Type: patchbay.Audio, Index: 1}},
		Make: func(string) (*patchbay.Made, error) {
			m := compressor.New(compressor.DefaultConfig())
			return &patchbay.Made{Module: m, Describe: func(string) params.Set { return compressor.Describe(m.Settings()) }}, nil
		}}
}

// vocoderKind is the vocoder: a voice (the modulator) on its first input and a synth (the carrier) on its second. What comes
// out is the synth saying what the voice says; it sounds a frame late, which the mixer makes up for on the other strips
func vocoderKind() patchbay.Kind {
	return patchbay.Kind{Name: "vocoder", Group: "Effects", Outs: outs,
		Ins: []patchbay.Port{{Name: "voice", Type: patchbay.Audio, Index: 0}, {Name: "carrier", Type: patchbay.Audio, Index: 1}},
		Make: func(string) (*patchbay.Made, error) {
			m := vocoder.New(vocoder.DefaultConfig())
			return &patchbay.Made{Module: m, Describe: func(string) params.Set { return vocoder.Describe(m.Settings()) }}, nil
		}}
}

// inputKind is the sound input of the computer (a microphone): a voice to sing over the piece, to send through effects and a mixer. Use headphones, or
// the speakers sing back into it
func inputKind(src psalm.Modular) patchbay.Kind {
	return patchbay.Kind{Name: "input", Group: "Sources", Outs: outs, Make: func(string) (*patchbay.Made, error) {
		m := audioin.New(src, audioin.DefaultConfig())
		return &patchbay.Made{Module: m, Describe: func(string) params.Set { return m.Describe() }}, nil
	}}
}

// recorderKind records what goes through it to a file in the folder recordings (its record switch): on the master to keep the whole piece, on a voice
// to keep it dry. The start and the end of a recording are written to the log of the patch
func recorderKind() patchbay.Kind {
	return patchbay.Kind{Name: "recorder", Group: "Effects", Ins: ins, Outs: outs, Make: func(string) (*patchbay.Made, error) {
		m := recorder.New(recorder.Config{})
		return &patchbay.Made{Module: m, Sink: true, Describe: func(string) params.Set { return recorder.Describe(m.Settings()) },
			Attach: func(j *patchbay.Journal, name string) {
				m.OnStarted(func(path string, err error) {
					if err != nil {
						j.Add(name, "error: can't record to "+path+": "+err.Error())
						return
					}
					j.Add(name, "recording to "+path)
				})
				m.OnSaved(func(path string, seconds float64, dropped int64, err error) {
					switch {
					case err != nil:
						j.Add(name, "error: recording "+path+": "+err.Error())
					case dropped > 0:
						j.Add(name, fmt.Sprintf("saved %s (%.1f s), but %d buffers were lost: the disk could not keep up", path, seconds, dropped))
					default:
						j.Add(name, fmt.Sprintf("saved %s (%.1f s)", path, seconds))
					}
				})
			}}, nil
	}}
}

// keyboardKind is a keyboard: notes from the input (a MIDI keyboard, the page's keys) to the synths
// its cables go to, and the mod wheel and the pressure as modulation
func keyboardKind(h *hub) patchbay.Kind {
	return patchbay.Kind{Name: "keyboard", Group: "Sources",
		Outs: []patchbay.Port{{Name: "notes", Type: patchbay.Notes}, {Name: "wheel", Type: patchbay.Mod, Index: 0}, {Name: "pressure", Type: patchbay.Mod, Index: 1}},
		Make: func(string) (*patchbay.Made, error) {
			kb := keyboard.New(h.reader(), keyboard.Config{Dynamics: 1, Controls: map[int]string{midi.CCModWheel: "modWheel", midi.CCSustain: "sustain"},
				HoldNotes: true, PitchBend: "pitchBend", Pressure: "pressure", PolyPressure: "pressure"})
			var wheel, pressure float64 // on the audio thread
			kb.OnControl(midi.CCModWheel, func(v float64, _ psalm.CtrlTick) { wheel = v })
			kb.OnEvent(func(e midi.Event, _ psalm.CtrlTick) {
				if e.Message.Kind() == midi.ChannelPressure {
					pressure = float64(e.Message.Pressure()) / 127
				}
			})
			return &patchbay.Made{Module: kb,
				Notes: func(targets []psalm.Receiver) {
					kb.AllNotesOff(psalm.CtrlTick{})
					kb.SetTargets(targets...)
				},
				Mod: func(out int) func() float64 {
					if out == 1 {
						return func() float64 { return pressure }
					}
					return func() float64 { return wheel }
				}}, nil
		}}
}

// hub shares an input between keyboards that come and go: each reads every event of every buffer
type hub struct {
	mu     sync.Mutex
	input  midi.Input
	events []midi.Event
	reads  int64
}

type hubReader struct {
	h     *hub
	reads int64
}

func (h *hub) reader() midi.Input {
	h.mu.Lock()
	defer h.mu.Unlock()
	return &hubReader{h: h, reads: h.reads}
}

func (r *hubReader) Read(events []midi.Event, frames int, sampleRate float64) []midi.Event {
	h := r.h
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.input == nil {
		return events
	}
	if r.reads >= h.reads {
		clear(h.events)
		h.events = h.input.Read(h.events[:0], frames, sampleRate)
		h.reads++
	}
	r.reads = h.reads
	return append(events, h.events...)
}

// samplerKind is the sampler: its sounds are a text in its side panel, a line each (a first key, a file, how it is cut into pieces: hits,
// change, even or whole, or an SFZ instrument; see sampler.ParseBanks), so a loop or a chant becomes a kit on the keys that a script
// or a keyboard plays. A text that can't be read (a missing file, a mode it doesn't know) leaves the sounds as they were
func samplerKind(voices int) patchbay.Kind {
	const help = "- a line a sound: `36 file.wav hits 9 0.08` (the first key, the file, how to cut it)\n" +
		"- `hits rise gap`: a piece at every hit; `change sensitivity gap`: where the sound changes (a sung line); `even n`; `whole hiKey root`\n" +
		"- `0 instrument.sfz sfz` an SFZ instrument; add `vol=-6 pan=0.3 name=word`; # starts a comment"
	var (
		mu    sync.Mutex
		cache = map[string]sampler.Sound{}
	)
	load := func(path string) (sampler.Sound, error) {
		mu.Lock()
		defer mu.Unlock()
		if snd, ok := cache[path]; ok {
			return snd, nil
		}
		snd, err := sampler.LoadFile(path)
		if err == nil {
			cache[path] = snd
		}
		return snd, err
	}
	return patchbay.Kind{Name: "sampler", Group: "Synths", Ins: note, Outs: outs,
		Make: func(string) (*patchbay.Made, error) {
			var status string // what the sounds made, or what is wrong with the text
			return &patchbay.Made{Module: sampler.NewPoly(sampler.DefaultConfig(nil), voices),
				Texts: []patchbay.Text{{Key: "sounds", Label: "sounds", Lines: 8, Help: help}},
				TextMessage: func(key, value string) (psalm.Message, error) {
					if key != "sounds" {
						return nil, errors.New("no such text")
					}
					if strings.TrimSpace(value) == "" {
						return nil, errors.New("no sounds")
					}
					inst, report, err := sampler.ParseBanks(value, load)
					mu.Lock()
					defer mu.Unlock()
					if err != nil {
						status = "error: " + err.Error()
						return nil, err
					}
					status = strings.Join(report, "\n")
					return psalm.Message{"instrument": inst}, nil
				},
				Status: func() string { mu.Lock(); defer mu.Unlock(); return status }}, nil
		}}
}

// streamerKind plays long sound files from the disk while they play (a recording of an hour costs the memory of its first half second): the sounds are a text in its
// side panel, a line each (a key, a file, loop or hold, speed=, start=, end=, loopstart=, loopend=, release=, attack=, vol=, pan=; see streamer.ParseInstrument). A text that
// can't be read (a missing file) leaves the sounds as they were
func streamerKind(voices int) patchbay.Kind {
	const help = "- a line a sound: `36 file.wav loop` (the key, the file, how it plays)\n" +
		"- the file is read from the disk while it plays, only its first half second is in memory: for recordings too long for the sampler\n" +
		"- `loop` goes round while the key is down (`loopstart=` `loopend=` in seconds), `hold` lets a note off fade a sound out, otherwise it plays to its end\n" +
		"- `start=` `end=` the part to play, `speed=2` an octave up, `release=0.5` seconds, `attack=4` seconds to fade in, `vol=-6` `pan=-1..1` `name=rain`; # starts a comment; one line plays on every key"
	return patchbay.Kind{Name: "streamer", Group: "Synths", Ins: note, Outs: outs,
		Make: func(string) (*patchbay.Made, error) {
			var (
				mu     sync.Mutex
				status string
			)
			return &patchbay.Made{Module: streamer.NewPoly(streamer.DefaultConfig(nil), voices),
				Texts: []patchbay.Text{{Key: "sounds", Label: "sounds", Lines: 6, Help: help}},
				TextMessage: func(key, value string) (psalm.Message, error) {
					if key != "sounds" {
						return nil, errors.New("no such text")
					}
					inst, report, err := streamer.ParseInstrument(value)
					mu.Lock()
					defer mu.Unlock()
					if err != nil {
						status = "error: " + err.Error()
						return nil, err
					}
					status = strings.Join(report, "\n")
					return psalm.Message{"instrument": inst}, nil
				},
				Status: func() string { mu.Lock(); defer mu.Unlock(); return status }}, nil
		}}
}

// defaultChoir is the recording a new grains module starts with (a line of its recordings), when the folder it runs in has it
const defaultChoir = "assets/sounds/various/mixkit-angelical-choir-654.wav"

// grainsKind is the granular synth: the usual presets and settings; what it plays is the setting "source" (a recording, a wave, the sound of a
// grain buffer), the recordings are a text in its side panel, a line each: a name, a file and the MIDI pitch it is at
// (`choir assets/sounds/chants/Johannes.Hymnus.wav 62`). The first is what it plays; a script picks another with set({sound: "name"}) (the pitch
// of that sound goes with it). The grain buffer it listens to is the text "buffer" (its name)
func grainsKind(voices int) patchbay.Kind {
	const help = "- one recording a line: `choir file.wav 62` (a name, the file, the MIDI pitch it is at; 60 without)\n" +
		"- the first line is what the setting **source: recording** plays; a script picks another with `set({sound: \"name\"})`\n" +
		"- a line can also be a sound that is made: `tone osc sine saw` (waves), `me live` (a [grain buffer](grainbuffer.md)), `still spectral file.wav 62` (the spectrum of the recording held still: the position moves from one held moment to the next) or `room bloom file.wav response.wav 62` (the recording played through an impulse response, with its tail); a file with spaces in its name goes in \"double quotes\"; # starts a comment"
	return patchbay.Kind{Name: "grains", Group: "Synths", Presets: sorted(grains.Presets), Ins: note, Outs: outs,
		Make: func(preset string) (*patchbay.Made, error) {
			var cache = map[string]sndfile.SoundFiler[float32]{}
			// a new module has a recording to play (the choir, when it is there), so the first note makes a sound and the box shows what a line is
			var start sndfile.SoundFiler[float32]
			startText := ""
			if sf, err := sndfile.NewSoundFile[float32](defaultChoir); err == nil {
				start, startText = sf, "choir "+defaultChoir+" 60"
				cache[defaultChoir] = sf
			}
			mk := func(name string) psalm.Modular { return grains.NewPoly(grains.Presets[name](start, 60), voices) }
			return &patchbay.Made{Module: mk(preset), Rebuild: mk,
				Describe: func(n string) params.Set { return grains.Describe(grains.Presets[n](nil, 60)) },
				Texts: []patchbay.Text{
					{Key: "sounds", Label: "recordings (a name, a file, its pitch)", Value: startText, Lines: 5, Help: help},
					{Key: "buffer", Label: "grain buffer to listen to", Value: grains.DefaultRecorderName, Lines: 1,
						Help: "the name of a [grain buffer](grainbuffer.md) module: **source: live** plays what it hears"},
					{Key: "follow", Label: "grain buffer to follow (its level moves the grains)", Value: "", Lines: 1,
						Help: "the name of a [grain buffer](grainbuffer.md) module whose sound moves this one: the modulation sources **follow level** and **follow bright** measure it (a drum that comes in makes the grains denser). Empty: none"},
				},
				TextMessage: func(key, value string) (psalm.Message, error) {
					if key == "buffer" {
						if name := strings.TrimSpace(value); name != "" && !strings.ContainsAny(name, " \t\n") {
							return psalm.Message{"buffer": name}, nil
						}
						return nil, errors.New("a name of one word")
					}
					if key == "follow" {
						if name := strings.TrimSpace(value); !strings.ContainsAny(name, " \t\n") {
							return psalm.Message{"follow": name}, nil
						}
						return nil, errors.New("a name of one word")
					}
					if key != "sounds" {
						return nil, errors.New("no such text")
					}
					bank, roots, first := sndfile.SoundBank[float32]{}, map[string]float64{}, ""
					made := map[string]grains.Source{}
					load := func(path string) (sndfile.SoundFiler[float32], error) {
						if sf, ok := cache[path]; ok {
							return sf, nil
						}
						sf, err := sndfile.NewSoundFile[float32](path)
						if err != nil {
							return nil, err
						}
						cache[path] = sf
						return sf, nil
					}
					for n, line := range strings.Split(value, "\n") {
						line = strings.TrimSpace(line)
						if line == "" || strings.HasPrefix(line, "#") {
							continue
						}
						f := fieldsQuoted(line)
						if len(f) < 2 {
							return nil, fmt.Errorf("line %d: a name, a file and the pitch: choir file.wav 62", n+1)
						}
						// the pitch is the last number of the line
						root := 60.0
						if p, err := strconv.ParseFloat(f[len(f)-1], 64); err == nil && len(f) > 2 {
							root, f = p, f[:len(f)-1]
						}
						switch f[1] {
						case "osc": // a sound that is made: single cycle waves
							names := f[2:]
							for _, w := range names {
								if !slices.Contains(grains.Waves, w) {
									return nil, fmt.Errorf("line %d: %q is not a wave (%s)", n+1, w, strings.Join(grains.Waves, ", "))
								}
							}
							made[f[0]] = grains.NewOscillator(names...)
						case "spectral": // a recording with its spectrum held still
							if len(f) != 3 {
								return nil, fmt.Errorf("line %d: a name, spectral, a file and the pitch: still spectral file.wav 62", n+1)
							}
							sf, err := load(f[2])
							if err != nil {
								return nil, fmt.Errorf("line %d: %v", n+1, err)
							}
							src, err := grains.NewSpectral(sf, 24, 16384)
							if err != nil {
								return nil, fmt.Errorf("line %d: %v", n+1, err)
							}
							made[f[0]] = src
						case "bloom": // a recording played through an impulse response
							if len(f) != 4 {
								return nil, fmt.Errorf("line %d: a name, bloom, a file, a response and the pitch: room bloom file.wav response.wav 62", n+1)
							}
							sf, err := load(f[2])
							if err == nil {
								var ir sndfile.SoundFiler[float32]
								if ir, err = load(f[3]); err == nil {
									var src grains.Source
									if src, err = grains.NewBloom(sf, ir); err == nil {
										made[f[0]] = src
									}
								}
							}
							if err != nil {
								return nil, fmt.Errorf("line %d: %v", n+1, err)
							}
						case "live": // the sound of a grain buffer
							name := grains.DefaultRecorderName
							if len(f) > 2 {
								name = f[2]
							}
							made[f[0]] = grains.LiveSource(name) // the buffer may be added later (a patch loads in order): it is found when it is played
						default:
							if len(f) != 2 {
								return nil, fmt.Errorf("line %d: a name, a file and the pitch: choir file.wav 62", n+1)
							}
							sf, ok := cache[f[1]]
							if !ok {
								var err error
								if sf, err = sndfile.NewSoundFile[float32](f[1]); err != nil {
									return nil, fmt.Errorf("line %d: %v", n+1, err)
								}
								cache[f[1]] = sf
							}
							bank[f[0]] = sf
						}
						roots[f[0]] = root
						if first == "" {
							first = f[0]
						}
					}
					if first == "" {
						return nil, errors.New("no sounds")
					}
					return psalm.Message{"bank": bank, "sources": made, "roots": roots, "first": first}, nil
				}}, nil
		}}
}

// fieldsQuoted splits a line at its spaces; a word in double quotes (a file with spaces in its name) is one field
func fieldsQuoted(line string) []string {
	var out []string
	var cur strings.Builder
	in, has := false, false
	for _, r := range line {
		switch {
		case r == '"':
			in, has = !in, true
		case (r == ' ' || r == '\t') && !in:
			if has || cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
		}
	}
	if has || cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// grainBufferKind keeps the last seconds of the sound that comes in, for the grains of a grains module to play (a line of its sounds:
// `me live`). The sound goes on to the output, so it can sit in a chain
func grainBufferKind() patchbay.Kind {
	return patchbay.Kind{Name: "grainbuffer", Group: "Effects", Ins: ins, Outs: outs, Make: func(string) (*patchbay.Made, error) {
		rec := grains.NewRecorder(8)
		return &patchbay.Made{Module: rec,
			Describe: func(string) params.Set {
				return params.Set{Name: "grainbuffer", Params: []params.Param{params.S("Buffer", "freeze", false)}}
			},
			Texts: []patchbay.Text{{Key: "name", Label: "name", Value: grains.DefaultRecorderName, Lines: 1, Help: "the name a grains module uses for it: `me live name`"}},
			TextMessage: func(key, value string) (psalm.Message, error) {
				if key != "name" || strings.TrimSpace(value) == "" || strings.ContainsAny(value, " \t\n") {
					return nil, errors.New("a name of one word")
				}
				return psalm.Message{"name": strings.TrimSpace(value)}, nil
			}}, nil
	}}
}

var (
	ins  = []patchbay.Port{{Name: "in", Type: patchbay.Audio}}
	outs = []patchbay.Port{{Name: "out", Type: patchbay.Audio}}
	note = []patchbay.Port{{Name: "notes", Type: patchbay.Notes}}
)

// AudioLooper is the looper for sound: what goes through it is recorded into a loop of bars on the beat of the patch, layer on layer, and plays on
func AudioLooper() patchbay.Kind {
	return patchbay.Kind{Name: "audiolooper", Group: "Effects", Ins: ins, Outs: outs, Make: func(string) (*patchbay.Made, error) {
		m := looper.New(looper.DefaultConfig())
		return &patchbay.Made{Module: m, Describe: func(string) params.Set { return looper.Describe(m.Settings()) },
			Attach: func(j *patchbay.Journal, name string) { m.OnEvent(func(s string) { j.Add(name, s) }) }}, nil
	}}
}

// DX is the DX7: its presets are patches of a bank, its settings those of the patch (it has no factory presets to swap to: they move the settings)
func DX(voices int) patchbay.Kind {
	patch := func(n string) dx.Patch {
		p := dx.Presets[n]()
		p.Name = n
		return p
	}
	return patchbay.Kind{Name: "dx", Group: "Synths", Presets: sorted(dx.Presets), Ins: note, Outs: outs, Make: func(preset string) (*patchbay.Made, error) {
		return &patchbay.Made{Module: dx.NewPoly(patch(preset), voices, 2), Describe: func(n string) params.Set { return dx.Describe(patch(n)) }}, nil
	}}
}

// Kinds returns the kinds that need no page: a keyboard, the sound input, a recorder, a looper, the modulation sources and the mixer, every synth (with its presets) and every effect. A front end adds what takes
// a page (the DX7's editor, the views of the shaper)
func Kinds(cfg Config) []patchbay.Kind {
	v := cfg.Voices
	if v <= 0 {
		v = 12
	}
	h := &hub{input: cfg.Input}
	kinds := []patchbay.Kind{keyboardKind(h), inputKind(cfg.Audio), recorderKind(), AudioLooper()}
	kinds = append(kinds, Sources()...)
	kinds = append(kinds,
		synth("subtractive", sorted(subtractive.Presets), func(n string, v int) psalm.Modular { return subtractive.NewPoly(subtractive.Presets[n](), v) },
			func(n string) params.Set { return subtractive.Describe(subtractive.Presets[n]()) }, v),
		DX(v),
		synth("wavetable", sorted(wavetable.Presets), func(n string, v int) psalm.Modular { return wavetable.NewPoly(wavetable.Presets[n](gen.For(n)), v) },
			func(n string) params.Set { return wavetable.Describe(wavetable.Presets[n](gen.For(n))) }, v),
		synth("wavesequence", sorted(wavesequence.Presets), func(n string, v int) psalm.Modular { return wavesequence.NewPoly(wavesequence.Presets[n](), v) },
			func(n string) params.Set { return wavesequence.Describe(wavesequence.Presets[n]()) }, v),
		synth("supersaw", sorted(supersaw.Presets), func(n string, v int) psalm.Modular { return supersaw.NewPoly(supersaw.Presets[n](), v) },
			func(n string) params.Set { return supersaw.Describe(supersaw.Presets[n]()) }, v),
		shaperKind(v),
		samplerKind(v),
		streamerKind(v),
		grainsKind(v),
		grainBufferKind(),
		synth("pulsar", sorted(pulsar.Presets), func(n string, v int) psalm.Modular { return pulsar.NewPoly(pulsar.Presets[n](), v) },
			func(n string) params.Set { return pulsar.Describe(pulsar.Presets[n]()) }, v),
		synth("organ", sorted(organ.Presets), func(n string, _ int) psalm.Modular { return organ.New(organ.Presets[n]()) },
			func(n string) params.Set { return organ.Describe(organ.Presets[n]()) }, v),
		synth("piano", sorted(piano.Presets), func(n string, v int) psalm.Modular { return piano.NewPoly(piano.Presets[n](), 2*v) },
			func(n string) params.Set { return piano.Describe(piano.Presets[n]()) }, v),
		synth("waveguide", sorted(waveguide.Presets), func(n string, v int) psalm.Modular { return waveguide.NewPoly(waveguide.Presets[n](), v) },
			func(n string) params.Set { return waveguide.Describe(waveguide.Presets[n]()) }, v),
		synth("modal", sorted(modal.Presets), func(n string, v int) psalm.Modular { return modal.NewPoly(modal.Presets[n](), v) },
			func(n string) params.Set { return modal.Describe(modal.Presets[n]()) }, v),
		synth("vocal", sorted(vocal.Presets), func(n string, v int) psalm.Modular { return vocal.NewPoly(vocal.Presets[n](), max(4, v*2/3)) },
			func(n string) params.Set { return vocal.Describe(vocal.Presets[n]()) }, v),
		synth("drumsynth", sorted(drumsynth.Kits), func(n string, v int) psalm.Modular {
			return drumsynth.NewPoly(drumsynth.Config{Kit: drumsynth.Kits[n]()}, max(16, v))
		}, func(n string) params.Set { return drumsynth.Describe(drumsynth.Config{Kit: drumsynth.Kits[n]()}) }, v),
	)
	kinds = append(kinds, Clap()...)
	kinds = append(kinds, VST3()...)
	kinds = append(kinds,
		effect("chorus", func() (psalm.Modular, func() params.Set) {
			m := chorus.New(chorus.DefaultConfig())
			return m, func() params.Set { return chorus.Describe(m.Settings()) }
		}),
		effect("flanger", func() (psalm.Modular, func() params.Set) {
			m := flanger.New(flanger.DefaultConfig())
			return m, func() params.Set { return flanger.Describe(m.Settings()) }
		}),
		effect("phaser", func() (psalm.Modular, func() params.Set) {
			m := phaser.New(phaser.DefaultConfig())
			return m, func() params.Set { return phaser.Describe(m.Settings()) }
		}),
		effect("tremolo", func() (psalm.Modular, func() params.Set) {
			m := tremolo.New(tremolo.DefaultConfig())
			return m, func() params.Set { return tremolo.Describe(m.Settings()) }
		}),
		effect("rotary", func() (psalm.Modular, func() params.Set) {
			m := rotary.New(rotary.DefaultConfig())
			return m, func() params.Set { return rotary.Describe(m.Settings()) }
		}),
		effect("ringmod", func() (psalm.Modular, func() params.Set) {
			m := ringmod.New(ringmod.DefaultConfig())
			return m, func() params.Set { return ringmod.Describe(m.Settings()) }
		}),
		effect("wah", func() (psalm.Modular, func() params.Set) {
			m := follower.NewWah(follower.DefaultWah())
			return m, func() params.Set { return follower.DescribeWah(m.Settings()) }
		}),
		effect("saturate", func() (psalm.Modular, func() params.Set) {
			m := saturate.New(saturate.DefaultConfig())
			return m, func() params.Set { return saturate.Describe(m.Settings()) }
		}),
		effect("crusher", func() (psalm.Modular, func() params.Set) {
			m := crusher.New(crusher.DefaultConfig())
			return m, func() params.Set { return crusher.Describe(m.Settings()) }
		}),
		effect("tape", func() (psalm.Modular, func() params.Set) {
			m := tape.New(tape.DefaultConfig())
			return m, func() params.Set { return tape.Describe(m.Settings()) }
		}),
		effect("pingpong", func() (psalm.Modular, func() params.Set) {
			m := pingpong.New(pingpong.DefaultConfig())
			return m, func() params.Set { return pingpong.Describe(m.Settings()) }
		}),
		effect("pitchshift", func() (psalm.Modular, func() params.Set) {
			m := pitchshift.New(7, 60, 0.5)
			return m, func() params.Set { return pitchshift.Describe(m) }
		}),
		effect("granulator", func() (psalm.Modular, func() params.Set) {
			m := granulator.New(granulator.DefaultConfig())
			return m, func() params.Set { return granulator.Describe(m.Settings()) }
		}),
		effect("reverb", func() (psalm.Modular, func() params.Set) {
			m := fdnreverb.New(fdnreverb.DefaultConfig())
			return m, func() params.Set { return fdnreverb.Describe(m.Settings()) }
		}),
		effect("shimmer", func() (psalm.Modular, func() params.Set) {
			m := shimmer.New(shimmer.DefaultConfig())
			return m, func() params.Set { return shimmer.Describe(m.Settings()) }
		}),
		effect("gate fx", func() (psalm.Modular, func() params.Set) {
			m := gate.New(gate.DefaultConfig())
			return m, func() params.Set { return gate.Describe(m.Settings()) }
		}),
		effect("transient", func() (psalm.Modular, func() params.Set) {
			m := transient.New(transient.DefaultConfig())
			return m, func() params.Set { return transient.Describe(m.Settings()) }
		}),
		effect("eq", func() (psalm.Modular, func() params.Set) {
			m := eq.New(eq.DefaultConfig())
			return m, func() params.Set { return eq.Describe(m.Settings()) }
		}),
		effect("widener", func() (psalm.Modular, func() params.Set) {
			m := widener.New(widener.DefaultConfig())
			return m, func() params.Set { return widener.Describe(m.Settings()) }
		}),
	)
	kinds = append(kinds, vocoderKind(), compressorKind())
	if cfg.IR != nil {
		kinds = append(kinds, effect("hall", func() (psalm.Modular, func() params.Set) {
			m := convolver.New(cfg.IR, convolver.Config{PartitionSize: 512, Mix: 0.35, Gain: 0.7})
			return m, func() params.Set { return convolver.Describe(m.Settings()) }
		}))
	}
	for i, k := range kinds {
		if k.Group == "Synths" && category.Known(k.Name) {
			kinds[i].Categories = categories(k.Name, k.Presets)
		}
	}

	return kinds
}

// categories is the kind of sound of each preset of a synth
func categories(synth string, presets []string) []string {
	out := make([]string, len(presets))
	for i, p := range presets {
		out[i] = string(category.Of(synth, p))
	}

	return out
}
