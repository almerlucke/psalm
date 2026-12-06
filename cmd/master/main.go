// Master: mastering of a finished render, offline. A multiband compressor (four bands over Linkwitz-Riley crossovers, each with its own compression, saturation and width), a bus compressor
// over the sum, a tone stage in front, and a limiter that looks ahead for the true peak, with a loudness it aims at (BS.1770-4: the gains are found by trying them, a few passes, until the
// file measures what the preset asks). The presets are for the ways a master is heard (the streaming services, a CD, the club, broadcast, a podcast, a game's music and its sound effects,
// small speakers, a record) and for the character it is given (glue, warm, open, punch, tight bass, tame, wide, mono). The thresholds are not in dB of the file: they are relative to the
// average level of each band, measured first, so a preset does the same to a quiet file and a loud one.
//
// A file that loops (it has a loop in its smpl chunk that spans it) is mastered as a ring (its own end before its beginning and its beginning after its end), so the seam stays whole, and the
// loop points are written back.
//
//	go run ./cmd/master -list                                      the presets
//	go run ./cmd/master -analyze song.wav                          loudness, range, true peak, the level of the bands
//	go run ./cmd/master -suggest song.wav                          which presets fit it, and why (what it is, how loud, where the energy is, how wide)
//	go run ./cmd/master -preset auto song.wav                      the first of those
//	go run ./cmd/master -preset streaming song.wav                 song-streaming.wav next to it
//	go run ./cmd/master -preset game-music -o out/music.wav in.wav one file, named
//	go run ./cmd/master -preset glue -dir mastered a.wav b.wav     several files into a folder
//	go run ./cmd/master -all -dir mastered song.wav                every preset of the list, to compare (-match -14 brings them all to one loudness)
//	go run ./cmd/master -preset loud -target -10 -ceiling -0.5 song.wav       what a preset says, said otherwise
//	go run ./cmd/master -preset safe -peak -1 sfx.wav              a peak normalize: one gain, the true peak at -1 dBTP, nothing else touched (any preset can be peak normalized: it replaces the loudness target and the limiter)
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	list := flag.Bool("list", false, "list the presets")
	analyze := flag.Bool("analyze", false, "print what the meters say of the files and stop")
	suggest := flag.Bool("suggest", false, "measure the files and say which presets fit them, and why, and stop")
	presetName := flag.String("preset", "streaming", "the preset (see -list); auto takes the first of what -suggest says")
	all := flag.Bool("all", false, "every preset, one file each")
	out := flag.String("o", "", "the file to write (for one input)")
	dir := flag.String("dir", "", "the folder to write to (the file is named name-preset.wav; the folder of the input by default)")
	targetFlag := flag.Float64("target", 0, "LUFS to go for, instead of the preset's (the loudest 300 ms for the presets that measure so)")
	match := flag.Float64("match", 0, "with -all: LUFS every preset goes for (to hear them at the same loudness)")
	ceilingFlag := flag.Float64("ceiling", -1, "dBTP the true peak is kept under, instead of the preset's")
	peakFlag := flag.Float64("peak", -1, "peak normalize: one gain that brings the true peak to this many dBTP; no loudness target and no limiter (with the safe preset nothing else is touched)")
	amount := flag.Float64("amount", 1, "how much of the compression: 1 is the preset, 0 none, 1.5 half again")
	loop := flag.String("loop", "auto", "a file that loops is mastered as a ring: auto (when its smpl chunk has a loop that spans it), on, off")
	bits := flag.Int("bits", 0, "bits of the file written: 16 (dithered), 24, 32 (float); 0 is the preset's")
	seed := flag.Uint64("seed", 1, "of the dither")
	quiet := flag.Bool("q", false, "no report")
	flag.Parse()

	if *list {
		for _, p := range presets {
			target := "input's loudness"
			if p.Target != 0 {
				target = fmt.Sprintf("%.1f LUFS", p.Target)
				if p.Measure == "short" {
					target += " (300 ms)"
				}
			}
			fmt.Printf("%-16s %-18s ceiling %4.1f dBTP   %s\n", p.Name, target, p.Ceiling, p.About)
		}
		return
	}
	files := flag.Args()
	if len(files) == 0 {
		flag.Usage()
		os.Exit(2)
	}
	opts := Options{Amount: *amount, Loop: *loop, Bits: *bits, Seed: *seed}
	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if set["target"] {
		opts.Target = targetFlag
	}
	if set["peak"] {
		opts.Peak = peakFlag
	}
	if set["ceiling"] {
		opts.Ceiling = ceilingFlag
	}
	if *out != "" && (len(files) > 1 || *all) {
		log.Fatal("-o names one file: use -dir for several")
	}
	for _, in := range files {
		a, err := ReadWAV(in)
		if err != nil {
			log.Fatal(err)
		}
		if *analyze {
			printAnalysis(in, a)
			continue
		}
		if *suggest {
			printSuggestions(in, a)
			continue
		}
		names := []string{*presetName}
		if *all {
			names = names[:0]
			for _, p := range presets {
				names = append(names, p.Name)
			}
		}
		for _, name := range names {
			if name == "auto" {
				name = Auto(Analyze(a))
				fmt.Printf("%s: auto takes %s\n", in, name)
			}
			p, err := find(name)
			if err != nil {
				log.Fatal(err)
			}
			o := opts
			if *all && set["match"] {
				o.Target = match
			}
			res, rep, err := Master(a, p, o)
			if err != nil {
				log.Fatalf("%s: %v", in, err)
			}
			path := *out
			if path == "" {
				d := *dir
				if d == "" {
					d = filepath.Dir(in)
				}
				if err := os.MkdirAll(d, 0o755); err != nil {
					log.Fatal(err)
				}
				base := strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))
				path = filepath.Join(d, base+"-"+p.Name+".wav")
			}
			if err := WriteWAV(path, res, rep.Bits, rep.Bits <= 16, opts.Seed); err != nil {
				log.Fatal(err)
			}
			if !*quiet {
				printReport(in, path, p, rep)
			}
		}
	}
}

