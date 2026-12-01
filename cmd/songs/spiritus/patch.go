package main

import (
	_ "embed"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
)

//go:embed scripts/harmony.js
var harmonyScript string

//go:embed scripts/chants.js
var chantsScript string

//go:embed scripts/choir.js
var choirScript string

//go:embed scripts/chimes.js
var chimesScript string

//go:embed scripts/piano.js
var pianoScript string

//go:embed scripts/keys.js
var keysScript string

//go:embed scripts/waters.js
var watersScript string

//go:embed scripts/heaven.js
var heavenScript string

//go:embed scripts/crux.js
var cruxScript string

//go:embed scripts/gusts.js
var gustsScript string

//go:embed scripts/dove.js
var doveScript string

//go:embed scripts/feet.js
var feetScript string

//go:embed scripts/sparks.js
var sparksScript string

//go:embed scripts/fireflies.js
var firefliesScript string

//go:embed scripts/play.js
var playScript string

// tempo is the bpm of the piece (the test plays it faster)
var tempo = 96.0

// sections are the parts of the piece, in bars
var sections = []struct {
	name string
	bars int
}{
	{"Hovering", 8}, {"Wind", 12}, {"Fire", 16}, {"Tongues", 16}, {"Dance", 24}, {"Amen", 8},
}

// tourSeconds is how long the piece lasts
func tourSeconds() float64 {
	bars := 0
	for _, s := range sections {
		bars += s.bars
	}
	return float64(bars) * 4 * 60 / tempo
}

// untilSeconds is how much of the piece to render: all of it, a number of seconds, or up to the end of a section
func untilSeconds(until string) float64 {
	if until == "" {
		return tourSeconds()
	}
	if sec, err := strconv.ParseFloat(until, 64); err == nil {
		return sec
	}
	bars := 0
	for _, s := range sections {
		bars += s.bars
		if strings.EqualFold(s.name, until) {
			return float64(bars) * 4 * 60 / tempo
		}
	}
	log.Fatalf("-until %q: a number of seconds or one of the sections", until)
	return 0
}

func songText() string {
	parts := make([]string, len(sections))
	for i, s := range sections {
		parts[i] = fmt.Sprintf("%s %d", s.name, s.bars)
	}
	return strings.Join(parts, ", ")
}

// the chants, each with the pitch of its home note (shared.chants has the places where it rests on it)
const chantSounds = `procedamus assets/sounds/chants/Gregorian_chant_-_Procedamus_in_pace_-_Cum_angelis_-_Psalm_24_(23)_(German-Polish_accent).wav 59.9
factus assets/sounds/chants/Factus.est.repente.VII.Ton.wav 57.66
johannes assets/sounds/chants/Johannes.Hymnus.wav 50.6
crux assets/sounds/chants/Crux_fidelis_(Graduale_1974).wav 60.27`

// patchIDs are the modules of the patch to look at: the scripts, and the parts that sound by name
type patchIDs struct {
	mixer   string
	scripts []string
	synths  map[string]string
}

