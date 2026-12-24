package dx

import "github.com/almerlucke/psalm/blocks/modmatrix"

// The presets of this file lean on the modulation matrix: every one has four slots or more from at least three sources (velocity,
// the key, the wheel, a random value for each note, the envelopes, the LFOs, the values cabled in). Two of them take an LFO as a
// unipolar source (a slot with Unipolar: the LFO is taken as 0 to 1, so the setting is only moved one way from where it is set).
// The envelopes of the operators are the DX ones: no RC curve.

func init() {
	Presets["keyBell"] = KeyBell
	Presets["swellFM"] = SwellFM
	Presets["chanceGlass"] = ChanceGlass
	Presets["cabledFM"] = CabledFM
	Presets["warbleKeys"] = WarbleKeys
	Presets["dropTom"] = DropTom
	Presets["unipolarGrowl"] = UnipolarGrowl
	Presets["unipolarDip"] = UnipolarDip
}

// KeyBell is a bell that changes over the keyboard and between notes: the key takes the inharmonic modulator (op 4) down as the note
// goes up (-0.3 of its gain), velocity widens the modulation depth (0.4 of 2), a random value moves the pitch of each note a little
// (0.015 of 24 semitones either way) and the wheel brings in the high partial (op 6 gain +0.35)
func KeyBell() Patch {
	p := dxp("KEY BELL", 5, 2,
		x(1, 0, 99, g(99, 30, 20, 50, 99, 70, 0, 0)),
		x(1, 0, 60, g(99, 45, 25, 50, 99, 30, 0, 0)),
		x(3, 0, 85, g(99, 28, 20, 50, 99, 60, 0, 0)).det(9),
		x(7, 50, 55, g(99, 60, 30, 50, 99, 0, 0, 0)),
		x(2, 0, 70, g(99, 30, 20, 50, 99, 50, 0, 0)),
		x(5, 0, 50, g(99, 70, 35, 50, 99, 0, 0, 0)))
	p.mod(modmatrix.Key, "op4Gain", -0.3)
	p.mod(modmatrix.Velocity, "modDepth", 0.4)
	p.mod(modmatrix.Random, "pitch", 0.015)
	p.mod(modmatrix.Wheel, "op6Gain", 0.35)
	p.Level = 0.9420 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return p
}

// SwellFM is a brass like swell that the envelopes open: the amplitude envelope widens the modulation depth (0.5 of 2) as the note
// swells, the filter envelope opens the low pass (0.5 of 6 octaves), velocity opens it further (0.15) and the wheel adds feedback (0.4)
func SwellFM() Patch {
	p := dxp("SWELL FM", 22, 3,
		x(1, 0, 99, g(60, 40, 30, 50, 99, 95, 90, 0)),
		x(1, 0, 70, g(55, 40, 30, 50, 99, 85, 80, 0)),
		x(1, 0, 90, g(58, 40, 30, 50, 99, 95, 90, 0)).det(5),
		x(1, 0, 88, g(56, 40, 30, 50, 99, 95, 90, 0)).det(9),
		x(2, 0, 70, g(58, 40, 30, 50, 99, 90, 85, 0)),
		x(1, 0, 72, g(52, 40, 30, 50, 99, 85, 80, 0)))
	p.flt(6, 40, 25, 0, 50, 38, 55, 70, 45)
	p.mod(modmatrix.AmpEnv, "modDepth", 0.5)
	p.mod(modmatrix.FilterEnv, "cutoff", 0.5)
	p.mod(modmatrix.Velocity, "cutoff", 0.15)
	p.mod(modmatrix.Wheel, "freeFeedback", 0.4)
	p.Level = 1.6746 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return p
}

