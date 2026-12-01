# grains

A **granular sampler** you play like any synth. Every note starts a stream of grains: very short windowed slices of a recording, played at the pitch of the note. Moving where the grains come from, how dense and long they are and how much they spread turns any recording into pads, drones, keys, textures or a rhythmic stutter. It takes `notes`.

## What is on the module

- **source** (the first group) says what the grains play: a **recording**, a single cycle **wave**, or **live** (the sound a [grain buffer](grainbuffer.md) hears). A new module plays a choir (when the folder has it), so the first note already sounds.
- The box **recordings** is a list of sounds to play with the source **recording**: a line each, a name, a file and the MIDI pitch the recording is at (60 without): `choir assets/sounds/chants/Johannes.Hymnus.wav 62`. The first line is what plays; a [script](script.md) can pick another with `set({sound: "name"})`. A line may also be a sound that is made: `tone osc sine saw` (single cycle waves) or `me live` (a grain buffer): a script picks those by name too. A text that cannot be read (a missing file) is reported and leaves the sound as it was.
- The box **grain buffer to listen to** is the name of the grain buffer that the source **live** plays (`live` unless you named it otherwise).
- The groups: **Source** (where the grains are taken from), **Grains** (how often, how long, what shape), **Pitch** (a scale, chords, scatter), **Output** (stereo, level, and the envelope of a note). Rest the pointer on any control to read what it does.
- The **Note volume** envelope is the volume of a whole note: how fast it comes in when a key is pressed (A), how far it falls while the key is held (D, to the level S), and how long it fades after the key is let go (R). It is not the shape of a grain: that is **window** and **shape**.
- A script can do more than the controls: it gives every grain its own value (see below).

The presets are ways of using the grains (`choirPad`, `frozenDrone`, `glassKeys`, `pluck`, `shimmer`, `stutter`, `texture`) and work with any sound.

## Tutorial

1. Add a grains, put this line in its text **sounds** (a choir that ships with psalm, as seen from the folder psalm runs in): `choir assets/sounds/chants/mixkit-angelical-choir-654.wav 60`. Add a keyboard (or a [voice](voice.md)) and cable its `notes` output to the grains.
2. Load the first example (it sets the settings; the text above is typed) and play a chord: each note is the choir at that pitch, in a slow drifting cloud.
3. Try the other presets of the module. `frozenDrone` holds one moment of the recording, `glassKeys` plays short and plucked.
4. Move **position** (where in the recording the grains come from) while a note is held. If the recording only sounds in part of the file, put the position there.
5. **scan** moves the position by itself: 0 freezes a moment, 1 is the speed of the recording, a negative number goes backwards. A [lane](lane.md) on `position` moves the cloud through the song.

```example A choir
[set]
position = 0.4
scan = 0.05
density = 40
grainSize = 250
```

```example A frozen moment
[set]
scan = 0
position = 0.5
spray = 0.3
density = 60
grainSize = 300
```

```example Shimmer
[set]
octave = 0.4
pitchSpread = 0.2
stereoSpread = 1
```

```example Stutter
[set]
scan = 0
density = 12
grainSize = 60
shape = 0.8
spray = 0.02
jitter = 0.1
```

## Settings

