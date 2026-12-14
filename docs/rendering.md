# Rendering, meters and profiling

Tools to render patches offline, measure them and find out where the time goes. Create the patch
without an audio engine (`psalm.New(nil)`) to render it.

## Rendering

`tools/render`

```go
p := psalm.New(nil)
// ... build the patch, p.Out(...)

stats, err := render.ToFile(p, "song.wav", render.Options{Seconds: 180, Tail: 10})
fmt.Println(stats) // rendered 184.2 s in 31.0 s: 5.9x real time (17% of a core live), peak -1.3 dB, ...
                   // buffers: 99% under 2.3 ms, the longest 5.3 ms, 0 of 58227 over the 5.8 ms a buffer lasts
```

The last line is the time every buffer took (`P99`, `Worst`, `Late` of the `Stats`): the average of a whole render hides
the buffers that take longer than they last, and live those are dropouts. `Late` should be 0.

`Options`: `Seconds` to render, `Tail` up to this many seconds more while the output still sounds
(it stops once it is silent, `Silence` dB, -80), and `Until`: a function that keeps the render
going after `Seconds` until it returns true, for a patch whose length isn't known before (a
playlist mixing on bar lines: `Until: list.Done`).

| Function | |
|---|---|
| `ToFile(p, path, opts)` | Renders the patch output to a stereo 32 bit float WAV file |
| `Stems(p, path, opts, sources)` | The same, and in the same pass the output of every source module to its own file in `<name>-stems/` |
| `MixerStems(mix)` | Every strip of a mixer as stem sources (after volume and pan, so the channel stems add up to the mix) |
| `Run(p, opts, func(out psalm.Channels))` | Renders without writing, calling a function with the output of every buffer |
| `RunProfiled(p, opts)` | Renders measuring the time of every module, see below |
| `CPUProfile(path, func())` | Writes a Go CPU profile of a function, for `go tool pprof` |

`Options`: `Seconds` to render, `Tail` (up to this many seconds more while the output still sounds,
for reverb tails, stopping once it has been silent for a quarter second) and `Silence` (the level
the tail stops at, -80 dB by default). With an arrangement, `arrangement.Duration()` is the length
of one pass of the song, following its tempo changes.

The `Stats` hold the seconds rendered, the time it took, `Speed()` (times faster than real time),
`Load()` (the part of a CPU core playing it live would take), and the peak, RMS and integrated
loudness of the output.

## Repeatable renders

Every module that needs randomness (grains, humanized timing, random pans, masking, noise,
sample and hold LFOs) draws from its own random stream, taken from its patch's seed. Seed before
creating the patch and a render comes out the same, sample for sample:

```go
psalm.Seed(7)
p := psalm.New(nil)
```

Without a seed every run is different. In your own modules use `m.Rand()`.

## Parallel renders

Every patch has its own environment (config, tempo, random streams), so several patches can
render at the same time, each on its own goroutine, with the same result as rendering them alone.
Build them one after the other (a new `psalm.New` makes its patch current for the modules created
after it), then render:

```go
psalm.Seed(1)
a := buildSong()
psalm.Seed(2)
b := buildOtherSong()

go render.ToFile(a, "a.wav", render.Options{Seconds: 60})
go render.ToFile(b, "b.wav", render.Options{Seconds: 60})
```

## Several threads for one patch

One thread renders a patch, unless its branches are named: parts that have nothing to do with each
other and are pulled every buffer. A mixer's are its channel strips, each with its source:

```go
mix := mixer.New(p)
// buses, groups, channels
p.Parallel(4, mix)                  // 4 threads, the audio thread included
p.Parallel(4, psalm.Each(a, b, c)) // or modules of your own
```

The branches render first, spread over the threads; the groups, buses and master follow on the
audio thread. It works with every audio engine and offline, and the sound does not depend on the
number of threads. `p.Close()` stops the workers.

- Branches with a module in common (side chain, shared LFO), over audio or value connections, run
  one after another on one thread. This is worked out again when the patch changes through `Do`.
- Branches on a feedback loop, and CLAP and VST3 plugins and playlists (with their branch), stay on
  the audio thread.
- A patch within the patch (`NewSub`) is a branch as a whole (`psalm.Each(sub)`); the strips of its
  own mixer are not split.
- A module that reads another without a connection must be named with it: grains listening to a
  recorder, `p.Together(recorder, synth)`.
- Modules in branches must not draw from a shared random stream while running (`psalm.Rand`, the
  genny generators); use `Module.Rand`. A module that first takes its stream after `Parallel` gets
  one that follows from its creation order, so random sounds differ from those without `Parallel`.
- The workers have normal priority: other programs can make them late. `Realtime` gives them
  real-time priority (Linux, directly or through rtkit; 20 is what rtkit grants at most). Call it
  after `Parallel`, not for rendering to a file:

      p.Parallel(4, mix)
      if err := p.Realtime(20); err != nil {
          log.Println(err) // it plays all the same, at normal priority
      }

  rtkit asks for a limit on the whole process: a real-time thread that computes 200ms without a
  pause gets it killed.

