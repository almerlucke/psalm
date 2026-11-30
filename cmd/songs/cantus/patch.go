package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
)

//go:embed scripts/voice.js
var voiceScript string

// tempo is the bpm of the piece (the test plays it faster)
var tempo = 60.0

// sections are the parts of the piece, in bars
var sections = []struct {
	name string
	bars int
}{
	{"Stillness", 12}, {"Voices", 24}, {"Cloud", 36}, {"Depth", 24}, {"Fading", 24},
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

// the chants, each with the pitch of its home note (found by following the pitch of the recording)
const chantSounds = `crux assets/sounds/chants/Crux_fidelis_(Graduale_1974).wav 60.27
johannes assets/sounds/chants/Johannes.Hymnus.wav 50.6
procedamus assets/sounds/chants/Gregorian_chant_-_Procedamus_in_pace_-_Cum_angelis_-_Psalm_24_(23)_(German-Polish_accent).wav 59.9
factus assets/sounds/chants/Factus.est.repente.VII.Ton.wav 57.66`

// voice is a cloud of grains of one chant. Times are in bars from the beginning
type voice struct {
	Name    string     `json:"-"`
	Sound   string     `json:"sound"`
	Note    float64    `json:"note"`    // the note it is sung on; the chant rests on its own, so the grains are a few cents off the speed of the recording
	Scan    float64    `json:"scan"`    // how fast the position glides (1 is the speed of the recording)
	Start   float64    `json:"start"`   // where in the recording it begins (0 to 1)
	Level   float64    `json:"level"`   // how loud, from 0
	In      [2]float64 `json:"in"`      // begins here, is all there here
	Out     [2]float64 `json:"out"`     // goes from here, to nothing here
	Size    float64    `json:"size"`    // ms of a grain, on average
	Overlap float64    `json:"overlap"` // grains at once
	Spray   float64    `json:"spray"`   // seconds the grains scatter round the position
	Pan     float64    `json:"-"`
	Mix     float64    `json:"-"` // level on the mixer
}

// the five voices: a pass through a recording takes from five to twenty-five minutes, more than the piece
var voices = []voice{
	{Name: "crux", Sound: "crux", Note: 60, Scan: 0.0457, Start: 0.05, Level: 1, In: [2]float64{0, 10}, Out: [2]float64{100, 118}, Size: 370, Overlap: 50, Spray: 0.6, Pan: -0.15, Mix: 1},
	{Name: "johannes", Sound: "johannes", Note: 50, Scan: 0.098, Start: 0.5, Level: 1, In: [2]float64{15, 28}, Out: [2]float64{82, 102}, Size: 350, Overlap: 50, Spray: 0.6, Pan: 0.35, Mix: 1},
	{Name: "procedamus", Sound: "procedamus", Note: 60, Scan: 0.0883, Start: 0.2, Level: 1, In: [2]float64{32, 47}, Out: [2]float64{80, 100}, Size: 380, Overlap: 50, Spray: 1.5, Pan: -0.4, Mix: 1},
	{Name: "factus", Sound: "factus", Note: 57, Scan: 0.033, Start: 0, Level: 1, In: [2]float64{50, 62}, Out: [2]float64{75, 90}, Size: 280, Overlap: 40, Spray: 0.4, Pan: 0.5, Mix: 1},
	{Name: "cruxlow", Sound: "crux", Note: 48, Scan: 0.063, Start: 0.6, Level: 1, In: [2]float64{60, 78}, Out: [2]float64{98, 116}, Size: 700, Overlap: 30, Spray: 1, Pan: 0, Mix: 1},
}

// patchIDs are the modules of the patch to look at: the scripts, and the parts that sound by name
type patchIDs struct {
	mixer   string
	scripts []string
	synths  map[string]string
}

// buildPatch makes the patch: the song and a clock of sixteenths, a script and a granular synth for each voice, a mixer with a hall.
// Rendering turns the loop of the song off so it ends with the last section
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
	clock := add("clock", "", 20, 140)
	mixer := add("mixer", "16 channels", 780, 100)
	hall := add("reverb", "", 1020, 20)
	ids = patchIDs{mixer: mixer, synths: map[string]string{}}
	for i := range voices {
		v := &voices[i]
		y := 20 + float64(i)*120
		script := add("script", "", 260, y)
		synth := add("grains", "choirPad", 520, y)
		if err != nil {
			return patchIDs{}, err
		}
		def, _ := json.Marshal(v)
		text(script, "code", "const V = "+string(def)+"\n"+voiceScript)
		text(synth, "sounds", chantSounds)
		connect(patcher.Cable{From: clock, To: script})
		connect(patcher.Cable{From: script, To: synth})
		connect(patcher.Cable{From: synth, To: mixer, In: i})
		ids.scripts = append(ids.scripts, script)
		ids.synths[v.Name] = synth
	}
	connect(patcher.Cable{From: mixer, Out: 1, To: hall})
	connect(patcher.Cable{From: hall, To: mixer, In: 16}) // the return of the first bus follows the 16 channels
	connect(patcher.Cable{From: mixer, Out: 0, To: "out"})
	if err != nil {
		return patchIDs{}, err
	}
	text(song, "sections", songText())
	for i := range voices {
		v := &voices[i]
		// a slow attack and a long release: the voice comes and goes with its note; no filter, the grains are as they were sung
		pt.SettingsOf(ids.synths[v.Name]).Apply(map[string]float64{"source": 0, "ampAttack": 6000, "ampDecay": 300, "ampSustain": 1, "ampRelease": 8000,
			"level": 0})
	}
	mix := map[string]float64{"returnA": 1}
	for i := range voices {
		n := strconv.Itoa(i + 1)
		mix["level"+n], mix["pan"+n], mix["sendA"+n] = voices[i].Mix, voices[i].Pan, 0.5
	}
	pt.SettingsOf(mixer).Apply(mix)
	// the hall: a big room, mostly wet
	pt.SettingsOf(hall).Apply(map[string]float64{"mix": 0.55, "decay": 5, "size": 0.75, "damping": 0.6})
	if once {
		pt.SettingsOf(song).Apply(map[string]float64{"loop": 0})
	}
	pt.Move("out", 1040, 320)
	return ids, nil
}

// textError is the error a module shows for a text it could not read
func textError(pt *patcher.Patcher, id, key string) error {
	if e := pt.TextError(id, key); e != "" {
		return fmt.Errorf("%s of %s: %s", key, id, e)
	}
	return nil
}
