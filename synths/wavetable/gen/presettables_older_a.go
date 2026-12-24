package gen

// The tables that the older presets (pad, lead, strings, vox, brass, drones, effects and so on) are made for: each one is picked for what
// moving the position does to the preset's sound
func init() {
	for preset, table := range map[string]string{
		"pad":          "pdDouble",
		"lead":         "pdBend",
		"pluck":        "sawFM",
		"sweep":        "harmonicWalk",
		"keys":         "stackedFM",
		"anthem":       "saturate",
		"strings":      "stretch",
		"vox":          "vowels",
		"brass":        "fm",
		"organ":        "drawbars",
		"stab":         "sync",
		"drone":        "vector",
		"glass":        "stackedFM",
		"riser":        "pdSaw",
		"syncLead":     "pdSaw",
		"mirrorLead":   "fold",
		"fmLead":       "ringFM",
		"superLead":    "pwm",
		"thereminLead": "vector",
		"voxPad":       "vowels",
		"ensemblePad":  "comb",
		"darkPad":      "pdSquare",
		"shimmerPad":   "oddEven",
		"brassSection": "sawFM",
		"synthBrass":   "filter",
		"cello":        "sawFM",
		"violin":       "pdSaw",
		"darkDrone":    "karplus",
		"tensionDrone": "foldBias",
		"windFx":       "saturate",
	} {
		PresetTables[preset] = table
	}
}
