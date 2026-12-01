// FEET: the light steps of the dance: balls that are thrown and bounce, as soft plinks (a pluck of a sine, a little bell of a note) and nothing that is struck. Every
// impact of a ball is one of them, so a throw is a little skipping figure that speeds up as the ball settles, and the notes climb the pentatonic scale of the key as
// it does (model z), each softer than the one before. The balls are thrown off the beat, at steps of the bar that change from section to section, and the roll stops
// before it is a buzz (modelFloor). In the Dance they are a flock (modelSpread): every ball a little different, so the steps never quite fall together.
const plan = {
  Wind:    { steps: [0], level: [0.4, 0.6], on: bar => bar >= 6, spread: 0 },
  Fire:    { steps: [10], level: [0.6, 0.8], spread: 0 },
  Tongues: { steps: [6], level: [0.7, 0.8], spread: 0 },
  Dance:   { steps: [0, 10], level: [0.8, 1], spread: 0.5, on: bar => bar >= 3 },
}
let cfg = null
function section(name) { cfg = plan[name] }
function trigger(ev) {
  if (!cfg) return
  const step = ev.step % 16
  if (cfg.on && !cfg.on(song.bar)) return
  const beat = 60 / bpm()
  const lerp = (a, b) => a + (b - a) * song.progress
  if (step === 0) set({ level: lerp(cfg.level[0], cfg.level[1]) })
  if (!cfg.steps.includes(step)) return
  const key = shared.keyNote()
  set({
    source: 1, wave: 0, grainSize: 180, shape: 0.9, window: 0, scan: 0, spray: 0, stereoSpread: 0, octave: 0,
    scale: "pentatonic", scaleRoot: key, filter: 1, cutoff: 2800, resonance: 0.1, modelFloor: 0.09,
    // a ball: the first flight is a beat and a bit, it keeps seven tenths of its speed at a bounce, and it goes from side to side
    model: 1, modelTime: 1.2 * beat, modelA: 0.72, modelB: 0.45, modelRhythm: 1, modelSpread: cfg.spread,
    mod1Source: 12, mod1Dest: 1, mod1Amount: 0.5, mod2Source: 11, mod2Dest: 4, mod2Amount: 0.7, mod3Source: 10, mod3Dest: 3, mod3Amount: 0.9,
  })
  const tones = shared.chordFor(song.section, song.bar).tones(64, 78)
  note(tones[(song.bar * 3 + step) % tones.length], 0.9, 14)
}
