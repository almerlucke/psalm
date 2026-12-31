package wavesequence

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"

	"github.com/almerlucke/psalm/synths/wavetable"
)

// A preset as a file: Marshal writes a config as JSON, with its tables, and Unmarshal reads it back. A table is saved in one of two ways: by its spec
// (a name of a generated table or a wav file with a fallback, see ResolveTable: small, and it needs the generators or the files where it is loaded),
// or as its samples (the frames as 32 bit floats, 8 KB a frame of 2048: a table of 64 frames is 700 KB of text; it needs nothing where it is loaded,
// and it is how a table that is made or changed in an editor is kept). A file that holds the samples of a table that has a spec keeps the spec too.

// savedVersion is the version of the format
const savedVersion = 1

type savedTable struct {
	Name      string `json:"name,omitempty"`
	Spec      string `json:"spec,omitempty"`      // the table by name
	FrameSize int    `json:"frameSize,omitempty"` // or its samples, as 32 bit floats (base64 in the JSON)
	Samples   []byte `json:"samples,omitempty"`
}

type saved struct {
	Version int          `json:"version"`
	Config  Config       `json:"config"`
	Tables  []savedTable `json:"tables"`
}

// Marshal saves a config. embed keeps the samples of every table in the file, so that it stands alone; without it a table that has a spec is saved by
// its spec (and one that has none, a table made by hand, is saved as its samples in any case)
func Marshal(cfg Config, embed bool) ([]byte, error) {
	s := saved{Version: savedVersion, Config: cfg}
	for i, t := range cfg.Tables {
		st := savedTable{}
		if i < len(cfg.TableNames) {
			st.Name = cfg.TableNames[i]
		}
		named := len(cfg.TableSpecs) == len(cfg.Tables) && cfg.TableSpecs[i] != "" // (specs that do not line up with the tables are not trusted)
		if named {
			st.Spec = cfg.TableSpecs[i] // (kept when the samples are too: the spec is how it is saved by name next time)
		}
		if !named || embed {
			samples := t.Samples()
			st.FrameSize = t.FrameSize()
			st.Samples = make([]byte, 4*len(samples))
			for j, v := range samples {
				binary.LittleEndian.PutUint32(st.Samples[4*j:], math.Float32bits(v))
			}
		}
		s.Tables = append(s.Tables, st)
	}
	return json.MarshalIndent(s, "", " ")
}

// Unmarshal reads a config that Marshal wrote, and makes its tables (a spec that cannot be made is an error: a file that names a wav table with no
// fallback is not played as another sound by surprise)
func Unmarshal(data []byte) (Config, error) {
	var s saved
	if err := json.Unmarshal(data, &s); err != nil {
		return Config{}, err
	}
	if s.Version != savedVersion {
		return Config{}, fmt.Errorf("wavesequence: a preset of version %d, this reads %d", s.Version, savedVersion)
	}
	if len(s.Tables) == 0 {
		return Config{}, fmt.Errorf("wavesequence: a preset with no tables would be silent")
	}
	cfg := s.Config
	cfg.Tables, cfg.TableNames, cfg.TableSpecs = nil, nil, nil
	named := false // (a preset saved with no names has none: an editor numbers the tables)
	for i, st := range s.Tables {
		var t *wavetable.Table
		var err error
		switch {
		case len(st.Samples) > 0 && len(st.Samples)%4 != 0:
			err = fmt.Errorf("its samples are not whole 32 bit values")
		case len(st.Samples) > 0: // (the samples are what was saved: a spec that comes with them is only the name)
			samples := make([]float32, len(st.Samples)/4)
			for j := range samples {
				samples[j] = math.Float32frombits(binary.LittleEndian.Uint32(st.Samples[4*j:]))
			}
			t, err = wavetable.NewTable(samples, st.FrameSize)
		case st.Spec != "":
			t, err = ResolveTable(st.Spec)
		default:
			err = fmt.Errorf("it has neither a spec nor samples")
		}
		if err != nil {
			return Config{}, fmt.Errorf("wavesequence: table %d: %w", i+1, err)
		}
		cfg.Tables = append(cfg.Tables, t)
		cfg.TableNames = append(cfg.TableNames, st.Name)
		cfg.TableSpecs = append(cfg.TableSpecs, st.Spec)
		named = named || st.Name != ""
	}
	if !named {
		cfg.TableNames = nil
	}
	return cfg, nil
}
