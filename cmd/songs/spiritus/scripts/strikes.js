// STRIKES: the bells again, from their slices. The grain buffer of the bells keeps the last seconds of them; with `slices: onsets` it is cut at every
// strike of a bell (the live buffer has markers too, the newest first), so slice 0 is the bell that rang last, 1 the one before. A grain starts at
// the beginning of a strike and plays that bell: a list of slices (`sliceSeq`) and of levels (`ampSeq`) says which, on the beat. So the bells
// are answered by themselves, an echo that is a slow rhythm: the last bell, the last bell, the one before, a rest. Tuned by nothing: the
// grains are the bells themselves, so they are the notes of the key.
const plan = {
  Fire:       { level: [1.1, 2], sync: 1,   amps: [0.8, 0, 0.5, 0], slices: [0, 0, 1, 0, 2, 0, 1, 0], size: 420 },
  Indwelling: { level: [1.3, 2], sync: 2,   amps: [0.7, 0, 0, 0.4], slices: [0, 1, 0, 2], size: 520 },
  Glory:      { level: [1.8, 2.4], sync: 0.5, amps: [0.8, 0.3, 0.6, 0, 0.7, 0.3, 0.5, 0.3], slices: [0, 0, 1, 0, 2, 1, 0, 3], size: 330 },
  Amen:       { level: [1.3, 0.2], sync: 2,   amps: [0.6, 0, 0, 0], slices: [0, 1], size: 600, on: bar => bar < 6 },
}
let cfg = null, count = 0
function section(name) { cfg = plan[name]; count = 0 }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]) })
  if (song.bar % 4 !== 0 && count > 0) return
  count++
  set({
    slices: 1, position: 0.9, spray: 0, scan: 0, sync: cfg.sync, jitter: 0.03, grainSize: cfg.size, window: 1, shape: 0.5, stereoSpread: 0.9,
    filter: 1, cutoff: 7000, resonance: 0.1, rootNote: 60, octave: 0, pitchSpread: 0,
    sliceSeq: cfg.slices, ampSeq: cfg.amps,
  })
  note(60, 0.7, Math.min(4, song.bars - song.bar) * 16 - 0.5)
}
