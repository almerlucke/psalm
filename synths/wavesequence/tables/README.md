# Embedded wave tables

The `.w16` files are the wavetables the wave sequence presets use (`presets_wav.go`), copied from `assets/wavetables2048` (the `psalm-assets`
repository) and packed by `cmd/packtables` (`go run ./cmd/packtables write`): 16 bit samples (rounded from the 32 bit floats of the files) of frames of 2048 samples, deflated. They are
embedded in the package (`go:embed`), so a preset that names one plays the same wherever it runs, with no assets.

| file | frames |
|---|---|
| Add Bell | 63 |
| DN Harm | 256 |
| Melda CustumWave3 IcarusBell | 64 |
| MS 20 Pulse2 PS1 | 256 |
| OPFoldFMFB | 256 |
| Terra Bend+PD IcarusDenoise | 64 |
| VS Morph3 | 120 |

Where these tables come from and under what terms they may be shared is not recorded in the assets repository: check that before this package is
published or used outside this project.
