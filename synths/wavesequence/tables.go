package wavesequence

import (
	"bytes"
	"compress/flate"
	"embed"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/almerlucke/psalm/synths/wavetable"
	"github.com/almerlucke/psalm/synths/wavetable/gen"
)

// A table of a preset is named by a spec:
//
//	"pdSaw"                       a generated table (see gen.Names)
//	"wav:DN Harm.wav"             a wav file of frames of 2048 samples, found in TableDir
//	"wav:DN Harm.wav|golden"      the same, and when the file is not there the generated table after the bar: a preset with a wav table still plays
//	                              (as another sound) where the assets are not
//
// The files are looked for in TableDir; when that is empty, in the directory PSALM_WAVETABLES names; when that is not set either, in assets/wavetables2048
// of the working directory or of one above it, and of the directory of the program and those above it (a program run from anywhere in the repo, a
// test in a package of it, an installed program next to its assets, finds them). TableFound says whether a spec has its file

// The tables the presets use are embedded (tables/*.w16, made by cmd/packtables from assets/wavetables2048: 16 bit samples, deflated, about half of
// the size of the files), so a preset sounds the same wherever it runs and needs no assets. A wav spec is made, in this order, from: a file in TableDir
// (or in the directory PSALM_WAVETABLES names), if one of those is set; the embedded table of that name; a file of the assets, found from the working
// directory up; the generated table after the bar.
//
//go:embed tables/*.w16
var embedded embed.FS

// embeddedTable makes the embedded table of a file name (the name of its file without the ending, in the tables directory), or nil
func embeddedTable(name string) *wavetable.Table {
	stem := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	key := "embedded:" + stem
	wavMu.Lock()
	t, ok := wavCache[key]
	wavMu.Unlock()
	if ok {
		return t
	}
	data, err := embedded.ReadFile("tables/" + stem + ".w16")
	if err != nil {
		return nil
	}
	t, err = unpack(data)
	if err != nil {
		panic("wavesequence: the embedded table " + stem + ": " + err.Error()) // (a broken build, not a thing that can be asked for)
	}
	wavMu.Lock()
	wavCache[key] = t
	wavMu.Unlock()
	return t
}

// unpack makes a table of the bytes of a packed one: deflate of a frame size and a number of frames (16 bit each), and the samples as 16 bit integers
func unpack(data []byte) (*wavetable.Table, error) {
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(data)))
	if err != nil {
		return nil, err
	}
	if len(raw) < 4 {
		return nil, fmt.Errorf("too short")
	}
	frameSize, frames := int(binary.LittleEndian.Uint16(raw[0:])), int(binary.LittleEndian.Uint16(raw[2:]))
	if len(raw) != 4+2*frameSize*frames {
		return nil, fmt.Errorf("%d bytes for %d frames of %d", len(raw), frames, frameSize)
	}
	samples := make([]float32, frameSize*frames)
	for i := range samples {
		samples[i] = float32(int16(binary.LittleEndian.Uint16(raw[4+2*i:]))) / 32767
	}
	return wavetable.NewTable(samples, frameSize)
}

// TableDir is the directory of the wav tables of the presets ("" looks for assets/wavetables2048 from the working directory up)
var TableDir string

// wavFrameSize is the frame size of the wav tables
const wavFrameSize = 2048

var (
	wavMu    sync.Mutex
	wavCache = map[string]*wavetable.Table{} // by the path, so a preset made over and over loads its file once
)

// splitSpec splits a spec into its kind ("wav" or "gen"), what it names and the fallback after the bar
func splitSpec(spec string) (kind, name, fallback string) {
	if rest, ok := strings.CutPrefix(spec, "wav:"); ok {
		name, fallback, _ = strings.Cut(rest, "|")
		return "wav", name, fallback
	}
	return "gen", spec, ""
}

