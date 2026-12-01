// CRUX: the Crux fidelis as it sounds in Cantus (after examples/granular/loopup): a thick cloud of short grains of the chant, at the
// speed it was sung (a few cents off: the chant is moved to the tonic of the key), half of them backwards, scattered over a little
// more than half a second round a place that glides through the recording in a straight line, one pass in a quarter of an hour; and
// One note for the section; the glide goes on where the last section stopped.
// It comes in the Fire (the cross of Christ, and the Spirit on the disciples), stays through the Tongues and the Dance and goes
// in the Amen.
const length = 43.9, home = 60.27, glide = 0.0457
const barSeconds = () => 240 / bpm() // a bar, in seconds
const plan = {
  Fire:    { level: [0, 0.5], on: bar => bar >= 8 },
  Tongues: { level: [0.5, 0.8] },
  Dance:   { level: [0.8, 1] },
  Amen:    { level: [0.8, 0], on: bar => bar < 4 },
}
let cfg = null, started = false
function section(name) { cfg = plan[name]; started = false }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]) * 0.2 })
  if (started) return
  started = true
  const left = song.bars - song.bar
  const from = shared.cruxAt || 0.05
  shared.cruxAt = (from + left * barSeconds() * glide / length) % 1
  set({
    sound: "crux", position: from, scan: glide, stretch: 0, sync: 0, jitter: 0.5, overlap: 36, grainSize: 370, spray: 0.6, window: 0,
    reverse: 0.5, stereoSpread: 1, pitchSpread: 0.1, octave: 0, filter: 0, positionSeq: [], pitchSeq: [],
    mod1Source: 2, mod1Dest: 2, mod1Amount: 0.5, mod2Source: 2, mod2Dest: 4, mod2Amount: 0.6,
  })
  // the tonic of the key (D, in the Glory E) nearest to the home note of the chant: about as high as it was sung (the octave below, as
  // in Cantus, was too low here)
  const pc = song.section === "Dance" ? 4 : 2
  let on = null
  for (let n = Math.ceil(home - 9); n <= Math.floor(home + 4); n++) if (((n % 12) + 12) % 12 === pc && (on === null || Math.abs(n - home) < Math.abs(on - home))) on = n
  note(on, 0.8, left * 16 - 0.5)
}
