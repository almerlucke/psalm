package category

import "strings"

// organ: by the kind of organ and the way it is played
var organKinds = map[string]Category{
	"cathedral": Church, "churchPlenum": Church, "diapason": Church, "principalChoir": Church, "full": Church, "mellowFull": Church,
	"theatreTibia": Church, "pedalSwell": Church,
	"ballad": Jazz, "bluesGrit": Jazz, "jazz": Jazz, "jimmySmith": Jazz, "punchPerc": Jazz,
	"ballpark": Rock, "carnival": Rock, "funkyStab": Rock, "gospel": Rock, "gospelFast": Rock, "gospelSlow": Rock, "rock": Rock,
	"rockOverdrive": Rock, "screamer": Rock, "wheelDrive": Rock, "openingWah": Rock, "wahOrgan": Rock,
	"chime": Stops, "flute": Stops, "glassOrgan": Stops, "nasalReed": Stops, "pipeFlute": Stops, "reed": Stops, "softFlute": Stops,
	"stringOrgan": Stops, "whistle": Stops,
	"cabledRotor": Leslie, "chorusV1": Leslie, "deepVibrato": Leslie, "dippingTremolo": Leslie, "leslieFast": Leslie, "leslieStopped": Leslie,
	"seasick": Leslie, "warble": Leslie, "warmChorus": Leslie, "wheelLeslie": Leslie,
	"driftChoir": Pad, "softPad": Pad, "swellFilter": Pad,
	"growlBass": Bass, "keyGrowl": Bass, "subBass": Bass, "brightSolo": Lead, "touchLead": Lead, "horror": FX,
}

func organOf(preset string) Category {
	if c, ok := organKinds[preset]; ok {
		return c
	}
	return Church
}

// piano: by the kind of piano and what is done to it
var pianoKinds = map[string]Category{
	"upright": Upright, "schoolUpright": Upright, "baby": Upright, "barPiano": Upright, "honkyTonk": Upright, "ragtime": Upright,
	"jangle": Upright, "tack": Upright,
	"cristofori": Historic, "fortepiano": Historic, "harpsichordish": Historic, "equalTempered": Historic, "stretchedWide": Historic,
	"felt": Colour, "muffled": Colour, "tapePiano": Colour, "toy": Colour, "musicBox": Colour, "celesta": Colour, "glassHammer": Colour,
	"squarePiano": Colour, "unaCorda": Colour, "bridgeDry": Colour, "bridgeRich": Colour, "vintage": Colour, "monoPiano": Colour,
	"roomAmbient": Ambient, "silentAction": Ambient, "noisyAction": Ambient, "pedalWash": Ambient, "widePiano": Ambient,
}

func pianoOf(preset string) Category {
	if c, ok := pianoKinds[preset]; ok {
		return c
	}
	return Grand
}

// vocal: by who sings and how
var vocalKinds = map[string]Category{
	"aah": Choirs, "altoChoir": Choirs, "bassChoir": Choirs, "childrenChoir": Choirs, "choir": Choirs, "gospelChoir": Choirs,
	"hummingChoir": Choirs, "sopranoChoir": Choirs, "tenorChoir": Choirs, "angels": Choirs, "kyrie": Choirs, "monks": Choirs,
	"chant": Choirs, "chantMantra": Choirs, "driftingChoir": Choirs, "wahChoir": Choirs, "ooh": Choirs, "cabledMorph": Choirs,
	"whisper": Breath, "whisperBreath": Breath, "whisperSoft": Breath, "breathy": Breath, "popBreathy": Breath, "wheelWhisper": Breath,
	"gaspTremolo": Breath, "breathingVowel": Breath,
	"padAir": Pad, "padDark": Pad, "padWarm": Pad, "vowelBloom": Pad,
	"alien": Speech, "babble": Speech, "giant": Speech, "robot": Speech, "speak": Speech, "spokenWords": Speech, "syllableStab": Speech,
	"consonantStab": Speech, "talkbox": Speech, "diphthongAi": Speech, "diphthongOu": Speech, "liquidLa": Speech, "overtoneSweep": Speech,
	"formantPluck": Speech, "wheelVowel": Speech,
	"monkDrone": FX, "throatDrone": FX, "throatLow": FX, "growlBass": Bass,
}

func vocalOf(preset string) Category {
	if c, ok := vocalKinds[preset]; ok {
		return c
	}
	return Solo
}

