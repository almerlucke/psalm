// packtables measures and writes the wav tables that the wave sequence presets embed (synths/wavesequence/tables): 16 bit samples of the files of
// assets/wavetables2048, deflated, with every second frame left out of a table where that costs less than 0.2% (rms). Run from the repo root:
//
//	go run ./cmd/packtables          the sizes and errors
//	go run ./cmd/packtables write    and write the files
package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/almerlucke/psalm/synths/wavetable"
)

// files are the tables (in assets/wavetables2048, with the folder of their collection): what a preset names by the name of the file alone ("wav:Pipe1.wav")
var files = []string{
	"Melda CustumWave3 IcarusBell.wav", "Add Bell.wav", "OPFoldFMFB.wav", "VS Morph3.wav", "DN Harm.wav", "MS 20 Pulse2 PS1.wav", "Terra Bend+PD IcarusDenoise.wav",
	"Karplus Strong[2048-44.1khz-32bit]/StringCp1.wav", "Karplus Strong[2048-44.1khz-32bit]/Pipe1.wav",
	"Prophet VS[2048-44.1khz-32bit]/VS VMorph2.wav", "Prophet VS[2048-44.1khz-32bit]/VS VMorph5.wav",
	"Additive Synth[2048-44.1khz-32bit]/Add Synth5 IcarusBell.wav", "Additive Synth[2048-44.1khz-32bit]/Add Synth2.wav",
	"Random Spectrum[2048-44.1khz-32bit]/RandomFFT3.wav", "Random Spectrum[2048-44.1khz-32bit]/Random Spectrum2.wav",
	"K-Devicees Terra[2048-44.1khz-32bit]/Terra Bend1.wav", "K-Devicees Terra[2048-44.1khz-32bit]/Terra CpxMod2.wav",
	"Softbe Modular[2048-44.1khz-32bit]/259E-G5.wav",
}

func pack(samples []float32, frameSize, keep int) ([]byte, error) {
	n := len(samples) / frameSize
	var raw bytes.Buffer
	var head [4]byte
	binary.LittleEndian.PutUint16(head[0:], uint16(frameSize))
	binary.LittleEndian.PutUint16(head[2:], uint16((n+keep-1)/keep))
	raw.Write(head[:])
	for f := 0; f < n; f += keep {
		for _, v := range samples[f*frameSize : (f+1)*frameSize] {
			var b [2]byte
			binary.LittleEndian.PutUint16(b[:], uint16(int16(math.Round(float64(v)*32767))))
			raw.Write(b[:])
		}
	}
	var out bytes.Buffer
	w, err := flate.NewWriter(&out, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(raw.Bytes()); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "packtables:", err)
	os.Exit(1)
}

// measure is the error of reading a table between the frames that are kept (every keep-th) against all of them, with the 16 bit rounding
func measure(s []float32, n, keep int) (worst, sum float64, cnt int) {
	for fr := 0; fr < n; fr++ {
		lo := fr / keep * keep
		hi := min(lo+keep, n-1)
		w := float64(fr-lo) / float64(keep)
		for i := 0; i < 2048; i += 7 {
			q := func(f int) float64 { return math.Round(float64(s[f*2048+i])*32767) / 32767 }
			b := q(lo)
			if hi != lo && hi/keep*keep == hi {
				b = q(lo)*(1-w) + q(hi)*w
			}
			d := math.Abs(float64(s[fr*2048+i]) - b)
			worst = math.Max(worst, d)
			sum += d * d
			cnt++
		}
	}
	return
}

func main() {
	write := len(os.Args) > 1 && os.Args[1] == "write"
	total := 0
	for _, f := range files {
		t, err := wavetable.Load(filepath.Join("assets/wavetables2048", f), 2048)
		if err != nil {
			fail(fmt.Errorf("%v (run it from the root of the repo, where assets/ is)", err))
		}
		s := t.Samples()
		n := t.NumFrames()
		// every second frame is left out when what is read back between the frames kept is within 0.2% (rms) of the original
		keep := 1
		var data []byte
		var worst, sum float64
		var cnt int
		for _, try := range []int{2, 1} {
			if try == 2 && n < 200 {
				continue
			}
			keep = try
			worst, sum, cnt = measure(s, n, keep)
			if math.Sqrt(sum/float64(cnt)) < 0.002 {
				break
			}
		}
		data, err = pack(s, 2048, keep)
		if err != nil {
			fail(err)
		}
		fmt.Printf("%-52s %3d frames keep 1 in %d: %6d KB (was %5d KB), worst error %.4f, rms error %.5f\n", f, n, keep, len(data)/1024, n*2048*4/1024, worst, math.Sqrt(sum/float64(cnt)))
		total += len(data)
		if write {
			if err := os.MkdirAll("synths/wavesequence/tables", 0o755); err != nil {
				fail(err)
			}
			if err := os.WriteFile(filepath.Join("synths/wavesequence/tables", strings.TrimSuffix(filepath.Base(f), ".wav")+".w16"), data, 0o644); err != nil {
				fail(err)
			}
		}
	}
	fmt.Printf("total %d KB\n", total/1024)
}
