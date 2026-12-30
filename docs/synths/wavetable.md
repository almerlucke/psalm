# wavetable

`synths/wavetable`

A wavetable synth: the oscillator plays one frame of a table (a single cycle) and morphs through the
frames as the **position** moves from 0 to 1. Stacked in unison, with a sine sub and a state variable
filter. Tables are loaded from sound files of consecutive frames, like the 2048 sample tables in
`assets/wavetables2048`.

```go
table := wavetable.MustLoad("assets/wavetables2048/DN Harm.wav", 2048)
pad := wavetable.NewPoly(wavetable.PadPreset(table), 16).AddTo(p)
```

`wavetable.New(cfg)` creates a single voice, `wavetable.NewPoly(cfg, n)` a `poly` synth with `n`
voices.

## Tables

| Function | Meaning |
|---|---|
| `Load(path, frameSize)`, `MustLoad` | A table from a sound file (first channel) of consecutive frames |
| `NewTable(samples, frameSize)` | A table from samples |
| `FromFunc(numFrames, frameSize, f)` | A table from a function of the position and the phase. Every cycle is drawn 16 times oversampled and reduced to the harmonics that fit, so shapes with jumps (pulses, sync) come out practically alias free |
| `FromHarmonics(numFrames, frameSize, f)` | A table from the amplitudes of the harmonics (sines) of every frame, exact |
| `FromSpectrum(numFrames, frameSize, f)` | A table from the sine and cosine amplitudes of the harmonics, for control over the phases |
| `Basic()` | Sine, triangle, sawtooth and square, played when the config has no table |
| `table.Save(path)` | Writes the table as a 32 bit float WAV of consecutive frames, the format most wavetable synths load |

Every frame gets its DC removed, the table is normalized to a peak of 1. Each frame is stored as
band limited levels, each with half the harmonics of the one before. A note reads the levels whose
highest harmonic stays below the Nyquist frequency, crossfading between them as the pitch moves, so
high notes and glides never alias. Load a table once and share it between voices and synths.

## Generated tables

`synths/wavetable/gen` generates tables (2048 sample frames): every generator sweeps one synthesis
parameter over the frames, so moving the position plays the sweep.

```go
pad := wavetable.NewPoly(wavetable.PadPreset(gen.Random(64, 6, 48, 7)), 16).AddTo(p)
_ = gen.Fold(64, 6, 0.2).Save("fold.wav")
```

