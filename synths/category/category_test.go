package category

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/almerlucke/psalm/synths/dx"
	"github.com/almerlucke/psalm/synths/grains"
	"github.com/almerlucke/psalm/synths/modal"
	"github.com/almerlucke/psalm/synths/organ"
	"github.com/almerlucke/psalm/synths/piano"
	"github.com/almerlucke/psalm/synths/pulsar"
	"github.com/almerlucke/psalm/synths/shaper"
	"github.com/almerlucke/psalm/synths/subtractive"
	"github.com/almerlucke/psalm/synths/supersaw"
	"github.com/almerlucke/psalm/synths/vocal"
	"github.com/almerlucke/psalm/synths/waveguide"
	"github.com/almerlucke/psalm/synths/wavesequence"
	"github.com/almerlucke/psalm/synths/wavetable"
)

func TestWords(t *testing.T) {
	for in, want := range map[string][]string{
		"acidBass":    {"acid", "bass"},
		"kick808":     {"kick", "808"},
		"ePiano":      {"e", "piano"},
		"fmBass":      {"fm", "bass"},
		"hihatClosed": {"hihat", "closed"},
		"bass":        {"bass"},
		"FMBass":      {"fm", "bass"},
	} {
		if got := Words(in); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", in, got, want)
		}
	}
}

func TestKnown(t *testing.T) {
	for _, c := range []struct {
		synth, name string
		want        Category
	}{
		{"subtractive", "acidBass", Bass}, {"subtractive", "kick808", Drums}, {"subtractive", "pad", Pad}, {"dx", "frenchHorn", Brass},
		{"waveguide", "bassClarinet", Winds}, {"waveguide", "uprightBass", Bass}, {"modal", "gong", Gongs}, {"organ", "leslieFast", Leslie},
		{"piano", "upright", Upright}, {"vocal", "whisper", Breath}, {"shaper", "zap", FX}, {"wavetable", "musicBox", Bells},
	} {
		if got := Of(c.synth, c.name); got != c.want {
			t.Errorf("%s/%s: %s, want %s", c.synth, c.name, got, c.want)
		}
	}
}

// every preset of every synth has a kind that is listed, and a synth is not all of one kind (unless it is one family)
func TestEveryPreset(t *testing.T) {
	for synth, m := range map[string]any{"dx": dx.Presets, "grains": grains.Presets, "modal": modal.Presets, "organ": organ.Presets,
		"piano": piano.Presets, "pulsar": pulsar.Presets, "shaper": shaper.Presets, "subtractive": subtractive.Presets,
		"supersaw": supersaw.Presets, "vocal": vocal.Presets, "waveguide": waveguide.Presets, "wavetable": wavetable.Presets, "wavesequence": wavesequence.Presets} {
		kinds := map[Category]int{}
		for _, k := range reflect.ValueOf(m).MapKeys() {
			c := Of(synth, k.String())
			if Rank(c) == len(Order) {
				t.Errorf("%s/%s: %q is not in Order", synth, k, c)
			}
			kinds[c]++
		}
		if len(kinds) < 3 && synth != "grains" {
			t.Errorf("%s: only %d kinds: %v", synth, len(kinds), kinds)
		}
	}
}

// the tables of the organ, piano, voice and modal synths name presets that are there
func TestTablesNameRealPresets(t *testing.T) {
	for synth, c := range map[string]struct {
		table  map[string]Category
		preset any
	}{"organ": {organKinds, organ.Presets}, "piano": {pianoKinds, piano.Presets}, "vocal": {vocalKinds, vocal.Presets},
		"wavesequence": {wavesequenceKinds, wavesequence.Presets}} {
		have := map[string]bool{}
		for _, k := range reflect.ValueOf(c.preset).MapKeys() {
			have[k.String()] = true
		}
		for name := range c.table {
			if !have[name] {
				t.Errorf("%s: the table has %q, which is no preset", synth, name)
			}
		}
	}
	for key := range overrides {
		synth, name, _ := strings.Cut(key, "/")
		var m any
		switch synth {
		case "dx":
			m = dx.Presets
		case "shaper":
			m = shaper.Presets
		case "subtractive":
			m = subtractive.Presets
		case "supersaw":
			m = supersaw.Presets
		case "wavetable":
			m = wavetable.Presets
		case "pulsar":
			m = pulsar.Presets
		case "waveguide":
			m = waveguide.Presets
		case "modal":
			m = modal.Presets
		default:
			t.Errorf("override %q: no such synth", key)
			continue
		}
		if !reflect.ValueOf(m).MapIndex(reflect.ValueOf(name)).IsValid() {
			t.Errorf("override %q: no such preset", key)
		}
	}
}

// every preset of the wave sequencer is sorted by hand: the default is for a preset nobody has sorted yet
func TestEveryWavesequencePresetIsSorted(t *testing.T) {
	for name := range wavesequence.Presets {
		if _, ok := wavesequenceKinds[name]; !ok {
			t.Errorf("%s is not in wavesequenceKinds", name)
		}
	}
}
