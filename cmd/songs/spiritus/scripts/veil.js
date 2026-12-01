// VEIL: the chants held still. The recording of a chant has been turned into frames of its spectrum with new phases (`spectral`): each frame is the
// sound of the singers at one place of the chant, a loop with no attack and no beginning. The grains play it as the chord of the piece (the
// root, the fifth and a colour tone), and the position moves slowly through the chant (an lfo on the position) from one held moment to the next:
// a choir that is only breathing, under the others. It comes in with the Wind and is the soft floor of the Indwelling and the Glory.
const plan = {
  Wind:       { level: [0, 0.5], on: bar => bar >= 4 },
  Fire:       { level: [0.5, 0.8] },
  Indwelling: { level: [0.7, 0.9] },
  Glory:      { level: [0.9, 1] },
  Amen:       { level: [0.8, 0], on: bar => bar < 10 },
}
let cfg = null, last = null
function section(name) { cfg = plan[name]; last = null }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({
    level: lerp(cfg.level[0], cfg.level[1]) * 0.25, sound: "veil", density: 10 * shared.breathe(16, 0.4, 0.1), grainSize: 650, jitter: 0.6, window: 0, shape: 0, spray: 0, scan: 0,
    position: 0.5, stereoSpread: 1, pitchSpread: 0.05, filter: 1, cutoff: 4200, resonance: 0.1,
    mod1Source: 1, mod1Dest: 0, mod1Amount: 0.45, mod1Rate: 0.04, mod2Source: 7, mod2Dest: 5, mod2Amount: 0.15,
  })
  const c = shared.chordFor(song.section, song.bar)
  if (c === last) return
  last = c
  const bars = shared.lasts(song.section, song.bar, song.bars)
  note(shared.voices(c, 50), 0.4, bars * 16 - 0.5)
}
