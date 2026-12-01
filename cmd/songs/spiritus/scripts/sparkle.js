// SPARKLE: the light. Grains of the bells (the sound of the second synth): the strikes of the figure, cut small. The grains look back
// at the last seconds of the bells; with a short position they are the strike that just rang (a clear note, a bell played with a slow
// tremble), with a long one a shower of old ones, and a few of them backwards, a touch of glitter. In the Fire the grains follow
// the beat (a grain every half a beat): the bells twinkle in time, softly (a lowpass takes the edge off every grain; an lfo on the pan
// moves the grains). At every change of chord the light flares: the tongues of fire that settle on each of them (Acts 2:3), more grains
// and louder for a moment, and then it settles again.
const plan = {
  Wind:       { level: [0, 1.2], pos: [0.03, 0.1], size: 200, shape: 0.85, density: 10, spray: 0.05, octave: 0.04, sync: 0, rev: 0.1 },
  Fire:       { level: [1.4, 2], pos: [0.03, 0.3], size: 150, shape: 0.85, density: 20, spray: 0.15, octave: 0.08, sync: 0.5, rev: 0.15 },
  Indwelling: { level: [1.2, 1.6], pos: [0.03, 0.15], size: 220, shape: 0.85, density: 12, spray: 0.08, octave: 0.04, sync: 0, rev: 0.1 },
  Glory:      { level: [1.8, 2], pos: [0.03, 0.4], size: 150, shape: 0.85, density: 22, spray: 0.2, octave: 0.08, sync: 0.5, rev: 0.2 },
  Amen:       { level: [1.4, 0.4], pos: [0.04, 0.12], size: 250, shape: 0.85, density: 8, spray: 0.06, octave: 0.04, sync: 0, rev: 0.1 },
}
let cfg = null, lastChord = null, flare = 0
function section(name) { cfg = plan[name]; lastChord = null; flare = 0 }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  const lerp = (a, b) => a + (b - a) * song.progress
  // the flare: 1 at the bar a chord changes (not at the first bar of a section: that is the section's own beginning), half of it for
  // every bar after
  const c = shared.chordFor(song.section, song.bar)
  flare = lastChord !== null && c !== lastChord ? 1 : flare * 0.5
  lastChord = c
  set({
    level: lerp(cfg.level[0], cfg.level[1]) * (1 + 0.5 * flare), position: lerp(cfg.pos[0], cfg.pos[1]), grainSize: cfg.size,
    density: cfg.density * shared.breathe(9, 0.4, 0.25) * (1 + 1.2 * flare),
    spray: cfg.spray, octave: cfg.octave, sync: cfg.sync, scan: 0, stereoSpread: 1, pitchSpread: 0.1, reverse: cfg.rev,
    filter: 1, cutoff: 5500 + 2500 * flare, resonance: 0.1, keyTrack: 0.5, mod1Source: 2, mod1Dest: 5, mod1Amount: 0.2, mod2Source: 6, mod2Dest: 2, mod2Amount: 0.25, window: 1, shape: cfg.shape,
  })
  if (song.bar % 8 === 0) note([48, 60], 0.5, Math.min(8, song.bars - song.bar) * 16 - 0.5)
}
