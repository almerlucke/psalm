package gen

// The tables of the older presets of the basses, plucks, keys, bells, organs and percussion: each is the table that suits the sound and
// that its position moves through. The presets that are not here stay on the brightness table (churchOrgan and percOrgan bring their own)
func init() {
	for preset, table := range map[string]string{
		"bass":        "pdSaw",
		"growl":       "sawFM",
		"reese":       "stretch",
		"subBass":     "pdSaw",
		"fmBass":      "fm",
		"syncBass":    "sawFM",
		"hooverBass":  "stretch",
		"syncPluck":   "pdSaw",
		"fmPluck":     "fm",
		"harpPluck":   "karplus",
		"marimba":     "stackedFM",
		"tineKeys":    "fm",
		"clavKeys":    "pdSaw",
		"musicBox":    "bell",
		"fmBell":      "stackedFM",
		"tubularBell": "bell",
		"arpGlass":    "stackedFM",
	} {
		PresetTables[preset] = table
	}
}
