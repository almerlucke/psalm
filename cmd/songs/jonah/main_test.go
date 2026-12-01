package main

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/midi"
	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher"
	"github.com/almerlucke/psalm/modules/controls/panel/patcher/catalog"
)

// the short notation of a bar: a note with a number is that many steps, a bar is sixteen
func TestBarNotation(t *testing.T) {
	if got := B("D4:3 . G4:2 .:10"); got != "D4 - - . G4 - . . . . . . . . . ." {
		t.Fatalf("a bar: %q", got)
	}
	for _, bad := range []string{"D4:3", "D4:20", "D4:x .:15"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%q is not a bar of sixteen steps", bad)
				}
			}()
			B(bad)
		}()
	}
	// every bar of every scene is sixteen steps (the scenes would not have been made otherwise): the lists of bars are as long as they say
	for _, sc := range scenes {
		for _, p := range sc.Parts {
			if lines, ok := p.V["lines"].([]string); ok {
				for _, l := range lines {
					if n := len(strings.Fields(l)); n != 16 {
						t.Errorf("%s %s: a bar of %d steps: %q", sc.Name, p.Name, n, l)
					}
				}
			}
		}
	}
}

// every scene plays, at a fast tempo: no script says it went wrong (a note that is not a note, a chord that is not a chord, a bar that is not sixteen
// steps), and every scene sounds
func TestScenesPlay(t *testing.T) {
	if testing.Short() {
		t.Skip("plays five scenes")
	}
	if err := os.Chdir("../../.."); err != nil {
		t.Fatal(err)
	}
	speedup = 4
	defer func() { speedup = 1 }()
	for _, sc := range scenes {
		bpm := sc.BPM * speedup
		psalm.PushConfig(psalm.Config{BPM: bpm, PPQ: 240, SampleRate: 44100, BufferSize: 256})
		psalm.Seed(1)
		p := psalm.New(nil)
		pt := patcher.New(p, panel.New(p, "Test"), "Patch", catalog.Kinds(catalog.Config{Input: midi.NewQueue()}))
		ids, err := buildPatch(pt, sc)
		if err != nil {
			psalm.PopConfig()
			t.Fatalf("%s: %v", sc.Name, err)
		}
		p.Out(pt.Out())
		buffers := int(sc.loopSeconds() * speedup / 4 * 44100 / 256 * 4 / speedup) // the loop, at the tempo it is played at
		var peak, energy float64
		for range buffers {
			p.ResetRun()
			p.Run()
			for _, v := range pt.Out().Output(0).Channels[0] {
				peak = max(peak, math.Abs(float64(v)))
				energy += float64(v) * float64(v)
			}
		}
		for i, id := range ids.scripts {
			if st := pt.Status(id); strings.HasPrefix(st, "error") {
				t.Errorf("%s, part %s: %s", sc.Name, sc.Parts[i].Name, st)
			}
		}
		if peak < 0.01 || peak > 1.5 || math.IsNaN(energy) {
			t.Errorf("%s: peak %v", sc.Name, peak)
		}
		p.Close()
		psalm.PopConfig()
	}
}

// the loop that is cut out of two rounds: as long as asked, the second round in it, and the beginning the continuation of the end
func TestCutLoop(t *testing.T) {
	const n, over, ch = 100, 10, 2 // frames of a loop, of the blend, channels
	// a file of floats with a ramp that does not repeat: frame i has the value i
	var data []byte
	for i := 0; i < 2*n+over+20; i++ {
		for c := 0; c < ch; c++ {
			data = binary.LittleEndian.AppendUint32(data, math.Float32bits(float32(i)))
		}
	}
	fmtChunk := make([]byte, 16)
	binary.LittleEndian.PutUint16(fmtChunk[0:], 3)
	binary.LittleEndian.PutUint16(fmtChunk[2:], ch)
	binary.LittleEndian.PutUint32(fmtChunk[4:], 44100)
	binary.LittleEndian.PutUint16(fmtChunk[12:], ch*4)
	binary.LittleEndian.PutUint16(fmtChunk[14:], 32)
	wav := []byte("RIFF")
	wav = binary.LittleEndian.AppendUint32(wav, uint32(4+8+16+8+len(data)))
	wav = append(wav, "WAVEfmt "...)
	wav = binary.LittleEndian.AppendUint32(wav, 16)
	wav = append(wav, fmtChunk...)
	wav = append(wav, "data"...)
	wav = binary.LittleEndian.AppendUint32(wav, uint32(len(data)))
	wav = append(wav, data...)
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "a.wav"), filepath.Join(dir, "b.wav")
	if err := os.WriteFile(src, wav, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cutLoop(src, dst, n, over); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	// the loop points are in the file: a smpl chunk, one loop, the first frame to the last, for ever
	i := strings.Index(string(b), "smpl")
	if i < 0 {
		t.Fatal("no loop points in the file")
	}
	loop := b[i+8+36:]
	if loops := binary.LittleEndian.Uint32(b[i+8+28:]); loops != 1 || binary.LittleEndian.Uint32(loop[8:]) != 0 || binary.LittleEndian.Uint32(loop[12:]) != n-1 || binary.LittleEndian.Uint32(loop[20:]) != 0 {
		t.Fatalf("the loop of the file: %d loops, from %d to %d, %d plays", loops, binary.LittleEndian.Uint32(loop[8:]), binary.LittleEndian.Uint32(loop[12:]), binary.LittleEndian.Uint32(loop[20:]))
	}
	d := strings.Index(string(b), "data")
	out := b[d+8:]
	if len(out) != n*ch*4 {
		t.Fatalf("the loop is %d bytes, %d frames asked", len(out), n)
	}
	at := func(i int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(out[i*ch*4:])) }
	if at(0) != float32(2*n) {
		t.Fatalf("the loop begins where the end would go on: %v, not %v", at(0), 2*n)
	}
	for _, i := range []int{over, 50, n - 1} {
		if at(i) != float32(n+i) {
			t.Fatalf("frame %d of the loop is the second round: %v, not %v", i, at(i), n+i)
		}
	}
	if mid := at(5); !(mid > float32(n+5) && mid < float32(2*n+5)) {
		t.Fatalf("the blend is between the two: %v", mid)
	}
}