| Setting | What it does |
|---|---|
| `source` | What the grains play: `recording`, `wave` or `live`. |
| `wave` | The wave of the source `wave`: sine, triangle, saw or square; with `morph` the position picks the wave (0 the first, 1 the last). |
| `rootNote` | The MIDI pitch of the recording: playing this note plays it at its own pitch. |
| `position` | Where in the recording the grains come from (0 to 1). |
| `scan` | How fast the position moves: 0 freezes, 1 is the original speed, negative goes backwards. It starts over at every note. |
| `spray` | A random spread of the places the grains come from, in seconds. |
| `density` | How many grains per second. Few is a stutter, many is a smooth cloud. |
| `grainSize` | How long a grain is, in milliseconds. Short is rough and percussive, long is soft. |
| `sync` | Beats between the grains, following the tempo (0 is off: `density` is used). 0.25 is a grain every sixteenth. Jitter still loosens it. |
| `window` | The shape of a grain: `hann` (smooth), `gauss` (a bell), `tukey` (a flat middle: grains you hear as notes), `triangle`. |
| `shape` | The window of a grain, from the window above (0) to percussive (1). |
| `jitter` | How uneven the time between grains is. |
| `reverse` | The chance that a grain plays backwards. |
| `scale` | Holds the pitch of every grain to a scale (`off`, `major`, `minor`, `pentatonic`, `blues`...), so the cloud is always in key. |
| `scale root` | The note the scale starts on. |
| `stack` | Every grain is a chord (`octave`, `fifth`, `major`, `minor`, `major 7`...): a grain for each of its notes. |
| `pitchSpread` | A random detune of each grain, in semitones: a chorus, a smear. |
| `octave` | The chance that a grain plays an octave up: sparkle. |
| `stereoSpread` | A random place in the stereo field for each grain. |
| `level` | The output level. |
| `filter`, `cutoff`, `resonance`, `keyTrack` | A filter on every grain (off, lowpass, highpass, bandpass), where it cuts, how much it rings, and how much the cutoff follows the pitch of the grain. |
| `mod1Source` ... `mod4Rate` | The **modulation** slots: a source (lfo, random, rise, velocity, envelope, **gauss** a bell of chance, **walk** a random walk, **count** how many grains sound, **alternate** one way then the other, **golden** a number for each grain that never comes twice and fills the range evenly, **noise** smooth noise, **follow level** and **follow bright** how loud and how bright the grain buffer named in the text *follow* is, **model x**, **model y**, **model z** the outputs of the model) times an amount moves the position, pitch, size, pan, level, cutoff, density or spray of every grain. |
| `feedback`, `feedbackTime`, `feedbackPitch` | The chance that a grain plays what the voice played a moment ago, how far back, and how many semitones higher (12: a swell that climbs). |
| `stretch`, `overlap` | **Time stretch**: the recording moves this many times slower at the same pitch (4 is four times as long). `overlap` is how many grains sound at once, the density follows the size. |
| `slices`, `slice` | **Slice markers** in a recording (the onsets, or 4 to 32 equal parts) and which one is played; the position is then a place inside the slice. The live source has them too (slice 0 is the newest). |
| `glide` | Every grain begins this many semitones above its pitch (below when negative) and glides to it in the first third of its length: a drop, a chirp, a bloop. |
| `tune` | Pulls every grain to the nearest note (or the nearest tone of the scale) from the pitch the sound has where the grain starts: the singing of a recording or of the live sound is put in tune. Octave mistakes of the tracking do not matter. |
| `loopBPM` | The tempo of a recording that is a loop (a file called 90 bpm): it then goes at the tempo of the patch, the pitch stays. |
| `model`, `modelTime`, `modelA`, `modelB`, `modelRhythm`, `modelSpread` | A **model**: a system that moves from grain to grain. The **bounce** is a ball that is thrown (the velocity of the note is how hard) and bounces to a rest: the grains come at its impacts, closer and closer, a ratchet that speeds up to a buzz; then a pause and a new throw. `modelTime` is the first flight in seconds, `modelA` how much of its speed it keeps at a bounce, `modelB` how fast it goes sideways. `modelRhythm` 1 lets the ball say when the grains come, 0 uses only its outputs. `modelFloor` is the shortest time between two grains: a ball that keeps bouncing runs into a buzz (a hiss) at the default 4 ms, and stops as a quick roll at 0.08. The other models are **attractors**, paths that go round in a loop that never repeats (**lorenz** the butterfly, **rossler** a spiral with a spike, **thomas** a slow wander, **aizawa** a sphere with a tube, **halvorsen** three arms): `modelTime` is the seconds of one turn, `modelA` goes from steady to chaotic (low a point or a plain loop), `modelB` how far the path moves between two grains, and the grains come sooner when it goes fast. More models: **pendulum** (a double pendulum, the setting the friction), **threebody** (three bodies in a bowl), **string** (a plucked chain of springs), **kuramoto** (oscillators that fall into step), **lotka** (predators and prey), **billiards** (balls in a box: every hit is a grain, the setting the number of balls), **hawkes** (events that make events: bursts), **levy** (small steps and sudden jumps), **automaton** (a row of cells that follows a rule, the setting picks it), **life** (the game of life), **logistic** (a beat that doubles into chaos as the setting rises) and **circle** (a beat that locks to another). `modelSpread` makes every note a model of its own, a little different in time, setting and start: the notes of a chord are a flock of balls or a swarm of paths, not the same one in step. The outputs are sources of the modulation slots: **model x** (where the ball is, -1 to 1: the pan), **model y** (how hard it hits, 1 to 0) and **model z** (how far the throw is, 0 to 1); for an attractor they are its three axes (x from -1 to 1, y and z from 0 to 1). |

