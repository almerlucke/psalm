package main

import (
	"fmt"
	"slices"
	"strings"
)

// Band is one band of the multiband: how it is compressed and what is done to it after
type Band struct {
	Comp
	Gain  float64 // dB after the compressor
	Width float64 // the side of the band times this (1 is as it is, 0 is mono, 1.4 wider)
	Sat   float64 // saturation, 0 to 1
}

// Preset is a way to master: the tone stage, the crossover frequencies and the bands, a compressor over all of it (glue), the loudness it goes for and the ceiling of the limiter
type Preset struct {
	Name, About string
	Filters     []Filt    // the tone stage before the bands
	Cross       []float64 // Hz, the crossover frequencies: the bands are one more than these
	Bands       []Band
	Glue        Comp // over the sum of the bands, Ratio 1 is off
	GlueGain    float64

	Target     float64 // LUFS the master goes for; 0: the loudness of the input (the presets are then compared at the same loudness)
	Measure    string  // "integrated" or "short" (the loudest 300 ms, for sound effects)
	Ceiling    float64 // dBTP, the true peak the limiter keeps under
	Lookahead  float64 // ms
	LimRelease float64 // ms
	Mono       bool    // fold to mono: one channel out
	Bits       int     // of the file written: 16 (dithered), 24, 32 (float); 0 is the file's own (24 for an integer file)
}

// base is where the presets start: four bands (under 120 Hz, to 900 Hz, to 5 kHz, above), a moderate compression of each, a limiter at -1 dBTP that looks ahead 5 ms
func base() Preset {
	b := func(offset, ratio, attack, release, detect float64) Band {
		return Band{Comp: Comp{Offset: offset, Ratio: ratio, Knee: 6, Attack: attack, Release: release, Detect: detect, Mix: 1}, Width: 1}
	}
	return Preset{
		Cross: []float64{120, 900, 5000},
		Bands: []Band{b(1.5, 2.5, 30, 160, 40), b(2.5, 2, 20, 120, 25), b(2.5, 2, 10, 100, 15), b(3, 1.8, 4, 80, 5)},
		Glue:  Comp{Offset: 3, Ratio: 1, Knee: 6, Attack: 30, Release: 200, Detect: 20, Mix: 1},

		Measure: "integrated", Ceiling: -1, Lookahead: 5, LimRelease: 80,
	}
}

// a preset is the base with changes
type change func(*Preset)

func with(name, about string, changes ...change) Preset {
	p := base()
	p.Name, p.About = name, about
	for _, c := range changes {
		c(&p)
	}
	return p
}

func target(lufs, ceiling float64) change {
	return func(p *Preset) { p.Target, p.Ceiling = lufs, ceiling }
}

// ratios scales the compression of every band: 1 is the base, 0.5 half of it (a ratio of 2 becomes 1.5), 2 twice (a ratio of 2 becomes 3)
func ratios(f float64) change {
	return func(p *Preset) {
		for i := range p.Bands {
			p.Bands[i].Ratio = 1 + (p.Bands[i].Ratio-1)*f
		}
	}
}

// threshold moves the threshold of every band: negative compresses more
func threshold(d float64) change {
	return func(p *Preset) {
		for i := range p.Bands {
			p.Bands[i].Offset += d
		}
	}
}

// speed scales the attack and the release of every band (under 1 faster)
func speed(attack, release float64) change {
	return func(p *Preset) {
		for i := range p.Bands {
			p.Bands[i].Attack *= attack
			p.Bands[i].Release *= release
		}
	}
}

func filters(f ...Filt) change { return func(p *Preset) { p.Filters = append(p.Filters, f...) } }

func band(i int, f func(*Band)) change { return func(p *Preset) { f(&p.Bands[i]) } }

func glue(ratio, offset, attack, release float64) change {
	return func(p *Preset) {
		p.Glue.Ratio, p.Glue.Offset, p.Glue.Attack, p.Glue.Release = ratio, offset, attack, release
	}
}

func cross(f ...float64) change { return func(p *Preset) { p.Cross = f } }

