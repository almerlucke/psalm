package sweep

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/synths/dx"
	"github.com/almerlucke/psalm/synths/modal"
	"github.com/almerlucke/psalm/synths/organ"
	"github.com/almerlucke/psalm/synths/piano"
	"github.com/almerlucke/psalm/synths/pulsar"
	"github.com/almerlucke/psalm/synths/shaper"
	"github.com/almerlucke/psalm/synths/subtractive"
	"github.com/almerlucke/psalm/synths/supersaw"
	"github.com/almerlucke/psalm/synths/vocal"
	"github.com/almerlucke/psalm/synths/waveguide"
	"github.com/almerlucke/psalm/synths/wavetable"
	"github.com/almerlucke/psalm/synths/wavetable/gen"
)

// The settings of a preset are changed one at a time (every bool flipped, every number a step up
// and down, halved and doubled) and a few at once, to see that the options sound the same in runs
// of any length, not only the presets as they are.

// family is a kind of synth, with its presets
type family struct {
	name    string
	presets []string
	config  func(preset string) any
	build   func(cfg any) psalm.Modular
}

func familyOf[C any](name string, presets map[string]func() C, build func(C) psalm.Modular) family {
	all := names(presets)
	var pick []string
	for _, i := range []int{0, len(all) / 2, len(all) - 1} { // the first, one from the middle and the last
		if len(pick) == 0 || all[i] != pick[len(pick)-1] {
			pick = append(pick, all[i])
		}
	}
	return family{name, pick, func(p string) any { return presets[p]() }, func(cfg any) psalm.Modular { return build(cfg.(C)) }}
}

func families() []family {
	table := gen.Brightness(32)
	wt := map[string]func() wavetable.Config{}
	for n, f := range wavetable.Presets {
		wt[n] = func() wavetable.Config { return f(table) }
	}
	return []family{
		familyOf("subtractive", subtractive.Presets, func(c subtractive.Config) psalm.Modular { return subtractive.NewPoly(c, 4) }),
		familyOf("waveguide", waveguide.Presets, func(c waveguide.Config) psalm.Modular { return waveguide.NewPoly(c, 4) }),
		familyOf("shaper", shaper.Presets, func(c shaper.Config) psalm.Modular { return shaper.NewPoly(c, 4) }),
		familyOf("pulsar", pulsar.Presets, func(c pulsar.Config) psalm.Modular { return pulsar.NewPoly(c, 4) }),
		familyOf("dx", dx.Presets, func(c dx.Patch) psalm.Modular { return dx.NewPoly(c, 4, 2) }),
		familyOf("wavetable", wt, func(c wavetable.Config) psalm.Modular { return wavetable.NewPoly(c, 4) }),
		familyOf("modal", modal.Presets, func(c modal.Config) psalm.Modular { return modal.NewPoly(c, 4) }),
		familyOf("vocal", vocal.Presets, func(c vocal.Config) psalm.Modular { return vocal.NewPoly(c, 4) }),
		familyOf("supersaw", supersaw.Presets, func(c supersaw.Config) psalm.Modular { return supersaw.NewPoly(c, 4) }),
		familyOf("organ", organ.Presets, func(c organ.Config) psalm.Modular { return organ.New(c) }),
		familyOf("piano", piano.Presets, func(c piano.Config) psalm.Modular { return piano.NewPoly(c, 4) }),
	}
}

// clone copies a value, with the slices and arrays in it (a preset must not share them)
func clone(v reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()
	out.Set(v)
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				out.Field(i).Set(clone(v.Field(i)))
			}
		}
	case reflect.Slice:
		if !v.IsNil() {
			s := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
			for i := range v.Len() {
				s.Index(i).Set(clone(v.Index(i)))
			}
			out.Set(s)
		}
	case reflect.Array:
		for i := range v.Len() {
			out.Index(i).Set(clone(v.Index(i)))
		}
	}
	return out
}

// leaf is a setting somewhere in a config: the steps (a field, an element) to it
type leaf struct {
	path []int
	name string
}

// leaves lists the bools and numbers in a config (the first elements of lists)
func leaves(v reflect.Value, path []int, name string, out *[]leaf) {
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			if f := v.Type().Field(i); f.IsExported() {
				leaves(v.Field(i), append(path[:len(path):len(path)], i), name+"."+f.Name, out)
			}
		}
	case reflect.Array, reflect.Slice:
		for i := range min(v.Len(), 8) {
			leaves(v.Index(i), append(path[:len(path):len(path)], i), fmt.Sprintf("%s[%d]", name, i), out)
		}
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		*out = append(*out, leaf{path, name})
	}
}

func at(v reflect.Value, path []int) reflect.Value {
	for _, i := range path {
		if v.Kind() == reflect.Struct {
			v = v.Field(i)
		} else {
			v = v.Index(i)
		}
	}
	return v
}

// variants is how many changes of a setting there are, and set makes one of them
const variants = 4

func set(v reflect.Value, variant int) bool {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		x := v.Int()
		y := []int64{x + 1, max(x-1, 0), x * 2, x / 2}[variant]
		if v.OverflowInt(y) {
			return false // not a value of the type
		}
		v.SetInt(y)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		x := v.Uint()
		y := []uint64{x + 1, max(x, 1) - 1, x * 2, x / 2}[variant]
		if v.OverflowUint(y) {
			return false
		}
		v.SetUint(y)
	case reflect.Float32, reflect.Float64:
		x := v.Float()
		if x == 0 {
			v.SetFloat([]float64{0.25, 0.5, 1, 0.75}[variant])
		} else {
			v.SetFloat([]float64{x * 0.5, x * 2, x * 0.75, x * 1.5}[variant])
		}
	}
	return true
}

func TestOptionsDoNotDependOnTheRuns(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a while")
	}
	rng := rand.New(rand.NewSource(7))
	for _, f := range families() {
		bad, total, refused := 0, 0, 0
		report := func(label string, cfg any) {
			total++
			switch msg := check(synth{label, func() psalm.Modular { return f.build(cfg) }}); {
			case strings.HasPrefix(msg, invalid): // a value the synth does not take (an out of range choice): it is the same in all runs
				refused++
				t.Logf("%s: %s", label, msg)
			case msg != "":
				bad++
				t.Errorf("%s: %s", label, msg)
			}
		}
		for _, preset := range f.presets {
			base := reflect.ValueOf(f.config(preset))
			var all []leaf
			leaves(base, nil, "", &all)
			for _, l := range all { // one setting at a time
				for variant := range variants {
					c := clone(base)
					if !set(at(c, l.path), variant) || reflect.DeepEqual(c.Interface(), base.Interface()) {
						continue
					}
					report(fmt.Sprintf("%s/%s%s#%d", f.name, preset, l.name, variant), c.Interface())
				}
			}
			if len(all) == 0 {
				continue
			}
			for k := range 40 { // some at once
				c := clone(base)
				var label string
				for range 3 + rng.Intn(4) {
					l := all[rng.Intn(len(all))]
					v := rng.Intn(variants)
					if !set(at(c, l.path), v) {
						continue
					}
					label += fmt.Sprintf(" %s#%d", l.name, v)
				}
				report(fmt.Sprintf("%s/%s many %d:%s", f.name, preset, k, label), c.Interface())
			}
		}
		t.Logf("%s: %d configs, %d differ, %d not taken", f.name, total, bad, refused)
		if refused*100 > total { // a crash that all runs share is not to hide as a value not taken
			t.Errorf("%s: %d of %d configs are not taken: too many to be choices out of range", f.name, refused, total)
		}
	}
}
