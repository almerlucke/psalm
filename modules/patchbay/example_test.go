package patchbay_test

import (
	"fmt"
	"math"
	"os"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/patchbay"
	"github.com/almerlucke/psalm/modules/patchbay/generators"
	pk "github.com/almerlucke/psalm/modules/patchbay/kinds"
	"github.com/almerlucke/psalm/modules/patchbay/script"
)

// A patch with no web page and no sound card: the kinds are listed, a voice is cabled to a synth, the patch is rendered
// offline, kept as JSON and loaded again, and a module is taken away while it runs.
func Example() {
	dir, _ := os.MkdirTemp("", "patchbay")
	defer os.RemoveAll(dir)

	p := psalm.New(nil)
	all := append(pk.Kinds(pk.Config{Voices: 4}), generators.Generators()...)
	all = append(all, script.Kind(script.NewRuntime()))
	bay := patchbay.New(p, all, patchbay.Keep(dir))
	p.Out(bay.Out())

	names := map[string]bool{}
	for _, k := range bay.Kinds() {
		names[k.Name] = true
	}
	fmt.Println("kinds:", names["subtractive"], names["voice"], names["song"], names["script"])

	// the song, a voice that plays a pattern, a synth, and the cables between them
	song, _ := bay.Add("song", "", 0, 0)
	_ = bay.SetText(song, "sections", "Intro 2, Verse 2")
	ids, err := generators.AddVoice(bay, "rhythm", "pulse", "")
	if err != nil {
		fmt.Println(err)
		return
	}
	synth, _ := bay.Add("subtractive", "lead", 0, 0)
	_, _ = bay.Connect(patchbay.Cable{From: ids[0], To: synth})
	_, _ = bay.Connect(patchbay.Cable{From: synth, To: "out"})

	render := func(buffers int) float64 {
		peak := 0.0
		for range buffers {
			p.ResetRun()
			p.Run()
			for _, ch := range bay.Out().Output(0).Channels {
				for _, x := range ch {
					peak = max(peak, math.Abs(float64(x)))
				}
			}
		}
		return peak
	}
	fmt.Println("sound:", render(400) > 0.001)

	// kept as JSON (no HTTP), the patch is loaded into a bay of its own
	if err := bay.Save("example"); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("saved:", bay.Patches())

	// taken away while it runs: the voice has no synth to play, and the patch is silent
	_ = bay.Remove(synth)
	fmt.Println("silent:", render(100) < 0.001)

	if err := bay.Load("example"); err != nil {
		fmt.Println(err)
		return
	}
	nodes, cables := bay.View()
	fmt.Println("loaded:", len(nodes) > 0, len(cables))
	// Output:
	// kinds: true true true true
	// sound: true
	// saved: [example]
	// silent: true
	// loaded: true 2
}
