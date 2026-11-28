// KEYS: the piano, granular. The modelled piano plays into a grain buffer (piano) and these grains play what it played: the same notes
// at the same time (the piano tells them, a tick ahead, in `shared.pianoLine`), at the pitch they were played, so they follow the tune
// note for note. Every note of a phrase starts a cloud of short soft grains of the last moments of the piano, a little spread in time and
// in the stereo field, now and then an octave up: the piano's own notes blurred into a shimmer behind it, and the dry piano stays the guide. The
// grains cannot be out of key or out of step, since they are made of the piano. The last chord of the piece is left to the piano alone.
const plan = {
  Waiting:    { level: 0.5, density: 10, size: 220, octave: 0, back: 0.02 },
  Wind:       { level: 0.7, density: 14, size: 200, octave: 0.05, back: 0.02 },
  Fire:       { level: 0.85, density: 20, size: 160, octave: 0.1, back: 0.015 },
  Indwelling: { level: 0.85, density: 16, size: 200, octave: 0.06, back: 0.02 },
  Glory:      { level: 1, density: 24, size: 150, octave: 0.12, back: 0.012 },
  Amen:       { level: 0.6, density: 10, size: 260, octave: 0, back: 0.02 },
}
let cfg = null, tick = 0
function section(name) { cfg = plan[name] }
function trigger() {
  tick++
  if (!cfg) return
  const line = shared.pianoLine
  const here = line && line.get(tick)
  if (!here) return
  here.forEach(e => {
    if (e.chord) return
    set({
      level: cfg.level, density: cfg.density * 0.7 * shared.breathe(8, 0.3, 0.6), grainSize: cfg.size, octave: cfg.octave, position: cfg.back, spray: 0.12, scan: 0,
      jitter: 0.6, window: 1, shape: 0.2, stereoSpread: 0.9, rootNote: 60,
      filter: 1, cutoff: 7000, resonance: 0.1, mod1Source: 8, mod1Dest: 4, mod1Amount: -0.3,
    })
    note(60, Math.min(1, e.v * 1.6), Math.max(8, Math.min(e.len, 28)))
  })
}
