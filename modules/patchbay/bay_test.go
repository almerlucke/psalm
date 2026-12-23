package patchbay_test

import (
	"math"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/effects/chorus"
	"github.com/almerlucke/psalm/modules/patchbay"
	"github.com/almerlucke/psalm/params"
	"github.com/almerlucke/psalm/synths/subtractive"
)

// the kinds of these tests: a synth with its presets, and an effect (a patch of a program with no page, made of what a catalog makes of the same modules)
func kinds() []patchbay.Kind {
	audio := []patchbay.Port{{Name: "audio", Type: patchbay.Audio}}
	notes := []patchbay.Port{{Name: "notes", Type: patchbay.Notes}}
	presets := []string{"lead", "bass"}
	return []patchbay.Kind{
		{Name: "subtractive", Group: "Synths", Presets: presets, Ins: notes, Outs: audio, Make: func(preset string) (*patchbay.Made, error) {
			mk := func(name string) psalm.Modular { return subtractive.NewPoly(subtractive.Presets[name](), 4) }
			return &patchbay.Made{Module: mk(preset),
				Describe: func(name string) params.Set { return subtractive.Describe(subtractive.Presets[name]()) },
				Rebuild:  mk}, nil
		}},
		{Name: "chorus", Group: "Effects", Ins: audio, Outs: audio, Make: func(string) (*patchbay.Made, error) {
			m := chorus.New(chorus.DefaultConfig())
			return &patchbay.Made{Module: m, Describe: func(string) params.Set { return chorus.Describe(m.Settings()) }}, nil
		}},
	}
}

// run renders buffers of the patch, offline (the sound of the machine is not used), and returns the loudest sample
func run(p *psalm.Psalm, out psalm.Modular, buffers int) float64 {
	peak := 0.0
	for range buffers {
		p.ResetRun()
		p.Run()
		for _, ch := range out.Output(0).Channels {
			for _, x := range ch {
				peak = max(peak, math.Abs(float64(x)))
			}
		}
	}
	return peak
}

func note(pitch float64) psalm.Message {
	return psalm.Message{"command": "trigger", "duration": 1.0, "amplitude": 0.8, "tick": psalm.CtrlTick{},
		"message": psalm.Message{"pitch": pitch, "velocity": 0.8}}
}

