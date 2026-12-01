# grains

`synths/grains`

A granular synth you play like any synth: every note starts a stream of grains, short windowed
slices of a **source**, played at the pitch of the note. The source is a recording, single cycle
waves, or the sound that is coming in now. Moving where the grains come from, how
dense and long they are and how much they spread turns any recording into pads, drones, keys,
textures or rhythmic stutters.

```go
choir := sndfile.MustMipMapSoundFile[float32]("assets/sounds/various/mixkit-angelical-choir-654.wav", 4)
pad := grains.NewPoly(grains.ChoirPad(choir, 60), 12).AddTo(p) // sample, root note
pad.ValueIn(lfo.New(true, 0.05, 0.2, 0.8, lfo.Sine).AddTo(p), 0, 1) // slowly move the position
```

`grains.New(cfg)` creates a single voice, `grains.NewPoly(cfg, n)` a `poly` synth with `n` voices.
Use mipmapped sound files, so grains that play faster don't alias.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `Sample` | | The recording (`sndfile.SoundFiler[float32]`) |
| `Source` | | Any other [source](#sources), read in place of `Sample` |
| `SourceKind` | `SourceRecording` | What the settings pick to play: `SourceRecording`, `SourceWave` (the shared oscillator) or `SourceLive` (the grain buffer called `Buffer`) |
| `Wave` | 0 | The wave of `SourceWave`: 0 sine, 1 triangle, 2 saw, 3 square, 4 as the position says |
| `Buffer` | `live` | The name of the recorder `SourceLive` plays |
| `SoundBank` | | Optional, notes pick a sample with the `sound` key |
| `RootNote` | 60 | MIDI pitch of the recording: playing this note plays it at its own pitch |
| `Position` | 0.3 | 0-1, where in the recording the grains come from |
| `Scan` | 0 | How fast the position moves: 0 freezes a moment, 1 is the original speed, negative goes backwards. The position restarts at every note |
| `Spray` | 0.05 | Seconds, random spread of the grain positions |
| `Density` | 30 | Grains per second |
| `Sync` | 0 | Beats between the grains, following the tempo (0: `Density`); 0.25 is a grain every sixteenth |
| `GrainSize` | 120 | Milliseconds |
| `PitchSpread` | 0 | Semitones, random detune per grain (chorus, smear) |
| `Octave` | 0 | 0-1, chance a grain plays an octave up (sparkle, shimmer) |
| `StereoSpread` | 0.5 | 0-1, random pan per grain |
| `Window` | `WindowHann` | The window a grain starts from: `WindowHann`, `WindowGauss` (a bell), `WindowTukey` (a flat middle) or `WindowTriangle` |
| `Shape` | 0 | 0-1, from that window to a percussive one |
| `Reverse` | 0 | 0-1, chance a grain plays backwards |
| `Jitter` | 0.3 | 0-1, randomness of the time between grains |
| `VelocityDensity` | 0 | 0-1, how much the note velocity raises the density |
| `Scale` | | Hold the pitch of every grain to a scale: the semitones above its root (`grains.ScaleNamed("minor")`) |
| `ScaleRoot` | 0 | The root of the scale, as a MIDI pitch (any octave) |
| `Stack` | | Every grain is a chord: one grain for each of these semitones above the pitch (`0, 4, 7`) |
| `Streams` | | A value for each grain from a list or a generator, see [streams](#streams) |
| `Filter` | `FilterOff` | A filter on every grain: `FilterLowpass`, `FilterHighpass` or `FilterBandpass` |
| `Cutoff`, `Resonance`, `KeyTrack` | 4000, 0.2, 0 | Hz; 0-1; 0-1, how much the cutoff follows the pitch of the grain |
| `Mods` | | The [modulation matrix](#filter-modulation-feedback-stretch-and-slices): four slots of a source, a destination, an amount and a rate |
| `Feedback`, `FeedbackTime`, `FeedbackPitch` | 0, 0.35, 0 | The chance that a grain plays what the voice itself played a moment ago; seconds back; semitones added |
| `Stretch` | 0 | Time stretch: the recording moves this many times slower (4 is four times as long; negative goes backwards) at the same pitch. 0 is off, `Scan` is used |
| `Overlap` | 0 | The number of grains that sound at once; the density follows the grain size (0 is off) |
| `Slices`, `Slice` | off, 0 | Markers in a recording or in the live sound: `SliceChoices` (off, onsets, 4, 8, 16, 32 equal parts); which one the grains play (in a live sound 0 is the newest) |
| `Model`, `ModelTime`, `ModelA`, `ModelB`, `ModelRhythm`, `ModelFloor`, `ModelSpread` | off, 1, 0.8, 0.3, 1, 0.004, 0 | A [model](#models): a system that moves from grain to grain (`ModelNames`: off, bounce, lorenz, rossler, thomas, aizawa, halvorsen, pendulum, threebody, string, kuramoto, lotka, billiards, hawkes, levy, automaton, life, logistic, circle); `ModelTime` the time scale in seconds, `ModelA` and `ModelB` its two settings; with `ModelRhythm` 1 the model says when the next grain comes; `ModelFloor` is the shortest time between two grains of a model (a ball that keeps bouncing runs into a buzz at 4 ms, a hiss of grains; at 0.08 s it stops as a quick roll); `Follow` names a grain buffer the sources `follow level` and `follow bright` measure; `ModelSpread` (0 to 1) makes every voice a model of its own, a little different (time scale up to a third, setting up to 0.1, the start), so the notes of a chord are a flock |
| `Glide` | 0 | Semitones: every grain begins this far above its own pitch (below, when negative) and glides to it in the first third of its length: a drop (a bubble rises: negative), a chirp, a bloop |
| `Tune` | 0 | 0-1, how far every grain is pulled to the nearest note (or tone of `Scale`) from the pitch the source has where the grain starts |
| `LoopBPM` | 0 | The tempo of a recording that is a loop: the position then goes at the tempo of the patch, the pitch stays (0 is off) |
| `Normalize` | true | Play every recording at the same loudness (measured over the parts that sound) |
| `Level` | 1 | Output level |
| `AmpEnv` | | ADSR of the whole note (ms) |

The level stays about the same when the density, grain size or window shape changes. Notes take
an optional `velocity` (0-1, default 1), the note amplitude sets the volume.

**Value inputs**: 1 position, 2 density, 3 scan, 4 spray, 5 grain size. They only affect new
grains, so modulating them never clicks.

**Messages**: `pitch`, `frequency`, `velocity`, `sound`, `rootNote`, `position`, `scan`, `spray`,
`density`, `sync`, `grainSize`, `window`, `scale`, `scaleRoot`, `stack`, `pitchSpread`, `octave`, `stereoSpread`, `shape`, `reverse`, `jitter`,
`level`, `filter`, `cutoff`, `resonance`, `keyTrack`, `mod1Source`/`mod1Dest`/`mod1Amount`/`mod1Rate` (to `mod4`), `feedback`, `feedbackTime`, `feedbackPitch`, `stretch`, `overlap`, `slices`, `slice`, `tune`, `loopBPM`; the lists `positionSeq`, `intervalSeq`, `pitchSeq`, `sizeSeq`, `panSeq`, `ampSeq`, `cutoffSeq` and `sliceSeq` (see [streams](#streams)); `source` (a number: the choice recording, wave or live; a `Source`: any source), `wave`, `buffer` (a name), `sources` (sources made by a patch). `scale` and `stack` take a list, a name or the number of the choice shown in the editor.

## Sources

What the grains read is a `grains.Source`. A grain asks the source where it starts (`Locate`) and reads its samples a block at a
time (`Read`), so a source costs one call per grain and buffer. Set `cfg.Source`, or send `source` in a message:

| Source | Made by | What it is |
|---|---|---|
| recording | `grains.NewSampleSource(file)` (what `Sample` makes) | a sound file with its mipmaps; the position is where in the file |
| oscillator | `grains.NewOscillator("sine", "saw")` | single cycle waves (`sine`, `triangle`, `saw`, `square`); the position picks the wave. A grain is a burst of a wave at the pitch of the note (the root note 60 plays 261.6 Hz); the waves are made of their harmonics, fewer in the levels that are read fast, so high notes do not alias |
| live | `rec := grains.NewRecorder(8)`; `rec.Source()` | the last seconds of the sound that comes in. The recorder is a module with a stereo input that passes the sound on; the position is how far back the grains look (0 is now, 1 the oldest second). A grain that reads faster than the sound comes in is kept further behind, so it never reads what is not there yet. `rec.Freeze(true)` holds a moment |

```go
rec := grains.NewRecorder(8)
// the sound to listen to goes to the input of rec like to any effect, its output on to the mixer
cfg := grains.DefaultConfig()
cfg.Source = rec.Source()
cfg.Position = 0.2 // listen to what was played a second and a half ago
synth := grains.NewPoly(cfg, 8).AddTo(p)
```

| spectral | `grains.NewSpectral(file, frames, size)` | a recording with its spectrum held still: `frames` places of it, each the magnitudes of its spectrum with new phases, made into a loop of `size` samples (a power of 2, 16384 is about a third of a second) with no attack. The position picks the frame, so it moves from one held moment to the next |
| bloom | `grains.NewBloom(file, response)` | a recording convolved with an impulse response (a room, a plate, a bell): every grain is the sound with its tail. At most 30 seconds of the recording and 6 of the response, as loud as the recording |

In the box of sounds of a patcher module: `still spectral file.wav 62` and `room bloom file.wav response.wav 62`.

A source that has a pitch (`Pitched`: `PitchAt(frame)`) can be tuned. A recording is tracked once, in the background (a normalized square difference, 70 Hz to 1 kHz, every 20 ms), so `Tune` works a moment after the recording was first played; a live source is tracked where every grain starts, in the sound just before it. `Tune` moves the speed of a grain by the little that puts the pitch it will have (the pitch of the sound there, plus the note against the root) on the nearest semitone, or the nearest tone of the `Scale`: out of tune singing is put right, and a mistake of an octave in the tracking changes nothing.

Voices can feed each other: a voice plays into a grain buffer with a name and another listens to that name (`SourceLive`). It takes no cable back, so two voices can listen to each other's buffers; a grain looks back a little (the position), so the sound goes round with that delay.

A source of your own implements the interface (`Rate`, `Span`, `Depth`, `Loudness`, `Locate`, `Read`, `Ready`).

## Streams

The settings are one value for all grains. A **stream** gives the value for each grain that starts, in the order they start:

```go
cfg.Streams = grains.Streams{
	Position: func() grains.Stream { return grains.Gen(rwalk.New(0.5, 0, 1, 0.1, rwalk.Bounce)) }, // a walk over the source
	Interval: func() grains.Stream { return grains.Seq(0.125, 0.125, 0.25) },                       // a rhythm
	Pitch:    func() grains.Stream { return grains.Seq(0, 7, 12, 7) },                              // semitones above the note
}
```

| Stream | The value is | Replaces |
|---|---|---|
| `Interval` | seconds until the next grain | `Density`, `Jitter` and `Sync` |
| `Position` | 0 to 1, where the grain looks (the scan moves it on) | `Position` |
| `Pitch` | semitones added to the pitch of the note | |
| `Size` | milliseconds | `GrainSize` |
| `Pan` | 0 to 1 | `StereoSpread` |
| `Amp` | the level of the grain; 0 is a rest, no grain | |
| `Cutoff` | Hz, the cutoff of the filter of the grain | `Cutoff` |
| `Slice` | the slice the grain plays (counting from 0, round and round) | `Slice` |

`grains.Seq(values...)` cycles a list, `grains.Gen(g)` takes any generator of genny (`genny.Generator[float64]`: a walk (`rwalk`) or a ramp for the
`Position`, a distribution (`gaussian`, `exponential`) for the `Interval`, a map of a sequence of scale degrees for the `Pitch`); a generator that ends goes on with
its last value. The functions make a stream for each voice, so the voices of a poly synth do not share a place in a list. Streams start
over at every note. From a script of the patcher the same lists are sent with `set({positionSeq: [...]})`; see the
[grains help](../../modules/controls/panel/patcher/help/grains.md).

## Filter, modulation, feedback, stretch and slices

- **Filter**: every grain has its own state variable filter (low, high or band pass), its cutoff from the setting, a `Cutoff` stream, the
  modulation, and the pitch of the grain (`KeyTrack`). A cutoff that changes per grain makes a cloud that is bright and dark at once.
- **Modulation**: four slots. A *source* (`lfo` of `Rate` Hz, `random` for each grain, `rise` from 0 to 1 over the first `1/Rate` seconds of the note,
  `velocity`, `envelope` of the note volume, `gauss` a bell of chance for each grain, `walk` a random walk that moves a little with every grain, `count` how many grains sound now (0 to 32), `alternate`, `model x`, `model y`, `model z` (the outputs of the model), `golden` (a number for each grain that never comes twice and fills the range evenly: the golden ratio), `noise` (smooth noise that moves `Rate` times a second to a new value) and `follow level` and `follow bright` (0 to 1: how loud and how bright the grain buffer named by `Follow` is now) -1, 1, -1, 1) times the *amount* (-1 to 1) moves a *destination* of every grain that starts: the
  `position` (by the amount), the `pitch` (12 semitones), the `size` (2 octaves), the `pan`, the `level` (1 + value), the `cutoff` (4 octaves), the `density`
  (2 octaves faster) or the `spray` (half a second more). Slots that go to the same destination add up.
- **Feedback**: the voice keeps the last seconds of what it played. With `Feedback` a share of the grains plays that instead of the source,
  `FeedbackTime` seconds back and `FeedbackPitch` semitones higher: echoes that feed on themselves, and swells that climb an octave with every
  round (12). The ring is soft limited, and the grains of it are a little quieter than the others, so it dies away.
- **Time stretch**: `Stretch` 4 moves the position at a quarter of the speed of the recording and leaves the pitch alone (a negative number goes backwards).
  `Overlap` makes the density follow the grain size, so that many grains sound at once whatever the size: a smooth stretch without a setting to match.
  Long grains (200 ms and more), a small `Spray` and an `Overlap` of 4 or more are the settings of a stretch.
- **Slices**: `Slices` puts markers in the recording, at its onsets (where the level jumps by 6 dB) or in 4 to 32 equal parts. `Slice` picks one; the
  position is then a place in the slice, the scan goes round in it and the spray stays inside it. The `Slice` stream (`sliceSeq`) picks a slice
  for every grain: a recording played as a beat.

## Models

A model is a system with a state that moves on once for every grain that starts: where a ball is, how hard it hits. A grain made when a model has stepped
knows where the system is, and the time to the next grain can come from the model as well. Every note makes a new one (the velocity of the note is the energy it begins with), so a note
is a throw. The outputs of the model go to the modulation matrix as the sources `model x` (-1 to 1), `model y` and `model z` (0 to 1), and `ModelRhythm` (1: on) lets it set the time between the grains instead of the density. It
is deterministic for a seed (the random numbers of the voice).

- **bounce**: a ball that is thrown and falls back. Its flight is `ModelTime` seconds at the start (less when the note is soft: from half the time up) and every bounce is `ModelA`
  times the one before, so the grains come at the impacts of a ball (a geometric series: 0.8, 0.64, 0.51 ... of the first flight), a ratchet that speeds up to a buzz until the
  impacts run together (4 ms). The ball rests for a while (0.4 to 0.8 of the time scale) and is thrown again, 0.7 to 1 as hard. `ModelB` is the speed sideways between two walls
  (the wall turns it back): `model x` is where it is. `model y` is how hard it hits (1, then less: a level that is turned down with an
  amount of -1 grows as the bounces go on), and `model z` how far the throw is (0 at the throw, 1 at the rest: a pitch that climbs, a cutoff that opens). The level of
  the grains is not made up for the changing density, so a buzz is louder than a slow bounce: turn it down with `model y`.
- **lorenz**, **rossler**, **thomas**, **aizawa**, **halvorsen**: attractors, systems of three equations whose path goes round in a loop that never
  repeats and never leaves its region. The grains sample the path: `ModelTime` is the seconds of one turn about the attractor (the speed of the
  system), `ModelB` how far the path moves between two grains (0.02 of a turn to 0.32), and `ModelA` the setting of the equations, from steady
  (a point or a plain loop) to chaotic (for the Lorenz system the rho from 10 to 40: it settles in a point up to 24.7 and is the butterfly above it; for
  the Halvorsen a plain loop at the bottom and chaotic from the middle up). The outputs are the three axes, whatever the setting: `model x` (-1 to 1)
  and `model y` and `model z` (0 to 1) follow the range the path has been in, so a system that has settled stays a quiet line and a wild one fills the range.
  With `ModelRhythm` the time to the next grain is shorter when the path goes fast (the sharp turns) and longer when it is slow (0.3 to 1.7 of the usual one).
  Every note starts the path at a place of its own (its velocity), six turns before the first grain so it is on the attractor, and the same note
  is always the same path.

- **pendulum**: a double pendulum, two unit rods with unit masses. The setting is the friction: at the bottom the swings die away, at the top they never do, and the pendulum
  flips over and is chaotic. The outputs are the two angles and the speed of the first; the grains are quick at the fast swings.
- **threebody**: three bodies of the same mass that pull each other, softened and in a weak bowl, begun on the figure eight; the setting is how far from it they begin (0: the dance, 1: a tangle).
  The outputs are the three distances between them.
- **string**: six masses on springs between two walls, plucked at a place that depends on the velocity of the note, with springs that get stiffer when they are stretched (the setting): the energy
  runs from mode to mode and back. The outputs are the first, the third and the fifth mass.
- **kuramoto**: eight oscillators with speeds of their own that pull each other (the setting is the pull): weak, they go their own ways, strong, they fall into step. The outputs are the mean phase,
  how much they are in step and where the first one is; the grains come close together when they are in step.
- **lotka**: prey and predators, round and round in a loop (the setting is the growth of the prey, the loop is as large as where it began). The outputs are the logarithms of both and the one against the other.
- **billiards**: balls in a box, hard and without loss, that go straight until they hit a wall or each other: every hit is a grain, and where it is and how hard it is are the outputs
  (`model x` is the place along the box, `model y` across it, `model z` how hard). The setting is the number of balls (2 to 8), `ModelB` their size, `ModelTime` the seconds to cross the box.
  Several balls are a polyrhythm that changes as they collide.
- **hawkes**: events that make events, a Hawkes process: every event raises the chance of the next ones and the rise dies away, so they come alone or in bursts. The setting is how many events an event
  makes (0 to 0.95: the nearer to 1 the longer the bursts), `ModelTime` the mean time between the events of the background. The outputs are the chance now, how long the burst is, and a place
  from the golden sequence.
- **levy**: a flight in a square of mostly small steps and now and then a very long one; the setting is how heavy the tail is, `ModelB` the size of the small steps. After a long step it is quiet for longer.
- **automaton**: a row of sixteen cells in a ring that follows a rule in every grain; the setting picks the rule (90, 150, 22, 110, 54, 73, 45, 30: from orderly to chaotic). The outputs are the numbers
  of the two halves of the row and how many cells are on; a full row is quick, an empty one slow. A row that dies or goes into a loop is lit again at a place.
- **life**: the game of life on a torus of eight by eight, sown thickly or thinly by the setting, sown again when it has died or stands still. The outputs are how the living are divided over the left and
  the right, how many there are and how many are born.
- **logistic**: the map x -> r x (1 - x), `ModelA` the r (2.9 to 4): a steady beat at the bottom, a limping one, a gallop at four values and a tumble in chaos, with windows of order. The time to the
  next grain follows the number, so the rhythm of the map is what is heard.
- **circle**: the circle map, a place on a circle that moves by a step (`ModelB`) and is pushed by a sine of itself (the setting, 0 to 1.6): without a push the steps are the same, with a push the beat locks
  to a rhythm that repeats after a few steps (the tongues of Arnold), at 1 it is critical.

Every model is made new by a note, and with `ModelSpread` by every voice of a chord. The sources `golden`, `noise` and `follow level` and `follow bright` of the modulation matrix are
independent of them; the first scatter and drift the position and the pitch better than chance does, the others let another sound move the grains: a grain buffer that is named in `Follow` (a drum that
comes in makes the grains denser, a chord opens a filter) and a voice can be fed by the sound of another that way and the other way round.

## Presets

Presets take the sample and its root note, every preset works with any recording:

| Name | Function | Character |
|---|---|---|
| `choirPad` | `ChoirPad` | Slow, wide pad of long grains drifting through the sample |
| `frozenDrone` | `FrozenDrone` | One frozen moment, a living drone |
| `glassKeys` | `GlassKeys` | Playable keys: dense short grains, a plucked envelope, denser when played harder |
| `texture` | `Texture` | Restless cloud: wide spray, pitch smear, reversed grains |
| `stutter` | `Stutter` | Rhythmic, percussive grains repeating small pieces |
| `shimmer` | `Shimmer` | Bright pad with grains an octave up |
| `pluck` | `Pluck` | Short plucked tone |

Many recordings only sound in part of the file (a decaying keys sample, a phrase with pauses), set
`Position` to a part that sounds.