// ChanceGlass is a glass piano whose timbre is thrown at each note: a random value moves the gain of op 2 (0.3) and, the other way,
// of op 4 (-0.3), velocity adds feedback (0.3), the wheel widens the modulation depth (0.4 of 2) and the key takes the top partial
// down (op 6 gain -0.3) as the note goes up
func ChanceGlass() Patch {
	p := dxp("CHANCEGLAS", 5, 3,
		x(1, 0, 99, g(99, 34, 22, 55, 99, 80, 0, 0)),
		x(2, 0, 45, g(99, 50, 28, 55, 99, 30, 0, 0)),
		x(1, 0, 88, g(99, 32, 22, 55, 99, 76, 0, 0)).det(9),
		x(4, 0, 45, g(99, 58, 30, 55, 99, 20, 0, 0)),
		x(1, 0, 72, g(99, 36, 22, 55, 99, 66, 0, 0)).det(4),
		x(11, 0, 55, g(99, 70, 38, 55, 99, 0, 0, 0)))
	p.mod(modmatrix.Random, "op2Gain", 0.3)
	p.mod(modmatrix.Random, "op4Gain", -0.3)
	p.mod(modmatrix.Velocity, "freeFeedback", 0.3)
	p.mod(modmatrix.Wheel, "modDepth", 0.4)
	p.mod(modmatrix.Key, "op6Gain", -0.3)
	p.Level = 0.9030 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return p
}

// CabledFM is a stack whose character is cabled in: Ext 1 widens the modulation depth (0.8 of 2), Ext 2 sets the feedback (1),
// Ext 3 sets the gain of op 3 (0.4), and velocity raises the level (0.2); it starts with the values 0.4, 0.5 and 0.5 on the cables
func CabledFM() Patch {
	p := dxp("CABLED FM", 5, 3,
		x(1, 0, 99, g(99, 45, 30, 60, 99, 85, 70, 0)),
		x(1, 0, 75, g(99, 55, 35, 60, 99, 70, 60, 0)),
		x(1, 0, 82, g(99, 50, 30, 60, 99, 70, 55, 0)),
		x(2, 0, 75, g(99, 60, 35, 60, 99, 80, 65, 0)).det(9),
		x(3, 0, 80, g(99, 65, 35, 60, 99, 70, 55, 0)),
		x(1, 0, 88, g(99, 70, 40, 60, 99, 85, 70, 0)))
	p.Ext = [modmatrix.Exts]float64{0.4, 0.5, 0.5, 0}
	p.mod(modmatrix.Ext1, "modDepth", 0.8)
	p.mod(modmatrix.Ext2, "freeFeedback", 1)
	p.mod(modmatrix.Ext3, "op3Gain", 0.4)
	p.mod(modmatrix.Velocity, "level", 0.2)
	p.Level = 0.8964 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return p
}

// WarbleKeys is an electric piano that warbles: the first LFO moves the pitch (0.012 of 24 semitones either way), the second LFO
// (0.8 Hz) widens and narrows the modulation depth (0.3 of 2), the wheel speeds that second LFO up (0.4 of 3 octaves) and velocity
// opens the modulator op 2 (gain 0.3)
func WarbleKeys() Patch {
	p := dxp("WARBLEKEYS", 5, 4,
		x(1, 0, 99, g(99, 32, 22, 58, 99, 80, 0, 0)),
		x(1, 0, 55, g(99, 55, 30, 58, 99, 25, 0, 0)),
		x(1, 0, 88, g(99, 30, 22, 58, 99, 76, 0, 0)).det(8),
		x(1, 0, 58, g(99, 50, 30, 58, 99, 20, 0, 0)),
		x(2, 0, 70, g(99, 36, 22, 58, 99, 66, 0, 0)),
		x(6, 0, 50, g(99, 70, 40, 58, 99, 0, 0, 0)))
	p.lfo(46, 0, 0, 0, 4, 3)
	p.LFO2Rate = 0.8
	p.mod(modmatrix.LFO1, "pitch", 0.012)
	p.mod(modmatrix.LFO2, "modDepth", 0.3)
	p.mod(modmatrix.Wheel, "lfo2Rate", 0.4)
	p.mod(modmatrix.Velocity, "op2Gain", 0.3)
	p.Level = 1.0740 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return p
}