// modal: by what is struck (or bowed)
func modalOf(preset string) Category {
	has := func(parts ...string) bool {
		l := strings.ToLower(preset)
		for _, p := range parts {
			if strings.Contains(l, p) {
				return true
			}
		}
		return false
	}
	switch {
	case has("hihat", "cymbal", "crash", "claves", "slitdrum", "block", "anvil") || preset == "wood":
		return Drums
	case has("thunder", "spacetine"):
		return FX
	case has("gong", "tamtam", "bowl", "bottle", "glass", "metal", "crystal"):
		return Gongs
	case has("bell", "chime", "carillon", "celesta", "glockenspiel", "musicbox", "tubular", "tine"):
		return Bells
	}
	return Mallets
}

// wavesequence: by what the sequence does
var wavesequenceKinds = map[string]Category{
	"glassFigure": Figures, "ringCascade": Figures, "stringFigure": Figures, "brokenMusicBox": Figures, "fifthsFigure": Figures, "foldLadder": Figures, "downPour": Figures, "tripletFigure": Figures, "sparkleFigure": Figures,
	"stairwellFigure": Figures, "chimeFigure": Figures, "contourFigure": Figures, "wanderFigure": Figures, "pulsingMotion": Figures,
	"choirWordLoop": Voice, "syllableSweep": Voice,
	"tideStairs": Morphs, "foldStairs": Morphs, "bellSlowMorph": Morphs, "combDescend": Morphs, "registrationStairs": Morphs,
	"bitDustStairs": Morphs, "wireStairs": Morphs, "lowAndHighMorph": Morphs,
	"icarusBellFigure": Figures, "foldSweepBass": Bass, "vsMorphPad": Pad, "harmBloomPad": Pad, "pulsePhaseLead": Lead, "terraBendPluck": Plucked,
	"stringBloom": Pad, "pipeBreathLead": Lead, "glassLattice": Figures, "bellGarden": Bells, "colorWheel": Morphs, "metalPlate": Gongs, "dawnSub": Bass, "terraKeys": Keys,
	"phasingPipes": Polymeter, "weaveStrings": Polymeter,
	"threeAgainstFour": Polymeter, "fiveSevenBells": Polymeter, "driftingVowels": Polymeter, "phasingFigure": Polymeter,
	"phasingMallet": Polymeter, "phasingBells": Polymeter, "phasingPad": Polymeter, "phasingMarimba": Polymeter, "phasingGlass": Polymeter, "phasingBass": Polymeter, "threeAgainstTwoPulse": Polymeter, "clockworkBells": Polymeter,
	"tresilloChop": Chops, "offbeatChop": Chops, "stutterGlassChop": Chops, "echoOfWaves": Chops,
	"ratchetRise": Ratchets, "bouncingBall": Ratchets, "slowingClock": Ratchets,
	"starfield": Nature, "shootingStar": Nature, "driftingClouds": Nature, "waterDrops": Nature, "brook": Nature, "gentleRain": Nature,
	"windInTrees": Nature, "distantThunder": Nature, "birdsong": Nature, "nightCrickets": Nature,
	"tubularBells": Bells, "musicBoxBell": Bells, "gamelanPair": Bells, "churchBell": Bells, "windChimes": Bells, "celestaBells": Bells, "templeGong": Gongs,
	"steelPan": Mallets,
	// everyday sounds with a sequence inside
	"arpBass": Bass, "squareHopBass": Bass, "gateChordPad": Pad, "sweepPad": Pad, "growlLead": Lead, "tableTurnsKeys": Keys, "stutterPluck": Plucked,
	"growlBass": Bass, "octaveSubBass": Bass, "vowelWobbleBass": Bass, "reeseDriftBass": Bass, "eighthPulseBass": Bass,
	"driftingStringPad": Pad, "glassStepPad": Pad, "choirStepPad": Pad, "breathingMotionPad": Pad,
	"bowedStringsBody": Strings, "pingPongLead": Lead, "syncSweepLead": Lead, "oohAahLead": Lead,
	"tineEPianoKeys": Keys, "harpPluckSeq": Plucked, "clavStepKeys": Keys, "rotaryOrganStep": Organ, "biteBrassSwell": Brass, "echoBellKeys": Bells,
}

func wavesequenceOf(preset string) Category {
	if c, ok := wavesequenceKinds[preset]; ok {
		return c
	}
	return Figures
}
