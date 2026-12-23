package generators_test

import (
	"math"
	"os/exec"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/patchbay"
	"github.com/almerlucke/psalm/modules/patchbay/generators"
	"github.com/almerlucke/psalm/modules/patchbay/kinds"
)

func newBay() (*psalm.Psalm, *patchbay.Bay) {
	p := psalm.New(nil)
	all := append(kinds.Kinds(kinds.Config{Voices: 4}), generators.Generators()...)
	bay := patchbay.New(p, all)
	p.Out(bay.Out())
	return p, bay
}

func peak(p *psalm.Psalm, out psalm.Modular, buffers int) float64 {
	m := 0.0
	for range buffers {
		p.ResetRun()
		p.Run()
		for _, ch := range out.Output(0).Channels {
			for _, x := range ch {
				m = max(m, math.Abs(float64(x)))
			}
		}
	}
	return m
}

// a voice plays a synth through a cable, under the song of the patch, rendered without a page or a sound card
func TestVoicePlaysASynth(t *testing.T) {
	p, bay := newBay()
	song, err := bay.Add("song", "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := bay.SetText(song, "sections", "Intro 2, Verse 2"); err != nil {
		t.Fatal(err)
	}
	ids, err := generators.AddVoice(bay, "rhythm", "pulse", "")
	if err != nil {
		t.Fatal(err)
	}
	synth, err := bay.Add("subtractive", "lead", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []patchbay.Cable{{From: ids[0], To: synth}, {From: synth, To: "out"}} {
		if _, err := bay.Connect(c); err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
	}
	if got := peak(p, bay.Out(), 400); got < 0.001 {
		t.Errorf("the voice made no sound: %g", got)
	}
	tr := generators.SongOf(p.Env()).Transport()
	if tr == nil {
		t.Fatal("the song has no transport after a run")
	}
	if name, _ := tr.Playing(); name == "" {
		t.Error("the song should be playing")
	}
	if !strings.Contains(strings.Join(tr.Sections(), " "), "Verse") {
		t.Errorf("the sections: %v", tr.Sections())
	}
}

// the chords the grid asks for are drawn and written to the harmony without a page
func TestChordsWithoutAPage(t *testing.T) {
	_, bay := newBay()
	if err := generators.Chords(bay, "draw", "", false); err != nil {
		t.Fatal(err)
	}
	found := false
	nodes, _ := bay.View()
	for _, n := range nodes {
		if n.Kind == "song" && n.Texts["chords"] != "" {
			found = true
		}
	}
	if !found {
		t.Error("the song should have chords after a draw")
	}
	if err := generators.Chords(bay, "dance", "", false); err == nil {
		t.Error("an action it doesn't know should be refused")
	}
}

// the generators, with the song, the harmony and the lanes, have no page in what they import
func TestGeneratorsHaveNoPage(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "github.com/almerlucke/psalm/modules/patchbay/generators").Output()
	if err != nil {
		t.Skip("go list:", err)
	}
	for _, dep := range strings.Fields(string(out)) {
		switch dep {
		case "github.com/almerlucke/psalm/modules/controls/panel", "net/http":
			t.Errorf("imports %s", dep)
		}
		if strings.HasSuffix(dep, "/editor") || strings.HasSuffix(dep, "/dxeditor") || strings.HasSuffix(dep, "/shapeview") {
			t.Errorf("imports %s", dep)
		}
	}
}
