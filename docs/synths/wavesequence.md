# Wave sequence synth (`synths/wavesequence`)

A synth whose oscillator plays a **sequence of waves** instead of one wave. Every step of the sequence has a wave (a table and a
position in it), a pitch offset, a level and a length, and the sequence goes round in time with the tempo. The timbre is not a tone that
a filter and an envelope move: it is a short composed texture, a rhythm of different waveforms, which then goes through the usual filter and
envelopes. It is the idea of the wave sequencing of the Korg Wavestation (1990), and of its successor, the Korg wavestate (2020).

This page says what it is and how it is built. The presets are listed at the end.

## Why a synth of its own

In the [wavetable synth](wavetable.md) the table is one thing and an envelope or an LFO moves a position through it: the time is outside
the oscillator and is free (milliseconds, Hz). Here the time is inside the oscillator and is **in steps of the tempo**, and the waves
change discretely, with a crossfade of your choice between. Putting both in one voice would give it two ways to pick a waveform and two kinds of
timing, and every wavetable preset would carry them. So it is a package of its own that reads the same `wavetable.Table`s (the named tables of
`wavetable/gen` and the wav tables of `assets/wavetables2048`).

## The sequence

`Config.Steps` is a list of up to 32 steps (`MaxSteps`):

| field | what it is |
|---|---|
| `Table` | which of `Config.Tables` the step reads |
| `Position` | 0 to 1, the frame of that table (a table morphs between its frames) |
| `Semitones` | pitch offset from the note, so a step can sit an octave up or a fifth down |
| `Level` | 0 to 1; 0 is a rest |
| `Length` | in sixteenths of a beat (0 takes 1), so the sequence follows the tempo; `Config.Rate` scales all of them |
| `Fade` | 0 to 1: the part of the step, at its end, spent crossing over to the next (equal power for unlike waves, linear for two positions of one wave at one pitch); 0 is a hard cut, which is still a crossfade of a millisecond, so a cut and a rest do not tick |
| `Motion` | 0 to 1: the value of the matrix source *motion* while the step sounds; it glides to the next step's over the crossfade, so a lane of values never zippers |

`Config.Mode` says how the steps follow each other: `Loop` (the last step goes to the first), `OneShot` (the last step is held) and
`PingPong` (there and back, the ends played once).

Every note starts the sequence again at its first step (it is key synced). The oscillator phase goes on across a step of the same pitch,
so a sequence of waves at one pitch is a morph with no click; the next wave of a crossfade starts at the phase of the one it leaves.

## The rest of the voice

After the oscillator: a low pass filter (cutoff, resonance, filter envelope amount in octaves, key tracking) and an amp envelope with
the RC curves of the other synths, and a level. These are what the wavetable synth has, with the same message names (`cutoff`, `resonance`,
`ampAttack`...), so a script and a mixer treat them alike.

A third envelope moves the **position**: `PosEnv` (attack, decay, sustain, release as the others; messages `posAttack`, `posDecay`...) and `PosEnvAmount`
(`posEnvAmount`, -1 to 1: how far of the whole table the position goes at the full of the envelope; 0 moves nothing; the envelope runs with every note either way,
one more for each voice, so that an amount that comes in during a note meets the envelope the note is in). A fast, falling one is
a strike (the note starts on a brighter frame and settles); a slow one is a bloom (the note opens through its table); a negative amount goes the other way.
It is also the matrix source **position env**, so it can move the filter or the detune with the position.

## The second sequence

`StepsB`, `ModeB`, `RateB` (its speed against the first: 1.5 is a fifth faster) and `LevelB` (0 is off, and costs nothing) make a second
sequence that is played with the first. Sequences of different lengths drift against each other and come back after the least common multiple
(three steps against four meet every twelve); the same figure at `RateB` 1.0125 phases, as in Steve Reich's pieces. Both read the same `Tables`. While the matrix
moves the level of the second, it goes on at its own pace when it is silent, so it comes back where it would be.

## Modulation

The matrix of the other synths (12 slots, `blocks/modmatrix`), made with `NewSteps` so that it also has the sources of the steps:

* **step position** (0 to 1 over the step that sounds in the first sequence), **step number** (the first step 0, the last 1), **motion** (the lane
  of values of the steps) and **motion b** (the lane of the second sequence, at its own steps: two lanes that drift against each other, as the sequences do).
  A filter that closes over every step plucks every step again; the step number moves the pitch up an octave over the sequence;
  the motion lane moves the cutoff or the detune with a pattern of its own.
* the usual: filter envelope, amp envelope, **position env**, two LFOs, velocity, key, a random value for the note, the mod wheel, and four values cabled in.
* the destinations: position, cutoff, resonance, pitch, detune, spread, level, **rate** (the speed of both sequences), **rate b**, **level b**, and the LFO
  rates. The level destination is in the setting itself (absolute), the others as the wavetable synth has them.

A voice also has the **unison** of the wavetable synth (1 to 7 oscillators, detune in cents, stereo spread), the pitch bend, the mod wheel and the aftertouch.

## How it is built

* **One oscillator at a time** per sequence, two during a crossfade (the wave that goes and the wave that comes), each through the unison. Each reads a
  `wavetable.Reader`: the frames and the band limited level of a step are found once, when its table, position or pitch change, and not every sample
  (for a note that is not moved by the matrix or by bend, a voice costs 3.7 ms of CPU per second of audio for one sequence of four steps with crossfades; where something changes the pitch or the position at each sample, the cursor is built again at each, and the cost is nearer the old one, against 20.7 before and 11.7 for a wavetable voice).
  The band limited level is picked for the highest unison oscillator, so a high step does not alias.
