// DOVE: the Spirit as a dove (Matthew 3:16): a Lorenz attractor on a wave that morphs, the line it flies. Where the path is on one axis moves the pitch
// from note to note of the pentatonic scale of the key (so it plays a melody that is never the same twice), on another the wave from sine to saw
// and square and back (the position in the morph), on the third the filter opens and closes. It is quiet in the Hovering, light in the Wind and the
// Fire, flies up in the Tongues and the Dance (a whole step up with the key), and comes down again in the Amen.
const plan = {
  Hovering: { level: [0, 0.6], on: bar => bar >= 3, time: 2.2 },
  Wind:     { level: [0.6, 0.5], time: 1.8 },
  Fire:     { level: [0.5, 0.6], time: 1.4 },
  Tongues:  { level: [0.6, 0.8], time: 1.2 },
  Dance:    { level: [0.8, 0.9], time: 1 },
  Amen:     { level: [0.7, 0], time: 2, on: bar => bar < 6 },
}
let cfg = null, started = false
function section(name) { cfg = plan[name]; started = false }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]) })
  if (started) return
  started = true
  const key = song.section === "Dance" ? 64 : 62
  set({
    source: 1, wave: 4, position: 0.5, grainSize: 380, shape: 0.2, window: 0, scan: 0, spray: 0, stereoSpread: 0, octave: 0,
    scale: "pentatonic", scaleRoot: key, filter: 1, cutoff: 2500, resonance: 0.3,
    // the Lorenz attractor (2): a turn of a few seconds, from steady (0) to chaotic (1), how far it goes between two grains
    model: 2, modelTime: cfg.time, modelA: 0.8, modelB: 0.22, modelRhythm: 1, modelSpread: 0,
    mod1Source: 10, mod1Dest: 1, mod1Amount: 0.6, mod2Source: 11, mod2Dest: 0, mod2Amount: 1, mod3Source: 12, mod3Dest: 5, mod3Amount: 0.5,
    mod4Source: 10, mod4Dest: 3, mod4Amount: 0.8,
  })
  note(key - 5, 0.8, (song.bars - song.bar) * 16 - 0.5)
}