// a synth and an effect made by kind and preset, cabled to the output, played by a note sent to the module, rendered offline: all without a page
func TestBayRendersOffline(t *testing.T) {
	p := psalm.New(nil)
	bay := patchbay.New(p, kinds())
	p.Out(bay.Out())
	synth, err := bay.Add("subtractive", "lead", 10, 10)
	if err != nil {
		t.Fatal(err)
	}
	fx, err := bay.Add("chorus", "", 200, 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bay.Connect(patchbay.Cable{From: synth, To: fx}); err != nil {
		t.Fatal(err)
	}
	if _, err := bay.Connect(patchbay.Cable{From: fx, To: "out"}); err != nil {
		t.Fatal(err)
	}
	if peak := run(p, bay.Out(), 20); peak != 0 {
		t.Fatalf("sound before a note: %g", peak)
	}
	if err := bay.Send(synth, note(60)); err != nil {
		t.Fatal(err)
	}
	if peak := run(p, bay.Out(), 40); peak < 0.01 {
		t.Fatalf("the note does not sound through the patch: peak %g", peak)
	}
	// a cable taken away while it plays: silence once the effect's tail is out
	cables := bay.Cables()
	if len(cables) != 2 {
		t.Fatalf("cables %v", cables)
	}
	bay.Disconnect(cables[1].ID)
	run(p, bay.Out(), 4)
	if peak := run(p, bay.Out(), 20); peak != 0 {
		t.Errorf("sound after the last cable was taken away: %g", peak)
	}
}

// a cable joins ports of the same type, a module is not cabled to itself, the output stays, and a module's cables go with it
func TestBayRefusesWhatDoesNotFit(t *testing.T) {
	p := psalm.New(nil)
	bay := patchbay.New(p, kinds())
	synth, _ := bay.Add("subtractive", "", 0, 0)
	fx, _ := bay.Add("chorus", "", 0, 0)
	if _, err := bay.Connect(patchbay.Cable{From: synth, To: fx, In: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := bay.Connect(patchbay.Cable{From: fx, To: fx}); err == nil {
		t.Errorf("a module into itself")
	}
	if _, err := bay.Connect(patchbay.Cable{From: fx, To: synth}); err == nil {
		t.Errorf("audio into a notes input")
	}
	if _, err := bay.Connect(patchbay.Cable{From: "m99", To: fx}); err == nil {
		t.Errorf("a module that is not there")
	}
	if err := bay.Remove("out"); err == nil {
		t.Errorf("the output goes")
	}
	if _, err := bay.Add("nothing", "", 0, 0); err == nil {
		t.Errorf("a kind that is not there")
	}
	if err := bay.Remove(synth); err != nil {
		t.Fatal(err)
	}
	if len(bay.Cables()) != 0 || len(bay.Nodes()) != 2 {
		t.Errorf("cables %v, modules %v", bay.Cables(), bay.Nodes())
	}
}

// the settings of a module are described, set by key (what is not a setting is left out) and sent to the module; a factory preset moves them all
func TestBaySettings(t *testing.T) {
	p := psalm.New(nil)
	bay := patchbay.New(p, kinds())
	synth, _ := bay.Add("subtractive", "lead", 0, 0)
	s := bay.SettingsOf(synth)
	if s == nil {
		t.Fatal("no settings")
	}
	v := s.Values()
	want := subtractive.Describe(subtractive.Presets["lead"]())
	for _, prm := range want.Params {
		if v[prm.Key] != prm.Value {
			t.Errorf("%s is %g, described as %g", prm.Key, v[prm.Key], prm.Value)
		}
	}
	s.Apply(map[string]float64{"cutoff": 777, "nothing": 1})
	if got := s.Values(); got["cutoff"] != 777 || got["nothing"] != 0 {
		t.Errorf("cutoff %g, nothing %g", got["cutoff"], got["nothing"])
	}
	if err := bay.SetPreset(synth, "bass"); err != nil {
		t.Fatal(err)
	}
	bay.Wait()
	if got, set := s.Values()["cutoff"], subtractive.Describe(subtractive.Presets["bass"]()); got != paramValue(set, "cutoff") {
		t.Errorf("after the preset the cutoff is %g", got)
	}
	nodes := bay.Nodes()
	if nodes[len(nodes)-1].Preset != "bass" {
		t.Errorf("preset %q", nodes[len(nodes)-1].Preset)
	}
	if err := bay.SetPreset(synth, "nothing"); err == nil {
		t.Errorf("a preset that is not there")
	}
}

func paramValue(set params.Set, key string) float64 {
	p, _ := set.Find(key)
	return p.Value
}

// a patch is kept as JSON (the modules and where they are, the cables, the settings) and made again from the file
func TestBaySaveLoad(t *testing.T) {
	dir := t.TempDir()
	p := psalm.New(nil)
	bay := patchbay.New(p, kinds(), patchbay.Keep(dir))
	synth, _ := bay.Add("subtractive", "bass", 10, 20)
	fx, _ := bay.Add("chorus", "", 30, 40)
	_ = bay.SetName(synth, "low")
	if _, err := bay.Connect(patchbay.Cable{From: synth, To: fx}); err != nil {
		t.Fatal(err)
	}
	bay.SettingsOf(synth).Apply(map[string]float64{"cutoff": 321})
	if err := bay.Save("one"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(bay.Patches(), []string{"one"}) {
		t.Errorf("patches %v", bay.Patches())
	}
	if err := bay.Save("../escape"); err == nil {
		t.Errorf("a name that leaves the folder")
	}
	bay.Clear()
	if len(bay.Nodes()) != 1 {
		t.Fatalf("not cleared: %v", bay.Nodes())
	}
	if err := bay.Load("one"); err != nil {
		t.Fatal(err)
	}
	nodes, cables := bay.View()
	if len(nodes) != 3 || len(cables) != 1 {
		t.Fatalf("modules %d, cables %d", len(nodes), len(cables))
	}
	var low patchbay.NodeView
	for _, n := range nodes {
		if n.Name == "low" {
			low = n
		}
	}
	if low.Kind != "subtractive" || low.Preset != "bass" || low.X != 10 || low.Y != 20 {
		t.Errorf("the synth came back as %+v", low)
	}
	if got := low.Settings.Values()["cutoff"]; got != 321 {
		t.Errorf("cutoff %g", got)
	}
	if cables[0].Type != patchbay.Audio {
		t.Errorf("cable %+v", cables[0])
	}
}

// a front end is asked for a page when a module is made, and told when it goes: what it adds is in the patch with the module and goes out of it
type front struct {
	attached, removed []string
	detached          []string
	page              psalm.Modular
}

func (f *front) Attach(s *patchbay.Slot) (patchbay.Settings, []psalm.Modular, error) {
	f.attached = append(f.attached, s.ID+" "+s.Kind)
	f.page = psalm.NewControl()
	return nil, []psalm.Modular{f.page}, nil
}
func (f *front) Detach(id string) []psalm.Modular {
	f.detached = append(f.detached, id)
	return []psalm.Modular{f.page}
}
func (f *front) Removed(id string) { f.removed = append(f.removed, id) }

func TestBayFront(t *testing.T) {
	p := psalm.New(nil)
	f := &front{}
	bay := patchbay.New(p, kinds(), patchbay.WithFront(f))
	id, err := bay.Add("chorus", "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.attached) != 1 || f.attached[0] != id+" chorus" {
		t.Errorf("attached %v", f.attached)
	}
	if bay.SettingsOf(id) != nil {
		t.Errorf("a front that gives no settings has none: they are its to keep")
	}
	if err := bay.Remove(id); err != nil {
		t.Fatal(err)
	}
	if len(f.detached) != 1 || len(f.removed) != 1 || f.removed[0] != id {
		t.Errorf("detached %v, removed %v", f.detached, f.removed)
	}
}

// the patch itself knows of no page: it does not import the panel, an editor, the page of a module or an http server
func TestBayHasNoPage(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for _, dep := range strings.Fields(string(out)) {
		for _, bad := range []string{"controls/panel", "net/http", "dxeditor", "shapeview", "embed"} {
			if strings.Contains(dep, bad) {
				t.Errorf("patchbay depends on %s", dep)
			}
		}
	}
}

// a module that can't be made again at a preset has its settings moved to the preset's, and a patch kept knows the preset
func TestBaySetPresetWithoutRebuild(t *testing.T) {
	p := psalm.New(nil)
	k := kinds()[0]
	make1 := k.Make
	k.Make = func(preset string) (*patchbay.Made, error) {
		m, err := make1(preset)
		if m != nil {
			m.Rebuild = nil
			m.PresetTexts = func(string) map[string]string { return map[string]string{"t": "bass text"} }
			m.Texts = []patchbay.Text{{Key: "t", Label: "t"}}
			m.SetText = func(string, string) error { return nil }
		}
		return m, err
	}
	bay := patchbay.New(p, []patchbay.Kind{k})
	id, _ := bay.Add("subtractive", "lead", 0, 0)
	if err := bay.SetPreset(id, "bass"); err != nil {
		t.Fatal(err)
	}
	n, _ := bay.Node(id)
	if n.Preset != "bass" || n.Texts["t"] != "bass text" {
		t.Errorf("preset %q, text %q", n.Preset, n.Texts["t"])
	}
	if got, want := n.Settings.Values()["cutoff"], paramValue(subtractive.Describe(subtractive.Presets["bass"]()), "cutoff"); got != want {
		t.Errorf("cutoff %g, want %g", got, want)
	}
}