* **Tempo**: the length of a step in samples is `Length * (60 / BPM / 4) * sampleRate / Rate`, worked out every buffer from the tempo of
  the patch (`v.BPM()`), so a tempo change moves the sequence at once. The end of a step is a crossfade of at least a millisecond whatever moves it:
  a rate that rises in the middle of a step starts the crossfade at once, and the rate does not move a crossfade that has begun.
* **Editing**: `Describe(cfg)` gives the settings as groups of the other synths do: sixteen groups *Step 1..16* for the first sequence and eight
  *Step B 1..8* for the second (wave, position, pitch, level, length, fade, motion each), `stepCount` and `stepCountB` for how many play. A field of a step
  that does not play yet is kept, and a field of a step past the end makes a new step without making it play. `Config.TableNames` names the waves.
  The messages are `step3Level`, `stepB2Position` and so on, and `steps` / `stepsB` with a list of `Step`.
* **Poly**: `NewPoly(cfg, voices)` as the other synths.
* **Tables**: a table of a preset is named by a spec (`ResolveTable`): `pdSaw` is a generated table (`gen.Names`), `wav:DN Harm.wav` a wav table of
  frames of 2048 samples, and `wav:DN Harm.wav|harmonium` the same with the generated table to play when there is no such table. The eighteen wav tables
  the presets use are **embedded** (`tables/*.w16`, 7 MB: 16 bit, deflated; see `tables/README.md`), so these presets sound the same everywhere and need no
  assets. A wav spec is made from, in this order: a file in `TableDir` (or the directory `PSALM_WAVETABLES` names), if one is set (so your own file of the
  name of an embedded one wins); the embedded table; a file of `assets/wavetables2048` (found from the working directory and from the program up);
  the fallback. `TableFound(spec)` says whether it will be as named. `Config.TableSpecs` keeps the specs, `TableNames` the labels (`TableLabel`).
* **Saving**: `Marshal(cfg, embed)` writes a preset as JSON and `Unmarshal` reads it back. A table is saved by its spec (small), or, with `embed`, as its
  samples (8 KB a frame: a table of 64 frames is 700 KB), so the file stands alone; a table with no spec (made or changed by hand) is always saved as its
  samples. Read back, a preset has the same settings and the same sound.

## Presets

103 presets, in kinds of sound that say what they do in time (`synths/category`): **Figures** (a key plays a whole pattern, each step plucked again by the
filter), **Voice** (words of vowels that go round), **Morphs & stairs** (a table that moves in steps), **Polymeter & phasing** (two sequences of
different lengths, and one figure against itself), **Chops & gates** (gates cut from waves and rests, an echo whose repeats change wave),
**Ratchets & bounces** (steps that get shorter or longer) and **Nature** (stars, clouds, water, rain, wind, thunder, birds and crickets: two sequences of lengths with no common factor, so nothing repeats the same way twice), everyday sounds (basses, pads, leads, keys, a brass, a bell) in which the timbre moves while the note sounds: in a groove, a little arpeggio, a gate or a slow morph. Then there are bells and gongs (a long ring, music boxes, gamelan, chimes), and phasing (one figure on both sequences, the second a little faster, its speed moved by a slow LFO). Most presets use the matrix: slow LFOs on the cutoff and the position, a velocity that opens the filter, a random value a note, and, for the second sequence, its level and speed on LFOs; `TestPresetsAreModulated` checks that the matrix is heard. The full list is in [presets](../presets/wavesequence.md).
The figures are made for 100 to 130 bpm; the everyday ones are no plain pads or leads: the sequence is what they are made of. Their levels are calibrated like the others'
(`presetlevels.go`, written by the calibration; `synths/levels` checks them, the click sweep and the alias scan include them).

    go run ./cmd/examples/wavepresets                        all of them, two bars each (about 4 minutes)
    go run ./cmd/examples/wavepresets -kind Figures          one kind of sound
    go run ./cmd/examples/wavepresets -only glassFigure      one preset
    go run ./cmd/examples/wavepresets -list                  the names, by kind

`go run ./cmd/examples/wavesequence` is a tour of the settings (fifteen demos), and `go run ./cmd/examples/wavemini` a minute of music made of them. `go run ./cmd/examples/wavecross` is a second miniature, light (never more than three parts at once) and warm, about the cross, in short sections that each show one thing, and it goes three rounds, each with other presets, another tune and another rhythm: a bell with its echo, a pad that moves by itself, the phasing mallet, the sparkle figure, a tune inside one note.

Six of the presets are on wav tables (embedded: they need no assets), and show the third envelope and the lane of the second sequence: `icarusBellFigure` and
`terraBendPluck` (a struck position that settles), `foldSweepBass` (a fold that closes on every note), `harmBloomPad` (a pad that blooms),
`pulsePhaseLead` and `vsMorphPad` (the motion lane of the second sequence moving the position and the filter).

Ten more are on the strings, pipes, vector morphs, additive bells, random spectra, Terra and Buchla tables: `stringBloom` and `pipeBreathLead` (strings and pipes whose
position opens through each note), `glassLattice` (eight steps against five, a motion lane on each sequence), `bellGarden` (13 steps against 7), `colorWheel` (a
different colour at every step), `metalPlate` (a struck plate that darkens as it rings), `dawnSub` (a sub bass that opens and closes), `terraKeys` (a gated figure),
`phasingPipes` (the same figure on both sequences, the second a little faster) and `weaveStrings` (three against four, a string against a bell).

## Not yet

* A patchbay editor of its own (the steps as a row of cells): the generic editor draws the step groups.
* Saving a preset with its tables from the patchbay (the file format is there: `Marshal`).
