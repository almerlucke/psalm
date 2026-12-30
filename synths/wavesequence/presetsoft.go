package wavesequence

// soft is the factor the cutoff of a preset is multiplied by: the presets that were harsh (too much above 2 kHz) have a lower filter. Written by local/wsharsh soften, which measures every preset. Empty for now: the user likes the bright presets as they are
var soft = map[string]float64{}