| Generator | The position sweeps |
|---|---|
| `Brightness(numFrames)` | From a sine to a full sawtooth, the harmonics fading in from low to high like an opening lowpass |
| `PWM(numFrames, minWidth)` | A pulse from a square to `minWidth` (for example 0.02) |
| `Sync(numFrames, maxRatio)` | A hard synced sawtooth from ratio 1 (a plain sawtooth) to `maxRatio` times the cycle |
| `FM(numFrames, ratio, maxIndex)` | Two operator FM, the index from 0 (a sine) to `maxIndex`. The ratio is a whole number: 1 brightens towards a sawtooth, higher ratios give bells and metal |
| `Fold(numFrames, maxGain, bias)` | A sine into a wavefolder, the gain from 1 to `maxGain`. A bias (-1 to 1) adds even harmonics |
| `Vowels(numFrames, pitch)` | Through the vowels a, e, i, o, u: a voice like spectrum shaped by formants placed for a note of `pitch` Hz, most natural near that pitch |
| `Drawbars(numFrames, numHarmonics)` | Organ harmonics fading in one by one, from the fundamental to `numHarmonics` |
| `Random(numFrames, keyframes, numHarmonics, seed)` | Smooth crossfades between keyframes of random spectra, every seed another table |
| `Filter(numFrames, q)` | A resonant lowpass opening over a sawtooth, the cutoff from the fundamental to harmonic 128 (`q` 0.7 smooth, 4 sharp, 10 whistling) |
| `Resonance(numFrames, maxRatio)` | The resonant waveform of phase distortion synths (Casio CZ), the resonance rising to `maxRatio` times the cycle |
| `OddEven(numFrames)` | Odd harmonics only (hollow, square like), through all (sawtooth), to the fundamental with only even harmonics |
| `Comb(numFrames, maxDelay)` | A sawtooth mixed with a copy delayed up to `maxDelay` (0-0.5) of the cycle, notches like a flanger. Half a cycle cancels the odd harmonics, an octave up |
| `Saturate(numFrames, maxDrive)` | A sine into a soft clipper, the drive from 1 to `maxDrive`, towards a square |
| `Quantize(numFrames, minLevels)` | A sine at fewer and fewer levels, from 8 bits (256) to `minLevels` |
| `Steps(numFrames, minSteps)` | A sine held in fewer and fewer steps per cycle, from 256 to `minSteps`: mirror images around multiples of the step count, the stair case sound of early wavetable synths |
| `PhaseDistortion(numFrames, mode)` | The phase of a cosine bent more and more (Casio CZ): a sine into a sawtooth (`PDSaw`), a square (`PDSquare`), a narrowing pulse (`PDPulse`), a squeezed sine (`PDDouble`) or a skewed one (`PDBend`) |
| `Walsh(numFrames, maxSequency)` | Through the walsh functions, the square wave relatives, from the first to the one of sequency `maxSequency`: square, then digital and buzzing |
| `Karplus(numFrames, maxRounds, seed)` | A plucked string dying away: a cycle of noise losing its highs round after round, the strength kept the same |
| `SelfFeedbackFM(numFrames, maxFeedback)` | One operator that modulates itself, the feedback from 0 (a sine) through a sawtooth to pitched noise |
| `RingFM(numFrames, ratio, maxIndex)` | A sine times an FM tone: a sparse, metallic spectrum with no fundamental at index 0 |
| `Modulo(numFrames, maxGain)` | A sine that wraps around instead of folding, the gain from 1 to `maxGain`: digital, edgy |
| `SawFM(numFrames, ratio, maxIndex)` | A sawtooth whose phase is modulated by a sine, the index from 0 to `maxIndex` cycles |
| `Bell(numFrames)` | A struck bell: sparse high partials that die faster the higher they are, until a soft tone is left |
| `Stretch(numFrames, maxStretch)` | A sawtooth whose partials are pushed apart (partial k at harmonic k times the stretch): sparse and metallic, like a stiff string |
| `NoiseTilt(numFrames, maxTilt, seed)` | A fixed cycle of noise whose highs go away as the position rises, from a hissing buzz to a rough low tone |
| `HarmonicWalk(numFrames, maxHarmonic)` | One harmonic at a time, crossfading up from the fundamental to the `maxHarmonic`'th |
| `StackedFM(numFrames, ratio1, ratio2, maxIndex)` | Three operators in a chain: dense, glassy and clangorous sidebands |
| `BowPoint(numFrames, minWidth)` | A string plucked or bowed at a point along it: from the middle (only the odd harmonics, hollow) to near the end (all of them, bright) |
| `Mallet(numFrames)` | A struck bar, the fundamental with the partials at 4 and 10 times (a marimba), and 6 and 8 more of them as the position rises (a vibraphone) |
| `Tine(numFrames)` | An electric piano tine: a strong second harmonic that falls away, and the bark of a high partial that rises |
| `Reed(numFrames)` | A clarinet: the odd harmonics, from nearly a sine to an open, hollow tone |
| `Octaves(numFrames)` | A stack of octaves (1, 2, 4, 8, 16 times the pitch) whose weight moves up from the fundamental |
| `Pipe(numFrames)` | A flue pipe, from a flute (nearly pure) to a full principal |
| `Wah(numFrames)` | One soft peak of harmonics that moves up the spectrum: a wah pedal or a band pass sweep |
| `TriFold(numFrames, maxGain)` | A triangle folded through a sine, a smoother fold than `Fold` |
| `Chaos(numFrames)` | The orbit of the logistic map round a cycle: a rounded square that doubles its period and ends in chaos |
| `Primes(numFrames)` | The harmonics at the prime numbers, more of them as the position rises: a hollow tone without an octave |
| `Golden(numFrames)` | The harmonics at floor(n times the golden ratio) (the Beatty sequence): an uneven, shimmering spectrum |
| `Fractal(numFrames)` | The Weierstrass function, cosines at the harmonics 1, 3, 9, 27, 81, 243 that grow equal: a wave that looks the same at every scale |
| `MetalBar(numFrames)` | The harmonics at the squares (1, 4, 9, 16, ...): the ringing partials of a struck metal bar |
| `Automaton(numFrames)` | The rule 90 cellular automaton on a ring of 48 cells, the position the number of generations: from a few bumps to a Sierpinski pattern |
| `Chirp(numFrames)` | A rising chirp in every cycle under a window that closes it: a zap, more of it as the position rises |
| `HPSweep(numFrames)` | A sawtooth with a high pass that sweeps down, from only the harmonics above the eighth to a full saw |
| `SquareSweep(numFrames)` | From a sine to a square, the odd harmonics coming in one after the other (the Microwave's 'Sqr-Sweep') |
| `Echoes(numFrames)` | A short grain with two echoes of it in the cycle, moving away from it (the Microwave's 'PercOrgan' and '2 Echoes') |
| `Fuzz(numFrames)` | A sawtooth into a hard, uneven clipper, the gain rising from 1 to 26 |
| `SineSync(numFrames)`, `PulseSync(numFrames)` | A sine and a pulse that are hard synced, the ratio rising from 1 to 7 |
| `FMPiano(numFrames)` | The electric piano of an FM synth: a carrier and a modulator at the same pitch, and a thin one at 14 times |
| `ChorusSaw(numFrames)` | A sawtooth with a copy of itself that is bent by a slow sine: phasing, the sound of a chorus in one wave |
| `Harmonium(numFrames)` | From the harmonics 1, 2 and 3 (a harmonium or an accordion) to a full sawtooth |
| `Crossfade(numFrames, shapes...)` | Through any single cycle shapes in turn: `gen.Sine`, `gen.Triangle`, `gen.Saw`, `gen.Square` or your own functions of the phase |
| `FromSound(samples, numFrames)`, `LoadSound(path, numFrames)` | Slices of a recording taken evenly through the parts that sound (silence is skipped), each looped with a short crossfade |

`gen.Named(name)` gives a ready made table by name (made once and shared, `gen.Names()` lists them: the generators above with settings that suit them, for example `pdSaw`, `walsh`, `karplus`, `bell`, `stackedFM`, and the softer and stranger ones: `bowPoint`, `mallet`, `tine`, `reed`, `wah`, `golden`, `metalBar`, `automaton`; 57 in all), and `gen.For(preset)` the table a wavetable preset is made for (`gen.PresetTables`), else the brightness table. The brightness table is a full sawtooth from a third of the way on, so a position is heard best on a table that changes along all its frames.

A slice of a recording is not a single cycle. Its 2048 samples last one cycle at 21.5 Hz, so a note
plays the slice that many times faster: at 220 Hz the recording is about 10 times sped up and
sounds bright, buzzy or vocal. Play sliced tables low and without a lowpass, near 21.5 Hz (MIDI
note 5) a slice plays at its own speed.

The additive generators (vowels, drawbars, random) spread the phases of the harmonics (Schroeder
phases): it sounds the same, but the wave has a lower peak, so the table plays louder.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `Table` | nil | The table (`Basic()` when nil) |
| `Position` | 0 | 0-1, morphs through the frames |
| `PositionEnv`, `PositionEnvAmount` | | ADSR (ms) and how far it moves the position (-1 to 1) |
| `PositionLFORate`, `PositionLFODepth` | 0, 0 | Hz and how far a sine LFO moves the position either way |
| `Normalize` | true | Brings every frame to the same loudness (quiet frames at most 4 times), so moving the position changes the timbre, not the level |
| `Unison` | 1 | 1-7 oscillators |
| `Detune` | 20 | Cents between the lowest and highest unison oscillator |
| `Spread` | 0.7 | 0-1, stereo width of the unison oscillators |
| `SubLevel` | 0 | Sine an octave below |
| `Filter` | `FilterOff` | `FilterOff`, `LowPass`, `BandPass`, `HighPass` (state variable filter) |
| `Cutoff`, `Resonance` | 8000, 0.2 | Hz, 0-1 |
| `FilterEnv`, `FilterEnvAmount` | | ADSR (ms) and the octaves it adds to the cutoff |
| `KeyTrack` | 0.5 | 0-1, how much the cutoff follows the pitch (relative to middle C) |
| `VibratoRate`, `VibratoDepth` | 0, 0 | Hz and semitones |
| `Glide` | 0 | Milliseconds from the previous note of the voice |
| `Level` | 0.6 | Output level |
| `AmpEnv` | | ADSR of the note (ms) |

Unison keeps the level of a single oscillator. With a bright table the high frames lose the
harmonics above the Nyquist frequency on high notes, so they get a little quieter there.

**Value inputs**: 1 position, 2 cutoff, 3 resonance. The position follows changes within a few
milliseconds and the filter glides over a buffer, so modulating them (for example with an LFO)
never clicks.

**Messages**: `pitch`, `frequency`, `table` (a `*wavetable.Table`), `position`, `positionEnvAmount`,
`positionLFORate`, `positionLFODepth`, `normalize`, `unison`, `detune`, `spread`, `subLevel`,
`filter` (0-3), `cutoff`, `resonance`, `filterEnvAmount`, `keyTrack`, `vibratoRate`, `vibratoDepth`,
`glide`, `level`.

## Presets

Presets take the table, every preset works with any table. Tables differ a lot in what their frames
hold, so try moving the `Position`.

| Name | Function | Character |
|---|---|---|
| `pad` | `PadPreset` | Wide, slow pad on `pdDouble`: five detuned oscillators, the position drifts and an LFO carries it on, the wheel opens the filter |
| `lead` | `LeadPreset` | Singing lead on `pdBend`: vibrato, glide, the filter envelope bends the position at every note, the wheel and the touch bend it further |
| `pluck` | `PluckPreset` | Bright pluck on `sawFM`: the position jumps up the table and falls back (RC) while the filter closes, the touch and the wheel push it |
| `bass` | `BassPreset` | Solid bass: one oscillator, a sine sub and a snapping lowpass |
| `growl` | `GrowlPreset` | Moving bass: a fast LFO rocks the position |
| `sweep` | `SweepPreset` | Evolving texture on `harmonicWalk`: the position walks through the table over four seconds, a second oscillator walks on its own with an LFO |
| `keys` | `KeysPreset` | Bell like keys on `stackedFM`: a detuned pair, struck attack, the position runs down the table as it rings, the touch and the key move it |
| `anthem` | `AnthemPreset` | Huge stack of seven wide oscillators for chords on `saturate`: an LFO, the touch and the filter envelope push the position, the wheel opens the filter |
| `strings` | `StringsPreset` | String section on `stretch`: five gently detuned oscillators, a slow bow that leans the position, a little vibrato |
| `vox` | `VoxPreset` | Vocal like lead on `vowels`: a resonant bandpass, vibrato and glide; the wheel, a random value and an LFO move the vowel |
| `brass` | `BrassPreset` | Brass section on `fm`: the filter swells open in the attack and the position with it, the touch digs in |
| `organ` | `OrganPreset` | Steady organ on `drawbars`: one oscillator with a sub, full sustain; the wheel pulls the drawbars out, a fast LFO is the rotary speaker |
| `reese` | `ReesePreset` | Reese bass: two oscillators detuned far apart, beating and phasing, with a sub |
| `acid` | `AcidPreset` | Squelchy bass line: a resonant lowpass snapping open, glide |
| `stab` | `StabPreset` | Short chord stab on `sync`: a fast closing filter, the filter envelope takes the sync out of the position |
| `drone` | `DronePreset` | Breathing drone on `vector`: seven close oscillators, very slow sweeps, a second oscillator wanders the table on its own |
| `glass` | `GlassPreset` | Thin, airy bell on `stackedFM`: a highpass removes the body, the table runs from the busy strike to the plain tone as it dies |
| `riser` | `RiserPreset` | Tension builder on `pdSaw`: over six seconds the position climbs, the filter opens and the stack spreads, hold the note |

Tables that suit them in `assets/wavetables2048`: dark and harmonic `DN Harm` and `VS Morph3`
for pads and leads, `MS 20 Pulse2 PS1` for basses, `OPFoldFMFB`, `MSelfFB02` and `Add Synth3 Icarus`
from soft to harsh for sweeps and growls, `Add Bell` and `Melda CustumWave3 IcarusBell` for keys,
`KaossDrum2` (noise like, little below a few kHz) for hits.

## Oscillator B, warp and the matrix

A second oscillator, B, reads the same table at its own position, octave, semitone and detune
(`oscBPosition`, `oscBOctave`, `oscBSemi`, `oscBDetune`) and is mixed in with `oscBLevel` (0 is off).
`warpMode` and `warp` (0-1) bend the phase of oscillator A before the table is read: bend +, bend -,
sync (the frame plays 1 to 8 times per cycle), mirror, fm b (oscillator B modulates the phase) and fm
sine (`wavetable.WarpModes`). The band limited level of the table is chosen for the steepest slope of
the warp, which keeps most of the alias out, but a warp makes corners (mirror, bend) and steps (sync) the table cannot band limit, and the FM of the warps puts sidebands past the
Nyquist frequency. `oversample` (`Config.Oversample`, 0 once, 1 twice, 2 four times a sample, the oscillators only, through `blocks/oversample`) brings those down: at C6 the sync
has 7 dB less alias at twice a sample and 13 dB at four times, the mirror 6 and 12 dB, the FM tines 30 to 60 dB; the presets with a warp have it on (1 for the sync, mirror and bend,
2 for the FM, except the noise: `windFx`). A wav becomes a table with `wavetable.Load` or
`gen.LoadSound`.

`Config.Mods` is a 12 slot [modulation matrix](../subtractive.md#modulation-matrix): sources filter env, amp env, lfo 1,
lfo 2 (plain sines, `lfo1Rate`, `lfo2Rate` in Hz, running when a slot uses them), velocity, key,
random, wheel and `Ext1`...`Ext4` (value inputs 5 to 8, `wavetable.InExt1`); destinations `position`,
`cutoff` (6 oct), `resonance`, `pitch` (24 st), `detune`, `spread`, `subLevel`, `level`, `warp`,
`oscBLevel`, `oscBPosition`, `oscBDetune` and the two LFO rates (`wavetable.Dests`).

## Oscillator B unison, additive tables

Oscillator B can be stacked like oscillator A: `oscBUnison` (1-7) oscillators spread over `oscBSpread`
cents (0 takes `detune`) and over the stereo width of `spread`, the level kept constant. In Go,
`gen.Additive(harmonics, numFrames)` builds a table from the amplitudes of its partials (index 0 is the
fundamental), and `gen.AdditiveMorph(from, to, numFrames)` crossfades between two partial lists over the
frames, so moving the position morphs one spectrum into the other. No aliasing: every harmonic is exact.
