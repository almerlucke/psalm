// Package category sorts the presets of the synths into kinds of sound (a bass, a lead, a pad, a pluck, a bell, ...), to group them
// where they are chosen and to know what to play to them. It has no knowledge of the synths: it goes by the name of a preset (cut into its
// words: "acidBass" is acid and bass), with a few tables of its own for synths whose presets are all of one family (the organ, the
// piano, the voice, the modal bells), and a list of names that the words get wrong. Nobody has listened to it all: a category is a
// good guess, not a verdict.
package category

import (
	"strings"
	"unicode"
)

// Category is a kind of sound
type Category string

// The kinds of sound, in the order they are listed
const (
	Bass     Category = "Bass"
	Lead     Category = "Lead"
	Pad      Category = "Pad"
	Keys     Category = "Keys"
	Plucked  Category = "Plucked strings"
	Strings  Category = "Bowed strings"
	Brass    Category = "Brass"
	Winds    Category = "Winds & reeds"
	Bells    Category = "Bells"
	Mallets  Category = "Mallets"
	Gongs    Category = "Gongs & bowls"
	Organ    Category = "Organ"
	Voice    Category = "Voice"
	Drums    Category = "Drums & percussion"
	FX       Category = "Drones & FX"
	Church   Category = "Church & classical"
	Jazz     Category = "Jazz & blues"
	Rock     Category = "Rock & gospel"
	Stops    Category = "Single stops"
	Leslie   Category = "Leslie & vibrato"
	Grand    Category = "Grand pianos"
	Upright  Category = "Upright & honky-tonk"
	Historic Category = "Historic & tunings"
	Colour   Category = "Colours & characters"
	Ambient  Category = "Rooms & ambience"
	Choirs   Category = "Choirs"
	Solo     Category = "Solo voices"
	Breath   Category = "Whisper & breath"
	Speech   Category = "Speech & effects"

	// the wave sequencer: what its presets do in time
	Nature    Category = "Nature"
	Figures   Category = "Figures"
	Chops     Category = "Chops & gates"
	Polymeter Category = "Polymeter & phasing"
	Morphs    Category = "Morphs & stairs"
	Ratchets  Category = "Ratchets & bounces"
)

// Order is the order the kinds are listed in
var Order = []Category{Bass, Lead, Pad, Keys, Plucked, Strings, Brass, Winds, Bells, Mallets, Gongs, Organ, Voice, Drums, FX,
	Church, Jazz, Rock, Stops, Leslie, Grand, Upright, Historic, Colour, Ambient, Choirs, Solo, Breath, Speech,
	Figures, Chops, Polymeter, Morphs, Ratchets, Nature}

// Rank is the place of a kind in Order (the last for one that is not in it)
func Rank(c Category) int {
	for i, o := range Order {
		if o == c {
			return i
		}
	}
	return len(Order)
}

