package wavesequence

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/almerlucke/psalm/synths/wavetable"
)

// withTableDir points the wav tables at a directory for a test
func withTableDir(t *testing.T, dir string) {
	old := TableDir
	TableDir = dir
	t.Cleanup(func() { TableDir = old })
}

// the order a wav spec is made in: a directory that is asked for, the embedded table, the assets, the fallback
func TestResolveTable(t *testing.T) {
	if tb, err := ResolveTable("pdSaw"); err != nil || tb == nil {
		t.Errorf("a generated table: %v", err)
	}
	if _, err := ResolveTable("noSuchTable"); err == nil {
		t.Errorf("a name no generator has is not an error")
	}
	// an embedded table needs no file: here is no directory with any
	withTableDir(t, t.TempDir())
	emb, err := ResolveTable("wav:DN Harm.wav")
	if err != nil || emb.NumFrames() != 256 || emb.FrameSize() != 2048 {
		t.Fatalf("an embedded table: %v", err)
	}
	if again, _ := ResolveTable("wav:DN Harm.wav|pdSaw"); again != emb {
		t.Errorf("an embedded table made twice is two tables")
	}
	if !TableFound("wav:DN Harm.wav") || TableFound("wav:Nothing Like It.wav") {
		t.Errorf("TableFound is wrong for an embedded table and one that is not")
	}
	// one that is not embedded and has no file: the fallback, or an error
	fb, err := ResolveTable("wav:Nothing Like It.wav|pdSaw")
	if err != nil || fb.NumFrames() == 256 {
		t.Errorf("no file: the fallback was not used (%v)", err)
	}
	if _, err := ResolveTable("wav:Nothing Like It.wav"); err == nil {
		t.Errorf("no file and no fallback is not an error")
	}
	if _, err := ResolveTable("wav:Nothing Like It.wav|noSuchTable"); err == nil {
		t.Errorf("a fallback no generator has is not an error")
	}
	// a file in the directory that is asked for, and, of the same name as an embedded table, before it
	other, err := os.ReadFile(findWavIn(t, "KaossDrum2.wav"))
	if err != nil {
		t.Skip("no assets/wavetables2048 here")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Mine.wav"), other, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "DN Harm.wav"), other, 0o644); err != nil {
		t.Fatal(err)
	}
	withTableDir(t, dir)
	if mine, err := ResolveTable("wav:Mine.wav"); err != nil || mine.NumFrames() != 64 {
		t.Errorf("a file in TableDir: %v", err)
	}
	if first, err := ResolveTable("wav:DN Harm.wav"); err != nil || first.NumFrames() != 64 {
		t.Errorf("a file of the name of an embedded table, in the directory that is asked for, does not come first (%v)", err)
	}
}

// the embedded tables are the tables of the assets (16 bit, deflated): read at every place they are the same within a thousandth
func TestEmbeddedTablesAreTheFiles(t *testing.T) {
	entries, err := embedded.ReadDir("tables")
	if err != nil || len(entries) < 7 {
		t.Fatalf("%d embedded tables (%v)", len(entries), err)
	}
	for _, e := range entries {
		stem := strings.TrimSuffix(e.Name(), ".w16")
		emb := embeddedTable(stem)
		if emb == nil {
			t.Errorf("%s is not made", stem)
			continue
		}
		path := findWavIn(t, stem+".wav")
		file, err := wavetable.Load(path, 2048)
		if err != nil {
			t.Errorf("%s: %v", stem, err)
			continue
		}
		if emb.NumFrames() != file.NumFrames() {
			t.Errorf("%s: %d frames, the file has %d", stem, emb.NumFrames(), file.NumFrames())
			continue
		}
		worst := 0.0
		for _, pos := range []float64{0, 0.13, 0.5, 0.81, 1} {
			for _, inc := range []float64{0.002, 0.02} {
				for k := range 64 {
					ph := float64(k) / 64
					worst = math.Max(worst, math.Abs(emb.Sample(ph, pos, inc)-file.Sample(ph, pos, inc)))
				}
			}
		}
		if worst > 1e-3 {
			t.Errorf("%s: the embedded table is %g from the file", stem, worst)
		}
	}
}

