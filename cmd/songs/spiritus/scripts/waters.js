// WATERS: the Spirit of God hovered over the face of the waters (Genesis 1:2). The sea of examples/granular/loopup: a cloud of short
// grains of a gentle sea wave (a few seconds long), half of them backwards, scattered all over the recording, so that it is no
// wave you can follow but the water as a whole, with a slow swell in it (an lfo on the level, one wave in about twelve
// seconds) and a lowpass that keeps it soft. It is there from the beginning, high in the Wind, goes down when the fire comes,
// and comes back when the song is over (Amen): the Spirit above it, the choirs and the light.
const plan = {
  Waiting:    { level: [0.4, 1] },
  Wind:       { level: [1, 1.1] },
  Fire:       { level: [0.8, 0.4] },
  Indwelling: { level: [0.4, 0.55] },
  Glory:      { level: [0.5, 0.35] },
  Amen:       { level: [0.7, 0] },
}
let cfg = null, started = false
function section(name) { cfg = plan[name]; started = false }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]) * 0.25 })
  if (started) return
  started = true
  set({
    sound: "sea", position: 0.5, scan: 0.1, stretch: 0, sync: 0, jitter: 0.5, overlap: 24, grainSize: 650, spray: 2.2, window: 0,
    reverse: 0.5, stereoSpread: 1, pitchSpread: 0.15, octave: 0, filter: 1, cutoff: 2600, resonance: 0.1,
    // the swell of the waves, and the size and loudness of every grain different (as in loopup)
    mod1Source: 1, mod1Dest: 4, mod1Amount: 0.35, mod1Rate: 0.08, mod2Source: 2, mod2Dest: 2, mod2Amount: 0.5, mod3Source: 2, mod3Dest: 4, mod3Amount: 0.5,
  })
  note(60, 0.7, (song.bars - song.bar) * 16 - 0.5)
}
