package patcher_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/midi"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/panel/paneltest"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher/catalog"
)

// the presets of a synth are listed by kind of sound (a group for each), where a module is added and in the settings of a module
func TestPagePresetCategories(t *testing.T) {
	b := paneltest.Start(t)
	p := psalm.New(paneltest.NewEngine(t))
	ctl := panel.New(p, "Patcher")
	pt := patcher.New(p, ctl, "Patch", catalog.Kinds(catalog.Config{Input: midi.NewQueue()}))
	p.Out(pt.Out())
	if err := p.AudioStart(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.AudioStop() })
	id, err := pt.Add("subtractive", "", 60, 40)
	if err != nil {
		t.Fatal(err)
	}
	tb := b.Open(t, paneltest.Serve(t, ctl.Handler()), `document.querySelector(".pt-node")`)
	tb.Size(1300, 900)
	// where a module is added
	tb.Eval(`(() => { const k = [...document.querySelectorAll("select")].find(s => [...s.options].some(o => o.value === "subtractive")); k.value = "subtractive"; k.dispatchEvent(new Event("change")); })()`)
	groups := `[...document.querySelectorAll(".pt-preset optgroup")].map(g => g.label)`
	tb.WaitFor(groups+`.length > 5`, "the presets of the synth in groups")
	if bass := tb.Eval(`[...document.querySelectorAll(".pt-preset optgroup")].find(g => g.label === "Bass")?.textContent ?? ""`).(string); !strings.Contains(bass, "acidBass") {
		t.Errorf("the Bass group: %q", bass)
	}
	// in the settings of the module (Alt held: the settings of ours, in a window inside the page)
	tb.Eval(windowHelpers)
	tb.Eval(fmt.Sprintf(`document.querySelector(".pt-node[data-id='%s'] .pt-head")`, id) + `.dispatchEvent(new MouseEvent("dblclick", {altKey: true, bubbles: true}))`)
	tb.WaitFor(`!!document.querySelector(".pt-win") && !!S()?.querySelector(".ed-presets select optgroup")`, "the settings with the presets")
	if has := tb.Eval(`[...S().querySelectorAll(".ed-presets select optgroup")].map(g => g.label).includes("Bass")`); has != true {
		t.Error("the settings do not list the presets by kind of sound")
	}
}
