// HEAVEN: in the spirit of examples/granular/heavenly. Grains of a sine, each a pluck (a quick attack and a long decay, `shape` high),
// between a fifth of a second and two and a half, a few at a time, at random times (jitter 1), so that it rains and nothing is played;
// but the notes are the song's own: at every change of chord the plucks get a new walk through the tones of that chord, over two octaves
// (the pitchSeq), a slow arch that climbs a little faster than it falls and then settles, so a tune can be felt in the cascade and it is
// always in harmony with the choirs. It goes through the hall and a ping pong echo of two seconds (send B of the mixer).
// It comes with the wind from heaven, is deep (two octaves from the C below middle C) in the Wind, the Indwelling and the Amen, and an octave higher, from middle C, in the Fire and the Glory.
// Few and clear: every grain is loud enough to be heard on its own, so it is not lost in the clouds.
const rand = (() => { let a = 1031; return () => { a = (a + 0x6D2B79F5) >>> 0; let t = a; t = Math.imul(t ^ (t >>> 15), t | 1); t ^= t + Math.imul(t ^ (t >>> 7), t | 61); return ((t ^ (t >>> 14)) >>> 0) / 4294967296 } })()
const plan = {
  Wind:       { level: [0, 0.8], low: 48, density: 3, on: bar => bar >= 4 },
  Fire:       { level: [0.8, 1.1], low: 60, density: 4 },
  Indwelling: { level: [0.7, 0.9], low: 48, density: 3 },
  Glory:      { level: [1.1, 1.3], low: 60, density: 5 },
  Amen:       { level: [0.9, 0], low: 48, density: 3, on: bar => bar < 8 },
}
let cfg = null, started = false, last = null
function section(name) { cfg = plan[name]; started = false; last = null }

// a walk of `n` notes through the tones of a chord: up by a step or two, now and then a leap, then down again by smaller steps
function walk(tones, n) {
  const out = []
  let i = Math.floor(tones.length * 0.3)
  const top = tones.length - 1
  for (let k = 0; k < n; k++) {
    out.push(tones[i])
    const rising = k < n * 0.55
    const r = rand()
    const step = r < 0.6 ? 1 : r < 0.9 ? 2 : 3
    i += rising ? step : -Math.max(1, step - 1)
    if (i > top) i = top - 1
    if (i < 0) i = 1
  }
  return out
}

function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]) * 0.6 })
  const c = shared.chordFor(song.section, song.bar)
  if (!started) {
    started = true
    set({
      density: cfg.density, jitter: 1, grainSize: 900, window: 0, shape: 0.85, wave: 0, scan: 0, spray: 0, stereoSpread: 1, filter: 0,
      // every grain a different length, and not too different in loudness
      mod1Source: 2, mod1Dest: 2, mod1Amount: 0.6, mod2Source: 2, mod2Dest: 4, mod2Amount: 0.3,
    })
    note(60, 0.8, (song.bars - song.bar) * 16 - 0.5)
  }
  if (c !== last) {
    last = c
    // the chord tones over three octaves; the notes of the sequence are semitones from the note that is played (middle C)
    const tones = c.tones(cfg.low, cfg.low + 24)
    set({ pitchSeq: walk(tones, 24).map(p => p - 60) })
  }
}
