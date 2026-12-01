package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
)

//go:embed scripts/player.js
var playerScript string

//go:embed scripts/drops.js
var dropsScript string

// speedup plays a scene faster than its tempo (the test does)
var speedup = 1.0

// patchIDs are the modules of a scene to look at: the scripts, and the parts that sound by name
type patchIDs struct {
	scripts []string
	synths  map[string]string
}

// loopSeconds is the length of a scene
func (sc scene) loopSeconds() float64 { return float64(sc.Bars) * 240 / sc.BPM }

// buildPatch makes the patch of a scene: a song of one section that loops, a clock of sixteenths, for every part a script and a synth, a mixer with a hall
func buildPatch(pt *patcher.Patcher, sc scene) (ids patchIDs, err error) {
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
				if e := pt.TextError(id, key); e != "" {
					err = fmt.Errorf("%s of %s: %s", key, id, e)
				}
			}
		}
	}
	pt.Tempo().Set(sc.BPM * speedup)
	song := add("song", "", 20, 20)
	clock := add("clock", "", 20, 140)
	mixer := add("mixer", "16 channels", 780, 100)
	hall := add("reverb", "", 1020, 20)
	ids = patchIDs{synths: map[string]string{}}
	if len(sc.Parts) > 14 {
		return ids, fmt.Errorf("scene %s: %d parts, a mixer has 16 channels", sc.Name, len(sc.Parts))
	}
	mix := map[string]float64{"returnA": 1}
	type made struct {
		id string
		p  part
	}
	var all []made
	for i, p := range sc.Parts {
		y := 20 + float64(i)*120
		script := add("script", "", 260, y)
		synth := add(p.Kind, p.Preset, 520, y)
		def, merr := json.Marshal(p.V)
		if merr != nil && err == nil {
			err = merr
		}
		code := playerScript
		if p.Script == "drops" {
			code = dropsScript
		}
		text(script, "code", "const V = "+string(def)+"\n"+code)
		connect(patcher.Cable{From: clock, To: script})
		connect(patcher.Cable{From: script, To: synth})
		connect(patcher.Cable{From: synth, To: mixer, In: i})
		ids.scripts = append(ids.scripts, script)
		ids.synths[p.Name] = synth
		all = append(all, made{synth, p})
		n := fmt.Sprint(i + 1)
		mix["level"+n], mix["pan"+n], mix["sendA"+n] = p.Level, p.Pan, p.Send
	}
	connect(patcher.Cable{From: mixer, Out: 1, To: hall})
	connect(patcher.Cable{From: hall, To: mixer, In: 16}) // the return of the first bus follows the 16 channels
	connect(patcher.Cable{From: mixer, Out: 0, To: "out"})
	if err != nil {
		return ids, err
	}
	text(song, "sections", fmt.Sprintf("%s %d", sc.Name, sc.Bars))
	for _, m := range all {
		if m.p.Kind == "grains" { // drops: a sine, a quick pluck
			pt.SettingsOf(m.id).Apply(map[string]float64{"source": 1, "wave": 0, "ampAttack": 4, "ampDecay": 300, "ampSustain": 1, "ampRelease": 600, "level": 0})
		}
	}
	pt.SettingsOf(mixer).Apply(mix)
	pt.SettingsOf(hall).Apply(sc.Hall)
	pt.Move("out", 1040, 320)
	return ids, nil
}

// sceneNamed finds a scene by its name (any case)
func sceneNamed(name string) (scene, bool) {
	for _, sc := range scenes {
		if strings.EqualFold(sc.Name, name) {
			return sc, true
		}
	}
	return scene{}, false
}
