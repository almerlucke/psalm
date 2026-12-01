// FIREFLIES: eight oscillators that each go their own way and pull each other (Kuramoto), played as grains of a sine. Weak, they twinkle at their own
// times; the pull rises through the Tongues and the Dance and they fall into step: the flickers come together into one bright pulse (the
// grains come closer when they are in step). The phase of the first one against the others moves the pitch up and down the scale, how much they are
// in step opens the filter and sets the level.
const plan = {
  Tongues: { level: [0.3, 0.6], a: [0.1, 0.5] },
  Dance:   { level: [0.6, 0.8], a: [0.5, 1] },
  Amen:    { level: [0.5, 0], a: [1, 0.6], on: bar => bar < 4 },
}
let cfg = null, started = false
function section(name) { cfg = plan[name]; started = false }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]), modelA: lerp(cfg.a[0], cfg.a[1]) })
  if (started) return
  started = true
  const key = song.section === "Dance" ? 64 : 62
  set({
    source: 1, wave: 0, grainSize: 140, shape: 0.8, window: 0, scan: 0, spray: 0, stereoSpread: 0, octave: 0,
    scale: "pentatonic", scaleRoot: key, filter: 1, cutoff: 1200, resonance: 0.25,
    model: 10, modelTime: 0.9, modelA: cfg.a[0], modelB: 0.2, modelRhythm: 1, modelSpread: 0,
    mod1Source: 10, mod1Dest: 1, mod1Amount: 1, mod2Source: 11, mod2Dest: 5, mod2Amount: 1, mod3Source: 11, mod3Dest: 4, mod3Amount: 0.8, mod4Source: 12, mod4Dest: 3, mod4Amount: 1,
  })
  note(key + 12, 0.8, (song.bars - song.bar) * 16 - 0.5)
}