// Words cuts a preset name into its lower case words: "acidBass" is acid and bass, "kick808" is kick and 808, "ePiano" is e and piano
func Words(name string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	rs := []rune(name)
	for i, r := range rs {
		if i > 0 {
			p := rs[i-1]
			switch {
			case unicode.IsDigit(r) != unicode.IsDigit(p):
				flush()
			case unicode.IsUpper(r) && unicode.IsLower(p):
				flush()
			case unicode.IsUpper(r) && unicode.IsUpper(p) && i+1 < len(rs) && unicode.IsLower(rs[i+1]):
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return out
}

func set(words string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return m
}

// rules are tried in order: the first that has a word of the name is the kind
var rules = []struct {
	cat   Category
	words map[string]bool
}{
	{Drums, set("kick snare hihat hat tom toms clap rim cowbell conga bongo bodhran cajon djembe tabla bayan dayan taiko timpani timbale tambourine claves clave woodblock block slit cymbal crash ride tick ticks impact gun rhythm drum")},
	{Lead, set("lead")},
	{FX, set("drone drones riser rise wind gust laser zap siren noise texture crackle rain raindrops drizzle thunder lightning insects cicadas crickets hornet motor bubbles gale fx horror cloud stutter geiger crush dive dust")},
	{Winds, set("flute clarinet oboe sax saxophone recorder ocarina whistle piccolo bansuri shakuhachi panpipe panpipes reed reeds chalumeau accordion bagpipe overblown theremin")},
	{Brass, set("brass horn trumpet trombone tuba cornet")},
	{Voice, set("voice vox vowel choir choirs humming ooh oo ah aah eh ee oh whisper singing speak talk talking talkbox chant angels kyrie monks human child opera soprano alto")},
	{Strings, set("violin viola cello contrabass strings string bow bowed erhu rebab fiddle flautando ponticello spiccato legno legato tremolo hurdy gurdy rosin scrape")},
	{Bells, set("bell bells glockenspiel glock chime chimes carillon celesta tubular handbell")},
	{Mallets, set("marimba xylophone xylo vibes vibraphone kalimba mallet pan gamelan gender saron mbira vibe")},
	{Organ, set("organ leslie drawbar diapason plenum tibia principal")},
	{Bass, set("bass reese wobble hoover acid sub growl")},
	{Plucked, set("guitar banjo harp lute mandolin ukulele oud sitar koto zither dulcimer pluck plucked pizzicato pizz twang pick muted harmonic harmonics nylon archtop resonator psaltery arp seq stab wire steel")},
	{Keys, set("piano keys clav clavinet harpsi harpsichord epiano wurli wurly rhodes tine grand honky tonk")},
	{Pad, set("pad pads wash ensemble evolve evolving anthem shimmer swarm")},
}

// names the words get wrong (by synth, then name)
var overrides = map[string]Category{
	"waveguide/celloDrone": Strings, "waveguide/pianoString": Keys, "waveguide/bowedGlass": Strings, "waveguide/glassHarp": Bells,
	"dx/steelDrum": Mallets, "dx/woodBlockFM": Drums, "dx/slapFM": Bass, "dx/fretlessFM": Bass, "dx/swellFM": Pad, "dx/metallic": Bells,
	"dx/pureSine": Lead, "dx/unipolarDip": Pad, "dx/panPipes": Winds, "dx/reedOrgan": Organ, "dx/bellPad": Pad, "dx/chanceGlass": Keys,
	"shaper/gong": Gongs, "shaper/metal": Gongs, "shaper/ringMetal": Gongs, "shaper/glass": Bells, "shaper/czResonant": Lead, "shaper/rcDive": Drums,
	"subtractive/gateTrance": Pad, "subtractive/unipolarDip": Pad, "subtractive/theremin": Lead,
	"supersaw/breathing": Pad, "supersaw/gateSaw": Pad, "supersaw/wheelWall": Pad, "supersaw/unipolarTremSaw": Pad,
	"wavetable/rcGlassPing": Plucked, "wavetable/rcThump": Bass, "wavetable/unipolarGrind": Bass, "wavetable/glass": Bells,
	"pulsar/glass": Bells, "pulsar/gallop": Drums, "pulsar/unipolarCrumble": FX,
	"wavetable/doubleGlass": Plucked, "wavetable/foldGrowl": FX, "wavetable/hollowChoir": Pad,
	"wavetable/roughBuzz": Bass, "wavetable/formantWalker": Lead, "wavetable/glassStack": Plucked, "wavetable/stiffString": Plucked,
	"modal/triangle": Drums, "waveguide/singingSaw": Strings, "waveguide/twelveString": Plucked, "waveguide/mandolinTremolo": Plucked, "waveguide/uprightWalking": Bass,
}

// defaults is the kind of a preset that has no word of a kind, by synth
var defaults = map[string]Category{
	"subtractive": Lead, "shaper": Pad, "supersaw": Lead, "wavetable": Pad, "pulsar": Lead, "dx": Keys, "grains": FX, "waveguide": Plucked,
}

// Known says whether the presets of a synth (the name of its package) are sorted into kinds
func Known(synth string) bool {
	switch synth {
	case "subtractive", "shaper", "supersaw", "wavetable", "pulsar", "dx", "grains", "waveguide", "modal", "organ", "vocal", "piano", "wavesequence":
		return true
	}
	return false
}

// Of is the kind of sound of a preset of a synth (the name of its package: "subtractive", "dx", ...)
func Of(synth, preset string) Category {
	if c, ok := overrides[synth+"/"+preset]; ok {
		return c
	}
	switch synth {
	case "organ":
		return organOf(preset)
	case "piano":
		return pianoOf(preset)
	case "vocal":
		return vocalOf(preset)
	case "modal":
		return modalOf(preset)
	case "wavesequence":
		return wavesequenceOf(preset)
	}
	return ofWords(synth, preset)
}

func ofWords(synth, preset string) Category {
	ws := Words(preset)
	if strings.Contains(strings.ToLower(preset), "musicbox") {
		return Bells
	}
	for _, r := range rules {
		for _, w := range ws {
			if r.words[w] {
				return r.cat
			}
		}
	}
	if c, ok := defaults[synth]; ok {
		return c
	}
	return Lead
}