// buildPatch makes the patch: the song, two scripts that hold the score and the chants, a clock of sixteenths into
// a script for each part, each a granular synth (or the piano, that plays into a grain buffer the keys listen to). The mixer
// has a hall and an echo. Rendering turns the loop of the song off so it ends with the last
// section. It returns the scripts, to look at what they say
func buildPatch(pt *patcher.Patcher, once bool) (ids patchIDs, err error) {
	add := func(kind, preset string, x, y float64) string {
		if err != nil {
			return ""
		}
		var id string
		id, err = pt.Add(kind, preset, x, y)
		return id
	}
	connect := func(c patcher.Cable) {
		if err == nil {
			_, err = pt.Connect(c)
		}
	}
	text := func(id, key, value string) {
		if err == nil {
			err = pt.SetText(id, key, value)
			if err == nil {
				err = textError(pt, id, key)
			}
		}
	}
	pt.Tempo().Set(tempo)
	song := add("song", "", 20, 20)
	score := add("script", "", 20, 140) // the score and the chants first, so they have put their lists in `shared` before the others ask
	chants := add("script", "", 20, 260)
	clock := add("clock", "", 20, 380)
	type part struct {
		name, code   string
		kind, preset string
		buffer       string // a part that plays into a grain buffer
		script, mod  string
	}
	// the parts: granular synths (a script each), and the piano, which is not granular and plays into a grain buffer for the keys
	parts := []*part{
		{name: "waters", code: watersScript, kind: "grains", preset: "frozenDrone"},
		{name: "gusts", code: gustsScript, kind: "grains", preset: "frozenDrone"},
		{name: "low", code: "const ROLE = \"low\"\n" + choirScript, kind: "grains", preset: "choirPad"},
		{name: "high", code: "const ROLE = \"high\"\n" + choirScript, kind: "grains", preset: "choirPad"},
		{name: "crux", code: cruxScript, kind: "grains", preset: "choirPad"},
		{name: "heaven", code: heavenScript, kind: "grains", preset: "glassKeys"},
		{name: "chimes", code: chimesScript, kind: "grains", preset: "glassKeys"},
		{name: "dove", code: doveScript, kind: "grains", preset: "glassKeys"},
		{name: "feet", code: feetScript, kind: "grains", preset: "stutter"},
		{name: "sparks", code: sparksScript, kind: "grains", preset: "glassKeys"},
		{name: "fireflies", code: firefliesScript, kind: "grains", preset: "glassKeys"},
		{name: "play", code: playScript, kind: "grains", preset: "stutter"},
		{name: "piano", code: pianoScript, kind: "piano", preset: "bright", buffer: "piano"},
		{name: "keys", code: keysScript, kind: "grains", preset: "glassKeys"},
	}
	var bufs []string
	for i, s := range parts {
		// two columns of ten, the second to the right of the mixer and the hall
		x, y := 0.0, 20+float64(i%10)*120
		if i >= 10 {
			x = 1560
		}
		s.script = add("script", "", 260+x, y)
		s.mod = add(s.kind, s.preset, 520+x, y)
		if s.buffer != "" {
			b := add("grainbuffer", "", 760+x, y)
			text(b, "name", s.buffer)
			bufs = append(bufs, b)
			connect(patcher.Cable{From: s.mod, To: b})
		}
	}
	mixer := add("mixer", "16 channels", 1000, 260)
	hall := add("reverb", "", 1240, 20)
	echo := add("pingpong", "", 1240, 160)
	if err != nil {
		return patchIDs{}, err
	}
	text(song, "sections", songText())
	text(score, "code", harmonyScript)
	text(chants, "code", chantsScript)
	ids = patchIDs{mixer: mixer, scripts: []string{score, chants}, synths: map[string]string{}}
	for _, s := range parts {
		text(s.script, "code", s.code)
		connect(patcher.Cable{From: clock, To: s.script})
		connect(patcher.Cable{From: s.script, To: s.mod})
		ids.scripts = append(ids.scripts, s.script)
		ids.synths[s.name] = s.mod
	}
	// every part to a channel of the mixer, in the order of the list; the piano is heard through its grain buffer (the buffer passes the sound on)
	for i, name := range []string{"waters", "gusts", "low", "high", "crux", "heaven", "chimes", "dove", "feet", "sparks", "fireflies", "play"} {
		connect(patcher.Cable{From: ids.synths[name], To: mixer, In: i})
	}
	connect(patcher.Cable{From: bufs[0], To: mixer, In: 12})
	connect(patcher.Cable{From: ids.synths["keys"], To: mixer, In: 13})
	connect(patcher.Cable{From: mixer, Out: 1, To: hall})
	connect(patcher.Cable{From: hall, To: mixer, In: 16}) // the return of the first bus follows the 16 channels
	connect(patcher.Cable{From: mixer, Out: 2, To: echo}) // send B: a ping pong echo of two seconds, for heaven, the chimes and the sparks
	connect(patcher.Cable{From: echo, To: mixer, In: 17})
	connect(patcher.Cable{From: mixer, Out: 0, To: "out"})
	if err != nil {
		return patchIDs{}, err
	}
	// the sounds of the parts: what each plays (source: 0 a recording, 1 a wave, 2 a grain buffer) and the shape of a note
	text(ids.synths["waters"], "sounds", "sea assets/sounds/various/mixkit-gentle-sea-wave-1204.wav 60")
	text(ids.synths["gusts"], "sounds", "cymbal assets/sounds/various/cymbal-big2-83942.wav 60")
	text(ids.synths["low"], "sounds", chantSounds)
	text(ids.synths["high"], "sounds", chantSounds)
	text(ids.synths["crux"], "sounds", chantSounds)
	text(ids.synths["feet"], "sounds", "tubes assets/sounds/various/wooden-tubes-32138.wav 60\nconga assets/sounds/various/conga-drums-100-bpm-99620.wav 60\ntabla assets/sounds/various/tabla_loop_4bars_90bpm-86005.wav 60\nbells assets/sounds/various/mixkit-sleigh-bells-584.wav 60")
	text(ids.synths["play"], "sounds", "conga assets/sounds/various/conga-drums-100-bpm-99620.wav 60\ntabla assets/sounds/various/tabla_loop_4bars_90bpm-86005.wav 60")
	text(ids.synths["keys"], "buffer", "piano")
	set := func(name string, m map[string]float64) { pt.SettingsOf(ids.synths[name]).Apply(m) }
	slow := map[string]float64{"ampDecay": 300, "ampSustain": 1}
	with := func(m map[string]float64) map[string]float64 {
		for k, v := range slow {
			m[k] = v
		}
		m["level"] = 0
		return m
	}
	set("waters", with(map[string]float64{"source": 0, "ampAttack": 3000, "ampRelease": 5000}))
	set("gusts", with(map[string]float64{"source": 0, "ampAttack": 400, "ampRelease": 3000}))
	set("low", with(map[string]float64{"source": 0, "ampAttack": 800, "ampRelease": 3000, "jitter": 0.5, "stereoSpread": 0.9, "window": 0, "reverse": 0}))
	set("high", with(map[string]float64{"source": 0, "ampAttack": 1000, "ampRelease": 3000, "jitter": 0.5, "stereoSpread": 1, "window": 0, "reverse": 0}))
	set("crux", with(map[string]float64{"source": 0, "ampAttack": 1500, "ampRelease": 3000}))
	set("heaven", with(map[string]float64{"source": 1, "wave": 0, "ampAttack": 3, "ampRelease": 1200}))
	set("chimes", with(map[string]float64{"source": 1, "wave": 0, "ampAttack": 3, "ampRelease": 1200}))
	set("dove", with(map[string]float64{"source": 1, "wave": 4, "ampAttack": 30, "ampRelease": 1500}))
	set("feet", with(map[string]float64{"source": 0, "ampAttack": 5, "ampRelease": 600}))
	set("sparks", with(map[string]float64{"source": 1, "wave": 0, "ampAttack": 3, "ampRelease": 800}))
	set("fireflies", with(map[string]float64{"source": 1, "wave": 0, "ampAttack": 5, "ampRelease": 800}))
	set("play", with(map[string]float64{"source": 0, "ampAttack": 5, "ampRelease": 600}))
	set("keys", with(map[string]float64{"source": 2, "ampAttack": 20, "ampRelease": 1500, "window": 1}))
	// the mix: a channel for each part (the sends: A the hall, B the echo of two seconds)
	pt.SettingsOf(mixer).Apply(map[string]float64{
		"level1": 2.0, "pan1": -0.25, "sendA1": 0.4, // waters
		"level2": 2.0, "pan2": 0.25, "sendA2": 0.4, // gusts
		"level3": 1.25, "pan3": -0.15, "sendA3": 0.3, // low choir
		"level4": 1.25, "pan4": 0.15, "sendA4": 0.3, // high choir
		"level5": 2.0, "pan5": 0, "sendA5": 0.3, // crux
		"level6": 0.63, "pan6": 0.1, "sendA6": 0.5, "sendB6": 0.6, // heaven
		"level7": 0.5, "pan7": -0.1, "sendA7": 0.5, "sendB7": 0.4, // chimes
		"level8": 1.0, "pan8": 0, "sendA8": 0.4, // dove
		"level9": 0.28, "pan9": 0, "sendA9": 0.25, // feet
		"level10": 0.4, "pan10": 0.1, "sendA10": 0.4, "sendB10": 0.3, // sparks
		"level11": 0.4, "pan11": -0.1, "sendA11": 0.4, // fireflies
		"level12": 0.32, "pan12": 0, "sendA12": 0.2, // play
		"level13": 0.4, "pan13": -0.15, "sendA13": 0.35, // piano
		"level14": 0.25, "pan14": 0.15, "sendA14": 0.4, // keys
		"returnA": 1, "returnB": 1,
	})
	// the hall: a big room, mostly wet
	pt.SettingsOf(echo).Apply(map[string]float64{"time": 2, "feedback": 0.25, "mix": 1, "highCut": 5000})
	pt.SettingsOf(hall).Apply(map[string]float64{"mix": 0.55, "decay": 5, "size": 0.75, "damping": 0.6})
	if once {
		pt.SettingsOf(song).Apply(map[string]float64{"loop": 0})
	}
	pt.Move("out", 1260, 320)
	return ids, nil
}

// textError is the error a module shows for a text it could not read
func textError(pt *patcher.Patcher, id, key string) error {
	if e := pt.TextError(id, key); e != "" {
		return fmt.Errorf("%s of %s: %s", key, id, e)
	}
	return nil
}
