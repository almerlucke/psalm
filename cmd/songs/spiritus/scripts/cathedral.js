// CATHEDRAL: a choir through a church. The recording of a chant has been convolved with the impulse response of a church (St Nicolaes Church, the
// first six seconds of it): every grain of it is the singers together with the whole tail of the room, a bloom instead of a click. The chord
// of the piece is played with long grains, the position walks (a random walk on it) through the chant; it rises with the Glory, and a little of it
// comes before, in the Indwelling.
const plan = {
  Indwelling: { level: [0, 0.6], on: bar => bar >= 8 },
  Glory:      { level: [0.8, 1] },
  Amen:       { level: [0.8, 0.2], on: bar => bar < 8 },
}
let cfg = null, last = null
function section(name) { cfg = plan[name]; last = null }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({
    level: lerp(cfg.level[0], cfg.level[1]), sound: "church", density: 8 * shared.breathe(16, 0.4, 0.6), grainSize: 800, jitter: 0.7, window: 1, shape: 0, spray: 0, scan: 0,
    position: 0.4, stereoSpread: 1, pitchSpread: 0.04, filter: 1, cutoff: 4800, resonance: 0.1,
    mod1Source: 7, mod1Dest: 0, mod1Amount: 0.35, mod2Source: 6, mod2Dest: 3, mod2Amount: 0.5,
  })
  const c = shared.chordFor(song.section, song.bar)
  if (c === last) return
  last = c
  const bars = shared.lasts(song.section, song.bar, song.bars)
  note(shared.voices(c, 50), 0.4, bars * 16 - 0.5)
}
