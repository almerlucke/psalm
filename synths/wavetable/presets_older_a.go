package wavetable

import "github.com/almerlucke/psalm/blocks/modmatrix"

// routeUni fills slot i of the matrix with an LFO taken as 0 to 1 (unipolar: a setting is only moved one way from where it is set)
func routeUni(cfg *Config, i int, src modmatrix.Source, dest string, amount float64) {
	cfg.Mods[i] = modmatrix.Slot{Src: src, Dest: dest, Amount: amount, Unipolar: true}
}