// findWav is the path of a wav table file, or "" when there is none
func findWav(name string) string {
	if !filepath.IsLocal(name) { // (a name in a file from elsewhere stays in the directory of the tables: no "..", no absolute path)
		return ""
	}
	dir := TableDir
	if dir == "" {
		dir = os.Getenv("PSALM_WAVETABLES") // for a program that is not run from the repo (a plugin in a DAW)
	}
	if dir != "" {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		return ""
	}
	var starts []string
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	for _, d := range starts {
		for range 8 {
			root := filepath.Join(d, "assets", "wavetables2048")
			if p := filepath.Join(root, name); fileExists(p) {
				return p
			}
			if es, err := os.ReadDir(root); err == nil { // (a table of a collection: the assets keep them in a folder each)
				for _, e := range es {
					if p := filepath.Join(root, e.Name(), name); e.IsDir() && fileExists(p) {
						return p
					}
				}
			}
			up := filepath.Dir(d)
			if up == d {
				break
			}
			d = up
		}
	}
	return ""
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

// TableFound says whether a spec is made as it names itself: a generated table always, a wav table when it is embedded or its file is found (when neither,
// ResolveTable plays its fallback, a different sound)
func TableFound(spec string) bool {
	kind, name, _ := splitSpec(spec)
	if kind == "gen" {
		return gen.Named(name) != nil
	}
	return (filepath.IsLocal(name) && embeddedTable(name) != nil) || findWav(name) != ""
}

// ResolveTable makes the table a spec names; the error is that of a wav table with no file and no generated table to fall back on, or of a name no
// generator has
func ResolveTable(spec string) (*wavetable.Table, error) {
	kind, name, fallback := splitSpec(spec)
	if kind == "gen" {
		if t := gen.Named(name); t != nil {
			return t, nil
		}
		return nil, fmt.Errorf("wavesequence: no table named %q", name)
	}
	var loadErr error
	file := func() *wavetable.Table { // the file of the name, where the directory is looked in
		path := findWav(name)
		if path == "" {
			return nil
		}
		t, err := loadFile(path)
		if err != nil {
			loadErr = err
		}
		return t
	}
	asked := TableDir != "" || os.Getenv("PSALM_WAVETABLES") != "" // a directory that is asked for comes before the embedded tables
	if asked {
		if t := file(); t != nil {
			return t, nil
		}
		if loadErr != nil { // a file that was put there to be used, and cannot be: not another sound in its place
			return nil, loadErr
		}
	}
	if filepath.IsLocal(name) {
		if t := embeddedTable(name); t != nil {
			return t, nil
		}
	}
	if !asked {
		if t := file(); t != nil {
			return t, nil
		}
	}
	if fallback != "" {
		return ResolveTable(fallback)
	}
	if loadErr != nil {
		return nil, loadErr
	}
	return nil, fmt.Errorf("wavesequence: the table file %q is not embedded and not in %s", name, tableDirName())
}

// loadFile loads a wav table file (once for a file as it is: the table is kept by its path, size and time; tables are read only)
func loadFile(path string) (*wavetable.Table, error) {
	key := path // (by what the file is: a file that is changed is loaded again; the tables, once made, are only read)
	if fi, err := os.Stat(path); err == nil {
		key = fmt.Sprintf("%s|%d|%d", path, fi.Size(), fi.ModTime().UnixNano())
	}
	wavMu.Lock()
	t, ok := wavCache[key]
	wavMu.Unlock()
	if ok {
		return t, nil
	}
	t, err := wavetable.Load(path, wavFrameSize)
	if err != nil {
		return nil, err
	}
	wavMu.Lock()
	wavCache[key] = t
	wavMu.Unlock()
	return t, nil
}

func tableDirName() string {
	if TableDir != "" {
		return TableDir
	}
	return "assets/wavetables2048"
}

// TableLabel is what an editor shows for a spec: the name of the generated table, or the name of the file without its ending
func TableLabel(spec string) string {
	kind, name, _ := splitSpec(spec)
	if kind == "wav" {
		return strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	}
	return name
}