The level stays about the same when the density, size or shape change. The velocity of a note is its volume. The presets can also be changed in the editor, with the envelope of the whole note.

## Other sounds than a recording

- **source: wave** plays a single cycle wave. Pick it with **wave** (sine, triangle, saw, square), or choose `morph` and let **position** pick (0 the first, 1 the last). A grain is a short burst of the wave at the pitch of the note: grains of a wavetable, a smooth cloud or a rough buzz by **density**, **size** and **window**. The waves are made of their harmonics, fewer for the high notes, so they do not alias.
- **source: live** plays what a [grain buffer](grainbuffer.md) hears (the one named in the box *grain buffer to listen to*): **position** is how far back the grains look, 0 is just now.
- A line of the box *recordings* can make a sound from a recording: `still spectral file.wav 62` is the spectrum of the recording held still (frames of it, with the phases made up, so a place of the recording is a drone without an attack: **position** moves from one held moment to the next), and `room bloom file.wav response.wav 62` is the recording played through an impulse response (a room, a plate, a bell), so that every grain is the sound with its tail. The first 30 seconds of the recording and 6 of the response are used.
- Two grains modules can feed each other with no cable round: each one plays into a [grain buffer](grainbuffer.md) with a name, and the other listens to that name (**source: live**). A grain looks back a little, so the sound goes round and round.
- A script picks any of the lines of the box *recordings* by name, also the made ones (`tone osc sine saw`, `me live`), and so can switch the sound while it plays.

```example A time stretch
[set]
stretch = 6
overlap = 6
grainSize = 250
spray = 0.02
```

```example Sung in tune
[set]
tune = 1
scale = major
scaleRoot = 2
```

```example A loop at the tempo of the patch
[set]
loopBPM = 90
position = 0
density = 20
jitter = 0
```

```example A ball that bounces
[set]
model = 1
modelTime = 0.8
modelA = 0.75
modelB = 0.4
grainSize = 40
mod1Source = 10
mod1Dest = 3
mod1Amount = 1
mod2Source = 11
mod2Dest = 4
mod2Amount = -0.7
```

```example A beat from slices
[set]
slices = 1
position = 0.2
grainSize = 80
density = 8
jitter = 0
```

```example Bright and dark
[set]
filter = 1
cutoff = 1200
resonance = 0.5
mod1Source = 2
mod1Dest = 5
mod1Amount = 0.7
```

## Controlling each grain from a script

The settings are one value for all grains. A [script](script.md) can give the grains lists of numbers that they use one after the other, a value for each grain that starts, with `set`:

| Key | The list is |
|---|---|
| `positionSeq` | where each grain looks (0 to 1) |
| `intervalSeq` | seconds until the next grain: a rhythm (instead of `density`) |
| `pitchSeq` | semitones added to the note for each grain |
| `sizeSeq` | the length of each grain (ms) |
| `panSeq` | the place in the stereo field (0 to 1) |
| `ampSeq` | the level of each grain; 0 is a rest |
| `cutoffSeq` | the cutoff of the filter of each grain (Hz) |
| `sliceSeq` | the slice each grain plays (0 is the first), see `slices` |
| `scale` | a list of semitones above the root (`[0, 2, 4, 7, 9]`) or a name (`"major"`, `"minor"`, `"pentatonic"`, `"blues"`, `"wholeTone"`...): the pitch of every grain is held to it; `"off"` takes it away |
| `scaleRoot` | the pitch of the root of that scale (any octave) |
| `stack` | semitones above the pitch: every grain is a chord (`[0, 4, 7]` makes three grains for each) |

An empty list takes a sequence away again. The lists are cycled and start over at every note. The values of a generator are a list with `take`:

```js
const walk = genny.rwalk(0.5, 0, 1, 0.2)
const rhythm = genny.euclid(5, 8)

function trigger(ev) {
  if (ev.step % 16 === 0) {
    set({
      positionSeq: walk.take(16),
      intervalSeq: [0.125, 0.125, 0.25, 0.125, 0.25],
      scale: "minor", scaleRoot: 57,
      stack: [0, 7],
    })
    note(48, 0.8, 8)
  }
}
```

Other modules that play recordings: the [sampler](sampler.md) and the [streamer](streamer.md).