// DropTom is a tom whose pitch drop is drawn in the matrix: the filter envelope (an open filter, only its envelope is used) takes
// the pitch down from 0.3 of 24 semitones above, the amplitude envelope narrows the modulation depth as the note dies (0.4 of 2),
// velocity adds feedback (0.4) and the wheel opens the modulator op 2 (gain 0.3)
func DropTom() Patch {
	p := dxp("DROP TOM", 2, 3,
		x(1, 0, 99, g(99, 40, 30, 60, 99, 0, 0, 0)),
		x(1, 0, 70, g(99, 55, 30, 60, 99, 0, 0, 0)),
		x(1, 0, 70, g(99, 38, 30, 60, 99, 0, 0, 0)).det(6),
		x(2, 0, 50, g(99, 60, 30, 60, 99, 0, 0, 0)))
	p.flt(1, 99, 0, 0, 0, 0, 52, 0, 40)
	p.mod(modmatrix.FilterEnv, "pitch", 0.3)
	p.mod(modmatrix.AmpEnv, "modDepth", 0.4)
	p.mod(modmatrix.Velocity, "freeFeedback", 0.4)
	p.mod(modmatrix.Wheel, "op2Gain", 0.3)
	p.Level = 0.9060 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return p
}

// UnipolarGrowl is a bass whose growl only swells: the first LFO (a sine) widens the modulation depth from where it is set up to
// 0.5 of 2 (a unipolar slot: it never narrows it), the wheel adds feedback (0.4), velocity opens the modulator op 2 (gain 0.3) and
// the key narrows the modulation depth (-0.2 of 2) as the note goes up
func UnipolarGrowl() Patch {
	p := dxp("UNI GROWL", 16, 3,
		x(1, 0, 99, g(99, 55, 40, 70, 99, 85, 70, 0)),
		x(0, 0, 65, g(99, 60, 40, 70, 99, 60, 50, 0)),
		x(1, 0, 50, g(99, 55, 40, 70, 99, 80, 65, 0)),
		x(1, 0, 62, g(99, 65, 40, 70, 99, 80, 70, 0)),
		x(1, 0, 60, g(99, 70, 40, 70, 99, 85, 75, 0)),
		x(1, 0, 82, g(99, 70, 40, 70, 99, 85, 75, 0)))
	p.lfo(36, 0, 0, 0, 4, 3)
	p.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "modDepth", Amount: 0.5, Unipolar: true}
	p.mod(modmatrix.Wheel, "freeFeedback", 0.4)
	p.mod(modmatrix.Velocity, "op2Gain", 0.3)
	p.mod(modmatrix.Key, "modDepth", -0.2)
	p.Level = 0.9137 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return p
}

// UnipolarDip is a pad with a tremolo that only dips: the second LFO (4.5 Hz) takes the level down from where it rests, to 0.45 below
// it (a unipolar slot: it never swings above), the wheel speeds that LFO up (0.3 of 3 octaves), velocity widens the modulation depth
// (0.3 of 2) and the key opens the low pass (0.15 of 6 octaves) as the note goes up
func UnipolarDip() Patch {
	p := dxp("UNI DIP", 5, 2,
		x(1, 0, 95, g(45, 30, 20, 40, 99, 90, 85, 0)),
		x(1, 0, 60, g(40, 30, 20, 40, 99, 80, 70, 0)),
		x(1, 0, 90, g(43, 30, 20, 40, 99, 90, 85, 0)).det(10),
		x(2, 0, 50, g(40, 30, 20, 40, 99, 75, 65, 0)),
		x(1, 0, 72, g(45, 30, 20, 40, 99, 85, 80, 0)).det(4),
		x(3, 0, 40, g(48, 35, 25, 40, 99, 60, 50, 0)))
	p.flt(6, 66, 15, 0, 50, 30, 40, 99, 45)
	p.LFO2Rate = 4.5
	p.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "level", Amount: -0.45, Unipolar: true}
	p.mod(modmatrix.Wheel, "lfo2Rate", 0.3)
	p.mod(modmatrix.Velocity, "modDepth", 0.3)
	p.mod(modmatrix.Key, "cutoff", 0.15)
	p.Level = 1.8720 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return p
}
