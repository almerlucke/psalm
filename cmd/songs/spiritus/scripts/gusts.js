// GUSTS: the sound of a rushing wind (Acts 2:2). Grains of a cymbal, dark and soft, that come in bursts: a Hawkes process, in which every event
// makes the next one more likely, so a gust begins by itself, swells and dies away, and then it is quiet for a while. How loud and how bright a
// grain is follows how much is going on (the chance of the process: model y), where it is in the stereo field the golden sequence (model x) and the
// place in the recording a smooth noise. It blows in the Wind, comes again as a breath in the Tongues and the Dance, and goes in the Amen.
const plan = {
  Wind:    { level: [0.3, 1], a: 0.55, on: bar => bar >= 2 },
  Fire:    { level: [0.5, 0.3], a: 0.6 },
  Tongues: { level: [0.25, 0.35], a: 0.7 },
  Dance:   { level: [0.3, 0.5], a: 0.8 },
  Amen:    { level: [0.4, 0], a: 0.5, on: bar => bar < 4 },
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
  set({
    sound: "cymbal", position: 0.3, spray: 0.5, scan: 0.05, grainSize: 360, window: 0, reverse: 0.5, stereoSpread: 1, pitchSpread: 1.5, octave: 0,
    // the gusts: events that make events (13), the time of the background, how many an event makes
    model: 13, modelTime: 1.2, modelA: cfg.a, modelB: 0.3, modelRhythm: 1, modelSpread: 0,
    filter: 1, cutoff: 1800, resonance: 0.15,
    mod1Source: 11, mod1Dest: 5, mod1Amount: 0.9, mod2Source: 11, mod2Dest: 4, mod2Amount: 0.7,
    mod3Source: 10, mod3Dest: 3, mod3Amount: 1, mod4Source: 14, mod4Dest: 0, mod4Amount: 1, mod4Rate: 0.15,
  })
  note(60, 0.7, (song.bars - song.bar) * 16 - 0.5)
}