// every wav table a preset names is embedded (a preset needs no assets), and every embedded table is used by a preset
func TestPresetsNeedNoAssets(t *testing.T) {
	used := map[string]bool{}
	for n, f := range Presets {
		for _, spec := range f().TableSpecs {
			kind, name, _ := splitSpec(spec)
			if kind != "wav" {
				continue
			}
			stem := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
			used[stem] = true
			if embeddedTable(name) == nil {
				t.Errorf("%s: the table %s is not embedded", n, name)
			}
		}
	}
	entries, _ := embedded.ReadDir("tables")
	for _, e := range entries {
		if stem := strings.TrimSuffix(e.Name(), ".w16"); !used[stem] {
			t.Errorf("the embedded table %s is used by no preset", stem)
		}
	}
}

// findWavIn finds a table file where the assets are (TableDir aside)
func findWavIn(t *testing.T, name string) string {
	t.Helper()
	old := TableDir
	TableDir = ""
	p := findWav(name)
	TableDir = old
	if p == "" {
		t.Skip("no assets/wavetables2048 here")
	}
	return p
}

func TestTableLabel(t *testing.T) {
	for spec, want := range map[string]string{"pdSaw": "pdSaw", "wav:DN Harm.wav": "DN Harm", "wav:Sub/Dir File.wav|golden": "Dir File"} {
		if got := TableLabel(spec); got != want {
			t.Errorf("%q is labelled %q, want %q", spec, got, want)
		}
	}
}

// the presets that have wav tables sound the same where there are no files (they are embedded)
func TestWavPresetsSoundTheSameWithoutFiles(t *testing.T) {
	names := []string{"icarusBellFigure", "foldSweepBass", "vsMorphPad", "harmBloomPad", "pulsePhaseLead", "terraBendPluck"}
	with := map[string][]float64{}
	for _, n := range names {
		with[n] = playSame(Presets[n]())
	}
	withTableDir(t, t.TempDir())
	for _, n := range names {
		cfg := Presets[n]()
		if len(cfg.Tables) == 0 || len(cfg.TableNames) != len(cfg.Tables) || len(cfg.TableSpecs) != len(cfg.Tables) {
			t.Errorf("%s: %d tables, %d names, %d specs", n, len(cfg.Tables), len(cfg.TableNames), len(cfg.TableSpecs))
		}
		got := playSame(cfg)
		if rms(got) < 1e-3 {
			t.Errorf("%s is silent without the files", n)
		}
		if d := maxDiff(with[n], got); d != 0 {
			t.Errorf("%s: the sound is not the same without the files (%g)", n, d)
		}
	}
}

// a file in the directory that is asked for that cannot be loaded is an error, not the embedded table in its place; a file that is changed is loaded again
func TestAskedFileThatFails(t *testing.T) {
	dir := t.TempDir()
	withTableDir(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "DN Harm.wav"), []byte("not a wav"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveTable("wav:DN Harm.wav"); err == nil {
		t.Errorf("a broken file where the tables are asked for is the embedded table")
	}
	src, err := os.ReadFile(findWavIn(t, "KaossDrum2.wav"))
	if err != nil {
		t.Skip("no assets")
	}
	path := filepath.Join(dir, "Changing.wav")
	if err := os.WriteFile(path, src, 0o644); err != nil {
		t.Fatal(err)
	}
	first, err := ResolveTable("wav:Changing.wav")
	if err != nil || first.NumFrames() != 64 {
		t.Fatalf("%v", err)
	}
	other, err := os.ReadFile(findWavIn(t, "Add Synth3 Icarus.wav"))
	if err != nil {
		t.Skip("no assets")
	}
	if err := os.WriteFile(path, other, 0o644); err != nil {
		t.Fatal(err)
	}
	second, err := ResolveTable("wav:Changing.wav")
	if err != nil || second == first {
		t.Errorf("a file that was changed is the table it was (%v)", err)
	}
}

// a table of a collection of the assets is found by its file name alone, as the presets name them
func TestAssetsCollectionsAreSearched(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "assets", "wavetables2048", "Some Collection")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.wav"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	old, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	withTableDir(t, "")
	t.Setenv("PSALM_WAVETABLES", "")
	if got := findWav("x.wav"); got == "" {
		t.Errorf("a file in a collection of the assets is not found")
	}
	if got := findWav("../x.wav"); got != "" {
		t.Errorf("a name that leaves the tables is found: %s", got)
	}
}
