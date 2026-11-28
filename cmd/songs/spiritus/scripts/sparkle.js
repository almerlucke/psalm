// SPARKLE: grains of the bells (the sound of the second synth): the strikes of the figure, cut to dust. Short grains from deep in the
// last seconds of the bells, scattered, some backwards and at slightly different pitches: a glitter, no longer notes. A lowpass
// takes the edge off every grain; an lfo on the pan moves them.
const plan = {
  Wind:       { level: [0, 0.9], pos: [0.2, 0.5], size: 70, shape: 0.6, density: 30, spray: 0.45, octave: 0.2, sync: 0, rev: 0.2 },
  Fire:       { level: [1, 1.5], pos: [0.2, 0.8], size: 60, shape: 0.6, density: 45, spray: 0.5, octave: 0.35, sync: 0, rev: 0.3 },
  Indwelling: { level: [0.9, 1.2], pos: [0.2, 0.6], size: 90, shape: 0.6, density: 30, spray: 0.4, octave: 0.25, sync: 0, rev: 0.25 },
  Glory:      { level: [1.3, 1.5], pos: [0.3, 0.9], size: 55, shape: 0.6, density: 55, spray: 0.55, octave: 0.4, sync: 0, rev: 0.35 },
  Amen:       { level: [1, 0.3], pos: [0.2, 0.5], size: 100, shape: 0.6, density: 20, spray: 0.4, octave: 0.2, sync: 0, rev: 0.2 },
}
let cfg = null
function section(name) { cfg = plan[name] }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({
    level: lerp(cfg.level[0], cfg.level[1]), position: lerp(cfg.pos[0], cfg.pos[1]), grainSize: cfg.size, density: cfg.density * 0.7 * shared.breathe(9, 0.5, 0.25),
    spray: cfg.spray, octave: cfg.octave, sync: cfg.sync, scan: 0, stereoSpread: 1, pitchSpread: 0.3, reverse: cfg.rev, jitter: 0.8,
    filter: 1, cutoff: 5500, resonance: 0.1, keyTrack: 0.5, mod1Source: 2, mod1Dest: 5, mod1Amount: 0.35, mod2Source: 6, mod2Dest: 2, mod2Amount: 0.4, window: 1, shape: cfg.shape,
  })
  if (song.bar % 8 === 0) note([48, 60], 0.5, Math.min(8, song.bars - song.bar) * 16 - 0.5)
}
