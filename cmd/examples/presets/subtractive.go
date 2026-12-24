package main

import (
	"slices"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/synths/category"
	"github.com/almerlucke/psalm/synths/subtractive"
)

// subtractiveTour has every preset of the subtractive synth, each playing what its name suggests: a bass line, a melody, a chord, an arpeggio or single notes
func subtractiveTour() []entry {
	names := make([]string, 0, len(subtractive.Presets))
	for n := range subtractive.Presets {
		names = append(names, n)
	}

	slices.Sort(names)

	var tour []entry

	for _, name := range names {
		cfg := subtractive.Presets[name]
		st, octave := subtractiveStyle("subtractive", name)
		tour = append(tour, entry{"subtractive", name, st, octave, func(p *psalm.Psalm) psalm.Modular {
			return subtractive.NewPoly(cfg(), subtractive.Voices(name, 8)).AddTo(p)
		}})
	}

	return tour
}

// subtractiveStyle is what suits a preset of a synth: a few things by their name (a kick is hit low, a sub or a wobble is held), the rest by its kind of sound
func subtractiveStyle(synth, preset string) (style, int) {
	words := category.Words(preset)
	has := func(parts ...string) bool {
		for _, s := range parts {
			if slices.Contains(words, s) {
				return true
			}
		}

		return false
	}

	switch {
	case has("kick", "snare", "hat", "hihat", "tom", "zap"):
		return hits, -1
	case has("808", "sub"):
		return held, 0
	case has("wobble", "reese"):
		return held, 0
	case has("riser"):
		return drone, -1
	}

	switch category.Of(synth, preset) {
	case category.Bass:
		return bass, 0
	case category.Lead:
		return lead, 0
	case category.Keys, category.Plucked:
		return arp, 0
	case category.Bells, category.Mallets, category.Gongs, category.Drums:
		return hits, 0
	case category.Winds, category.Voice:
		return slow, 0
	case category.FX:
		return drone, 0
	}

	return pad, 0
}