func printAnalysis(path string, a *Audio) {
	sr := float64(a.Rate)
	mono := len(a.Ch) == 1
	s := stats(a.Ch, sr, mono)
	fmt.Printf("%s: %.1f s, %d Hz, %d channel(s), %d bit%s\n", path, float64(a.Frames())/sr, a.Rate, len(a.Ch), a.Bits, map[bool]string{true: " float", false: ""}[a.Float])
	fmt.Printf("  loudness %.1f LUFS, loudest 300 ms %.1f LUFS, range %.1f LU, true peak %.1f dBTP, rms %.1f dB, crest %.1f dB\n", s.Integrated, s.Short, s.Range, s.TruePeak, s.RMS, s.TruePeak-s.RMS)
	if st, en, ok := loopSpan(a); ok {
		fmt.Printf("  a loop from %d to %d (%.0f%% of the file)\n", st, en, 100*float64(en-st+1)/float64(a.Frames()))
	}
	cross := base().Cross
	l := splitBands(a.Ch[0], cross, sr)
	r := l
	if !mono {
		r = splitBands(a.Ch[1], cross, sr)
	}
	for i := range l {
		from, to := "0", "up"
		if i > 0 {
			from = fmt.Sprintf("%.0f", cross[i-1])
		}
		if i < len(cross) {
			to = fmt.Sprintf("%.0f", cross[i])
		}
		rr := r[i]
		if mono {
			rr = nil
		}
		fmt.Printf("  band %5s to %-5s Hz: %6.1f dB\n", from, to, bandLevel(l[i], rr, sr))
	}
}

func printReport(in, out string, p Preset, r Report) {
	if r.Peaked {
		fmt.Printf("%s -> %s   [%s%s, peak normalized to %.1f dBTP]\n", in, out, p.Name, map[bool]string{true: ", as a loop", false: ""}[r.Loop], r.Target)
		fmt.Printf("  loudness %6.1f -> %6.1f LUFS   range %.1f -> %.1f LU   true peak %5.1f -> %5.1f dBTP   gain %+.1f dB   %d bit\n",
			r.In.Integrated, r.Out.Integrated, r.In.Range, r.Out.Range, r.In.TruePeak, r.Out.TruePeak, r.Gain, r.Bits)
		return
	}
	unit := "LUFS"
	if r.Measure == "short" {
		unit = "LUFS (loudest 300 ms)"
	}
	fmt.Printf("%s -> %s   [%s%s]\n", in, out, p.Name, map[bool]string{true: ", as a loop", false: ""}[r.Loop])
	fmt.Printf("  loudness %6.1f -> %6.1f %s (aimed at %.1f%s)   range %.1f -> %.1f LU   true peak %5.1f -> %5.1f dBTP   %d bit\n",
		r.loud(r.In), r.loud(r.Out), unit, r.Target, map[bool]string{true: "", false: ", NOT REACHED: the ceiling holds it"}[r.Reached], r.In.Range, r.Out.Range, r.In.TruePeak, r.Out.TruePeak, r.Bits)
	line := "  gain reduction (average/most dB):"
	for i, b := range r.Bands {
		if p.Bands[i].Ratio > 1 {
			line += fmt.Sprintf("  band%d %.1f/%.1f", i+1, b.AvgGR, b.MaxGR)
		}
	}
	if r.Glue.MaxGR > 0 {
		line += fmt.Sprintf("  glue %.1f/%.1f", r.Glue.AvgGR, r.Glue.MaxGR)
	}
	fmt.Printf("%s  limiter %.1f   (gain %+.1f dB, %d passes)\n", line, r.Limiter, r.Gain, r.Passes)
}
