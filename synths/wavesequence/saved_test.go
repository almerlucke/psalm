package wavesequence

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/synths/wavetable"
)

// playSame renders a note of a preset the same each time it is asked (the random numbers of a voice come from the environment, seeded)
func playSame(cfg Config) []float64 {
	psalm.PushConfig(psalm.Config{BPM: 100, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	psalm.Seed(1)
	psalm.SetCurrentEnv(psalm.NewEnv(psalm.CurrentStackConfig()))
	v := New(cfg)
	v.Note(1, 1, psalm.Message{"pitch": 50.0, "velocity": 0.8}, psalm.CtrlTick{}, v.Config())
	var out []float64
	for len(out) < int(0.8*testRate) {
		v.Synthesize()
		for _, s := range v.Output(0).Channels[0] {
			out = append(out, float64(s))
		}
	}
	return out
}

func maxDiff(a, b []float64) float64 {
	if len(a) != len(b) {
		return math.Inf(1)
	}
	m := 0.0
	for i := range a {
		m = math.Max(m, math.Abs(a[i]-b[i]))
	}
	return m
}

// a preset saved by the names of its tables and read back is the same preset: the same settings (what an editor shows), the same sound
func TestSavedByNames(t *testing.T) {
	var names []string
	for n := range Presets {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		cfg := Presets[n]()
		data, err := Marshal(cfg, false)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if len(data) > 60000 {
			t.Errorf("%s: %d bytes for a preset saved by the names of its tables", n, len(data))
		}
		got, err := Unmarshal(data)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if !reflect.DeepEqual(Describe(cfg), Describe(got)) {
			t.Errorf("%s: the settings are not the same after saving", n)
		}
		if d := maxDiff(playSame(cfg), playSame(got)); d != 0 {
			t.Errorf("%s: the sound is not the same after saving (%g)", n, d)
		}
	}
}

// a preset that holds its tables is the same sound where there are no generators for them, and a table made by hand is held whatever is asked
func TestSavedWithTables(t *testing.T) {
	cfg := Presets["vsMorphPad"]()
	data, err := Marshal(cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"samples"`) {
		t.Errorf("a preset saved with its tables does not hold them")
	}
	withTableDir(t, t.TempDir()) // no files to be had: what is read is what was held
	got, err := Unmarshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tables) != len(cfg.Tables) || got.Tables[0].NumFrames() != cfg.Tables[0].NumFrames() {
		t.Fatalf("%d tables of %d frames after saving, want %d of %d", len(got.Tables), got.Tables[0].NumFrames(), len(cfg.Tables), cfg.Tables[0].NumFrames())
	}
	if d := maxDiff(playSame(cfg), playSame(got)); d > 2e-3 {
		t.Errorf("the sound is not the same with the tables held: %g apart", d)
	}
	// read back, it still knows its names: saved again by name it is small
	small, err := Marshal(got, false)
	if err != nil || len(small) > 60000 || len(small) >= len(data)/10 {
		t.Errorf("a preset that was held, saved by name: %d bytes of %d (%v)", len(small), len(data), err)
	}
	// a table with no spec is held in any case
	hand := plain(S(0, 0, 0, 4, 0))
	hand.Tables = hand.Tables[:1]
	data, err = Marshal(hand, false)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Unmarshal(data)
	if err != nil || len(back.Tables) != 1 {
		t.Fatalf("a table made by hand: %v", err)
	}
	if d := maxDiff(playSame(hand), playSame(back)); d > 2e-3 {
		t.Errorf("a table made by hand is not the same: %g apart", d)
	}
}

func TestSavedErrors(t *testing.T) {
	good, _ := Marshal(Presets["churchBell"](), false)
	for name, edit := range map[string]func(string) string{
		"a version that is not this one": func(s string) string { return strings.Replace(s, `"version": 1`, `"version": 9`, 1) },
		"a table that is not there":      func(s string) string { return strings.Replace(s, `"spec": "bell"`, `"spec": "noSuchTable"`, 1) },
		"a table that is nothing":        func(s string) string { return strings.Replace(s, `"spec": "bell"`, `"spec": ""`, 1) },
		"not JSON":                       func(s string) string { return s[:len(s)/2] },
	} {
		if _, err := Unmarshal([]byte(edit(string(good)))); err == nil {
			t.Errorf("%s is not an error", name)
		}
	}
	// samples that are not whole numbers
	if _, err := Unmarshal([]byte(`{"version":1,"config":{},"tables":[{"frameSize":64,"samples":"AAAA"}]}`)); err == nil {
		t.Errorf("samples of 3 bytes are not an error")
	}
}

// tables that an editor sends are not the tables the specs name: a preset saved after it holds them (and not the old ones by name)
func TestSavedAfterTheTablesChange(t *testing.T) {
	v := New(Presets["churchBell"]())
	hand := wavetable.FromFunc(3, 2048, func(pos, phase float64) float64 { return math.Sin(2*math.Pi*phase) * (1 - pos*0.5) })
	v.ReceiveMessage(psalm.Message{"tables": []*wavetable.Table{hand, hand}}) // (as many as the preset has: the specs would line up, but name other tables)
	data, err := Marshal(v.cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Unmarshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Tables) != 2 || back.Tables[0].NumFrames() != 3 {
		t.Fatalf("the tables an editor sent are not what was saved: %d tables of %d frames", len(back.Tables), back.Tables[0].NumFrames())
	}
	// and specs that do not line up with the tables are not trusted
	cfg := Presets["churchBell"]()
	cfg.Tables = append(cfg.Tables, hand)
	data, _ = Marshal(cfg, false)
	if back, err := Unmarshal(data); err != nil || len(back.Tables) != 3 || back.Tables[2].NumFrames() != 3 {
		t.Errorf("a table more than the specs: %v", err)
	}
}

// a spec from a file goes nowhere but the directory of the tables
func TestSpecStaysInTheTableDir(t *testing.T) {
	dir := t.TempDir()
	src, err := os.ReadFile(findWavIn(t, "DN Harm.wav"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Outside.wav"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(dir, "tables")
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inner, "Inside.wav"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	withTableDir(t, inner)
	if _, err := ResolveTable("wav:Inside.wav"); err != nil {
		t.Errorf("a file in the directory: %v", err)
	}
	for _, spec := range []string{"wav:../Outside.wav", "wav:" + filepath.Join(dir, "Outside.wav"), "wav:sub/../../Outside.wav"} {
		if _, err := ResolveTable(spec); err == nil {
			t.Errorf("%q reaches a file outside the directory of the tables", spec)
		}
		if TableFound(spec) {
			t.Errorf("%q is found", spec)
		}
	}
	if !TableFound("pdSaw") || TableFound("noSuchTable") || !TableFound("wav:Inside.wav|pdSaw") {
		t.Errorf("TableFound is wrong for a generated table, a missing one or a file")
	}
	t.Setenv("PSALM_WAVETABLES", dir)
	withTableDir(t, "")
	if _, err := ResolveTable("wav:Outside.wav"); err != nil {
		t.Errorf("a file in the directory the environment names: %v", err)
	}
}

// a preset with no names reads back with none (an editor numbers the tables), and a file with no tables is an error
func TestSavedNamesAndNoTables(t *testing.T) {
	hand := plain(S(0, 0, 0, 4, 0))
	hand.TableNames = nil
	data, err := Marshal(hand, false)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Unmarshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if back.TableNames != nil {
		t.Errorf("names %q for tables that had none", back.TableNames)
	}
	for _, p := range Describe(back).Params {
		if p.Key == "step1table" {
			for _, o := range p.Options {
				if o == "" {
					t.Errorf("a blank choice of a table")
				}
			}
		}
	}
	if _, err := Unmarshal([]byte(`{"version":1,"config":{}}`)); err == nil {
		t.Errorf("a preset with no tables is not an error")
	}
	// an empty label is numbered in the editor too
	hand.TableNames = []string{"", ""}
	d := Describe(hand)
	for _, p := range d.Params {
		for _, o := range p.Options {
			if o == "" {
				t.Errorf("%s: a blank choice", p.Key)
			}
		}
	}
}

// tables that are sent have no names of the old ones
func TestTablesMessageClearsNames(t *testing.T) {
	v := New(Presets["churchBell"]())
	if len(v.cfg.TableNames) != 2 {
		t.Fatalf("names %q", v.cfg.TableNames)
	}
	hand := wavetable.FromFunc(2, 2048, func(pos, phase float64) float64 { return math.Sin(2 * math.Pi * phase) })
	v.ReceiveMessage(psalm.Message{"tables": []*wavetable.Table{hand, hand}})
	if v.cfg.TableNames != nil {
		t.Errorf("the names of the old tables stay: %q", v.cfg.TableNames)
	}
}
