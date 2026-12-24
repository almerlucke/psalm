package gen

// The tables that more wavetable presets are made for (see PresetTables): shapes of phase distortion, FM of a sawtooth, folding and the balance of odd and even harmonics
func init() {
	PresetTables["pulseVowel"] = "pdPulse"
	PresetTables["bendBass"] = "pdBend"
	PresetTables["doubleGlass"] = "pdDouble"
	PresetTables["foldGrowl"] = "foldBias"
	PresetTables["hollowChoir"] = "oddEven"
}