// presets is every preset, in the order they are listed
var presets = []Preset{
	// the loudness a service or a medium asks for
	with("streaming", "for the streaming services (Spotify, YouTube, Tidal): -14 LUFS, true peak under -1 dB, a light touch",
		target(-14, -1), ratios(0.8), filters(Filt{Kind: "hp", Freq: 25})),
	with("streaming-quiet", "for the services that go for -16 (Apple Music's Sound Check): the same touch, softer",
		target(-16, -1), ratios(0.8), filters(Filt{Kind: "hp", Freq: 25})),
	with("loud", "loud and dense, for pop and electronic music: -9 LUFS, more compression, a little warmth in the lows",
		target(-9, -1), ratios(1.4), threshold(-1.5), band(0, func(b *Band) { b.Sat = 0.15 }), band(3, func(b *Band) { b.Gain = 0.5 }),
		filters(Filt{Kind: "hp", Freq: 25}), func(p *Preset) { p.LimRelease = 50 }),
	with("club", "for the club and the DJ: -7 LUFS, tight lows, hard compression, saturation, the true peak at -0.3 dB",
		target(-7, -0.3), ratios(1.8), threshold(-2.5), band(0, func(b *Band) { b.Sat, b.Ratio = 0.25, 4 }), band(1, func(b *Band) { b.Sat = 0.15 }),
		filters(Filt{Kind: "hp", Freq: 30}), glue(2, 2, 20, 120), func(p *Preset) { p.LimRelease = 35 }),
	with("cd", "for a CD or a 16 bit file: -12 LUFS, the true peak at -0.3 dB, dithered to 16 bits",
		target(-12, -0.3), ratios(1.1), filters(Filt{Kind: "hp", Freq: 25}), func(p *Preset) { p.Bits = 16 }),
	with("broadcast", "for television and radio in Europe (EBU R128): -23 LUFS, true peak under -1 dB, a firm hand on the dynamics",
		target(-23, -1), ratios(1.2), filters(Filt{Kind: "hp", Freq: 30})),
	with("broadcast-us", "for television in the United States (ATSC A/85): -24 LKFS, true peak under -2 dB",
		target(-24, -2), ratios(1.2), filters(Filt{Kind: "hp", Freq: 30})),

	// speech
	with("podcast", "for speech, a podcast or a video: -16 LUFS, the voice band held firm, the rumble and the hiss out, a little presence",
		target(-16, -1), cross(80, 500, 4000), ratios(1.6), threshold(-1),
		band(0, func(b *Band) { b.Ratio, b.Offset = 3, 0 }), band(3, func(b *Band) { b.Ratio, b.Offset = 2.5, 1 }),
		filters(Filt{Kind: "hp", Freq: 70}, Filt{Kind: "bell", Freq: 3000, Gain: 2, Q: 0.9})),
	with("voice", "for dialogue in a game or a film: -18 LUFS, true peak under -2 dB, the voice even and clear",
		target(-18, -2), cross(80, 500, 4000), ratios(1.5), threshold(-1),
		band(0, func(b *Band) { b.Ratio, b.Offset = 3, 0 }),
		filters(Filt{Kind: "hp", Freq: 80}, Filt{Kind: "bell", Freq: 3200, Gain: 1.5, Q: 0.9})),

	// games and background
	with("game-music", "for the music of a game: -21 LUFS integrated, true peak under -1 dB, light glue",
		target(-21, -1), ratios(0.8), filters(Filt{Kind: "hp", Freq: 25}), glue(1.5, 3, 30, 200)),
	with("game-sfx", "for sound effects, short sounds: the loudest 300 ms at -12.5 LUFS, true peak under -2 dB, a quick limiter (a click or a knock gets the level of a long sound)",
		target(-12.5, -2), ratios(0.6), speed(0.5, 0.5), func(p *Preset) { p.Measure, p.Lookahead, p.LimRelease = "short", 2, 30 }),
	with("game-ambience", "for ambience and loops under a game: -24 LUFS integrated, true peak under -3 dB, gentle, nothing that stands out",
		target(-24, -3), ratios(0.6), filters(Filt{Kind: "hp", Freq: 30})),
	with("underscore", "for music under dialogue: -26 LUFS, the voice's range (1 to 3 kHz) pulled back, the top softened, even in level",
		target(-26, -2), ratios(1.1), filters(Filt{Kind: "hp", Freq: 40}, Filt{Kind: "bell", Freq: 1800, Gain: -3, Q: 0.7}, Filt{Kind: "high", Freq: 6000, Gain: -2.5})),
	with("dynamic", "for classical music, film music and anything with a wide range: -20 LUFS, only the peaks are caught, the range stays",
		target(-20, -1), ratios(0.4), speed(2, 2), threshold(2)),

	// character, at the loudness of the input
	with("glue", "no change of loudness: a gentle compression over everything, a bus compressor that holds the mix together",
		ratios(0.5), threshold(1.5), glue(2, 2, 30, 180)),
	with("warm", "no change of loudness: a fuller low and middle, a little saturation, the top softened",
		ratios(0.9), band(0, func(b *Band) { b.Sat = 0.3 }), band(1, func(b *Band) { b.Sat, b.Offset, b.Ratio = 0.4, 1, 2.5 }),
		filters(Filt{Kind: "low", Freq: 150, Gain: 1.2}, Filt{Kind: "high", Freq: 8000, Gain: -1.5})),
	with("open", "no change of loudness: the top lifted into the air, the middle taken back a little, the highs kept alive",
		ratios(0.8), band(3, func(b *Band) { b.Offset, b.Ratio = 4, 1.5 }), filters(Filt{Kind: "high", Freq: 9000, Gain: 2.5}, Filt{Kind: "bell", Freq: 400, Gain: -1, Q: 0.8})),
	with("punch", "no change of loudness: slow attacks that let the knock through, fast releases, more body in the middle",
		ratios(1.1), speed(2.5, 0.6), band(1, func(b *Band) { b.Offset, b.Sat = 1, 0.1 })),
	with("tight-bass", "no change of loudness: the lows compressed hard and mono, the rumble taken off, the low end under control",
		ratios(1), band(0, func(b *Band) { b.Offset, b.Ratio, b.Attack, b.Width = -1, 4, 15, 0 }), filters(Filt{Kind: "hp", Freq: 30})),
	with("tame", "no change of loudness: harshness out of the 2 to 5 kHz range, the highs smoothed",
		ratios(1), band(2, func(b *Band) { b.Offset, b.Ratio, b.Attack = -1.5, 3, 5 }),
		filters(Filt{Kind: "bell", Freq: 3000, Gain: -1.5, Q: 1}, Filt{Kind: "high", Freq: 10000, Gain: -1})),
	with("wide", "no change of loudness: the lows mono and the highs wider, more room round the middle",
		ratios(0.8), band(0, func(b *Band) { b.Width = 0 }), band(2, func(b *Band) { b.Width = 1.25 }), band(3, func(b *Band) { b.Width = 1.5 })),
	with("mono", "no change of loudness: folded to one channel, compressed lightly, for a phone, a speaker or a mono link",
		ratios(0.8), func(p *Preset) { p.Mono = true }),
	with("safe", "no change of loudness, no compression: only the limiter, so that nothing is over -1 dBTP",
		ratios(0), func(p *Preset) { p.Glue.Ratio = 1 }),

	// where it will be heard
	with("small-speakers", "for phones, laptops and small speakers: -12 LUFS, the lows that do not play are out, harmonics where they do, the presence lifted",
		target(-12, -1), ratios(1.4), band(1, func(b *Band) { b.Sat = 0.4 }), filters(Filt{Kind: "hp", Freq: 110}, Filt{Kind: "bell", Freq: 2500, Gain: 3, Q: 0.8})),
	with("vinyl-safe", "for a record: -14 LUFS, mono under 150 Hz, the highs held back and the sibilance caught, no extremes",
		target(-14, -1), cross(150, 900, 6000), band(0, func(b *Band) { b.Width = 0 }), band(3, func(b *Band) { b.Offset, b.Ratio = 1, 3 }),
		filters(Filt{Kind: "hp", Freq: 30}, Filt{Kind: "high", Freq: 12000, Gain: -2})),
}

// find returns the preset with a name
func find(name string) (Preset, error) {
	for _, p := range presets {
		if p.Name == name {
			return p, nil
		}
	}
	names := make([]string, len(presets))
	for i, p := range presets {
		names[i] = p.Name
	}
	slices.Sort(names)
	return Preset{}, fmt.Errorf("no preset %q: %s", name, strings.Join(names, ", "))
}
