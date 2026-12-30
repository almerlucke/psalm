# Wave sequence synth (`synths/wavesequence`)

A synth whose oscillator plays a **sequence of waves** instead of one wave. Every step of the sequence has a wave (a table and a
position in it), a pitch offset, a level and a length, and the sequence goes round in time with the tempo. The timbre is not a tone that
a filter and an envelope move: it is a short composed texture, a rhythm of different waveforms, which then goes through the usual filter and
envelopes. It is the idea of the wave sequencing of the Korg Wavestation (1990), and of its successor, the Korg wavestate (2020).

This page is the design; the core voice is in the package, the rest is listed under *Not yet*.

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
| `Fade` | 0 to 1: the part of the step, at its end, spent crossing over to the next (equal power); 0 is a hard cut |

`Config.Mode` says how the steps follow each other: `Loop` (the last step goes to the first), `OneShot` (the last step is held) and
`PingPong` (there and back, the ends played once).

Every note starts the sequence again at its first step (it is key synced). The oscillator phase goes on across a step of the same pitch,
so a sequence of waves at one pitch is a morph with no click; the next wave of a crossfade starts at the phase of the one it leaves.

## The rest of the voice

After the oscillator: a low pass filter (cutoff, resonance, filter envelope amount in octaves, key tracking) and an amp envelope with
the RC curves of the other synths, and a level. These are what the wavetable synth has, with the same message names (`cutoff`, `resonance`,
`ampAttack`...), so a script and a mixer treat them alike.

## How it is built

* **One oscillator at a time**, two during a crossfade (the wave that goes and the wave that comes). Each reads
  `Table.Sample(phase, position, inc)`, which picks the band limited level for its own pitch, so a high step does not alias.
* **Tempo**: the length of a step in samples is `Length * (60 / BPM / 4) * sampleRate / Rate`, worked out every buffer from the tempo of
  the patch, so a tempo change moves the sequence at once.
* **Poly**: `NewPoly(cfg, voices)` as the other synths.

## Not yet

These are in the plan and not in the core voice:

1. The modulation matrix (12 slots, the sources of the other synths, plus **step** sources: the step number, the position in the step) and
   the unison and detune.
2. A second sequence, the other oscillator of the voice, at its own length: two sequences of different lengths drift against each other.
3. Motion lanes: a list of values that steps in time (a lane per modulation source), which the patchbay lanes can already draw.
4. The kind in the patchbay and the editor (the steps as a list), the presets (about 12), the kinds of sound, the level calibration, and the
   click and alias scans of `synths/levels`.
5. Cost: the core voice builds the table cursor every sample, which is simple and not cheap. Measured (44.1 kHz, a sequence of four steps with
   crossfades, the filter on): 20.7 ms of CPU per second of audio per voice, against 11.7 ms for one voice of the wavetable synth. A cursor
   kept for the length of a step (the pitch and the position change only at a step) would take most of the difference.