One busy track still takes one thread: the gain comes from having several.

## Profiling

```go
fmt.Print(render.RunProfiled(p, render.Options{Seconds: 60}))
```

reports the time every module spent synthesizing, by type and the slowest instances, as a share
of the render:

```
module type                                      count         time   share
poly.Poly[wavetable.Voice]                           3    9145.4 ms   19.6%
convolver.Convolver                                  1    5711.4 ms   12.2%
...
```

A module's time is its own work, not that of the modules feeding it; a poly synth includes its
voices. Effects rest while they and their input are silent (see
[conventions](conventions.md#tempo-randomness-and-silence)), so a reverb in a section where nothing
plays costs nothing. Modules show their ID when they have one (mixer strips are named after their strip, set
others with `SetID`). Underneath, `psalm.SetProfiling(true)` makes every module measure its time
(`CPUTime()`, `ResetCPUTime()`).

## Meter

`modules/meter`

A module that passes its stereo input through unchanged and measures it: peak, RMS and loudness
after EBU R128 (ITU-R BS.1770, with the K weighting computed for the sample rate).

```go
m := meter.New()
m.AddTo(p)
m.In(source)
// ... after rendering
fmt.Println(m) // peak -3.1 dB  rms -18.0 dB  integrated -16.2 LUFS  short-term -15.9 LUFS
```

| Method | |
|---|---|
| `Peak()`, `RMS()` | dB since the start or a reset |
| `Loudness().Momentary()` | LUFS over the last 400 ms |
| `Loudness().ShortTerm()` | LUFS over the last 3 s |
| `Loudness().Integrated()` | LUFS over everything, gated (silence below -70 LUFS and passages more than 10 LU below the rest are left out) |
| `Reset()` | Start again |

`meter.NewLoudness(sampleRate)` is the loudness meter on its own, fed with `Add(left, right)`. The
mixer master has one too: `mix.Master().Loudness()`, and `mix.Meters()` reports it.

## Mastering a render

`cmd/master` masters a finished WAV file offline: a multiband compressor (four bands over Linkwitz-Riley crossovers, each with its own compression, saturation and
width), a bus compressor over the sum, a tone stage in front, and a limiter that looks ahead for the true peak. It aims at a loudness (BS.1770-4, found by trying: a
few passes until the file measures what the preset asks), and the thresholds are relative to the average level of each band, measured first, so a preset does the same to
a quiet file and a loud one.

```
go run ./cmd/master -list                                    the presets
go run ./cmd/master -analyze song.wav                        loudness, range, true peak, the level of the bands
go run ./cmd/master -suggest song.wav                        which presets fit it, and why
go run ./cmd/master -preset auto song.wav                    masters it with the first of those
go run ./cmd/master -preset streaming song.wav               writes song-streaming.wav next to it
go run ./cmd/master -all -dir mastered -match -14 song.wav   every preset, all at -14 LUFS, to compare
go run ./cmd/master -preset loud -target -10 -ceiling -0.5 song.wav
go run ./cmd/master -preset safe -peak -1 effect.wav              a peak normalize: one gain, the true peak at -1 dBTP, nothing else touched
```

`-suggest` measures a file (its length and whether it loops, the loudness, the range and the crest, where the energy is in seven bands, how wide the stereo image is and
whether the channels agree, the pauses, whether it is one sound that dies away) and ranks the presets that fit where it will be heard, and names what the sound itself
needs (rumble, a boomy low end, a harsh 2.5 to 5 kHz range, a dull top, channels that cancel in mono), each with its reason. It is a guess from the numbers: it cannot hear
what a file is, so it can take a loop that has no loop chunk for a piece (`-loop on` says it is one).

The presets are for where it will be heard (`streaming`, `streaming-quiet`, `loud`, `club`, `cd`, `broadcast`, `broadcast-us`, `podcast`, `voice`, `game-music`, `game-sfx`,
`game-ambience`, `underscore`, `dynamic`, `small-speakers`, `vinyl-safe`) and for the character it is given at the loudness of the input (`glue`, `warm`, `open`, `punch`,
`tight-bass`, `tame`, `wide`, `mono`, `safe`). `-peak` is a peak normalize instead of a loudness: one gain that brings the true peak (not the sample peak) to the level asked, no loudness target and no limiter, with any preset (with `safe`
nothing else is touched). It suits assets that are mixed later (sound effects, samples, stems), not a way to set how loud something is: one stray transient decides the gain, and two files at the
same peak can differ by 10 dB in loudness. `-amount` scales the compression of a preset (0 none, 1.5 half again). A file that loops (its `smpl` chunk has a loop that
spans it) is mastered as a ring, so the seam stays whole, and the loop points are written back.
