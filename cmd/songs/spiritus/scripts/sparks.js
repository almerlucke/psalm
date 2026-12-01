// SPARKS: the tongues of fire that settled on each of them (Acts 2:3). Short bright plucks of a sine, in bursts: a Hawkes process, every spark makes
// others more likely, so a flame catches, flares and dies. The pitch of each spark is spread over the pentatonic scale of the key by the golden
// ratio (never the same note twice in a row, and evenly), how loud it is follows how much is burning. At every change of chord the fire flares:
// the sparks catch more easily for a moment, and are louder.
const plan = {
  Fire:    { level: [0.4, 0.8], a: 0.7 },
  Tongues: { level: [0.7, 0.9], a: 0.8 },
  Dance:   { level: [0.9, 1], a: 0.88 },
  Amen:    { level: [0.5, 0], a: 0.6, on: bar => bar < 4 },
}
let cfg = null, started = false, lastChord = null, flare = 0
function section(name) { cfg = plan[name]; started = false; lastChord = null; flare = 0 }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  const c = shared.chordFor(song.section, song.bar)
  flare = lastChord !== null && c !== lastChord ? 1 : flare * 0.5
  lastChord = c
  set({ level: lerp(cfg.level[0], cfg.level[1]) * (1 + 0.5 * flare), modelA: Math.min(0.95, cfg.a + 0.1 * flare) })
  if (started) return
  started = true
  const key = song.section === "Dance" ? 64 : 62
  set({
    source: 1, wave: 0, grainSize: 240, shape: 0.9, window: 0, scan: 0, spray: 0, stereoSpread: 0, octave: 0, filter: 0,
    scale: "pentatonic", scaleRoot: key,
    // events that make events (13): the time of the background and how many an event makes; the pitch from the golden sequence (13)
    model: 13, modelTime: 0.9, modelA: cfg.a, modelB: 0.3, modelRhythm: 1, modelSpread: 0,
    mod1Source: 13, mod1Dest: 1, mod1Amount: 1, mod2Source: 11, mod2Dest: 4, mod2Amount: 0.8, mod3Source: 10, mod3Dest: 3, mod3Amount: 1,
  })
  note(69, 0.8, (song.bars - song.bar) * 16 - 0.5)
}
