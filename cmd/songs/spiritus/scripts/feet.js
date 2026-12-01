// FEET: the light steps of the dance: balls that are thrown and bounce on percussion. Every impact is a grain, another hit of the recording
// (wooden tubes, conga drums, a tabla, sleigh bells), so a throw is a little skipping roll that speeds up as the ball settles, and the pitch
// climbs the pentatonic scale of the key as it does (model z). The balls are thrown off the beat, at steps of the bar that change from section to section.
// In the Dance they are a flock (modelSpread): every ball a little different, so the steps never quite fall together.
const hits = {
  tubes: [1, 3, 2, 5, 4, 6, 3, 7],
  conga: [1, 4, 2, 7, 3, 9, 5, 12, 6, 10, 8, 14],
  tabla: [2, 5, 1, 8, 4, 11, 3, 14, 6, 9, 7, 13],
  bells: [1, 3, 2, 5, 4, 7, 6, 9, 8, 11],
}
const plan = {
  Wind:    { sound: "tubes", steps: [0], level: [0.4, 0.6], on: bar => bar >= 4, spread: 0 },
  Fire:    { sound: "conga", steps: [0, 10], level: [0.6, 0.8], spread: 0 },
  Tongues: { sound: "tabla", steps: [0, 6, 10], level: [0.7, 0.9], spread: 0.3 },
  Dance:   { sound: "conga", steps: [0, 6, 10], level: [0.9, 1], spread: 0.6, alt: "bells" },
  Amen:    { sound: "tubes", steps: [0], level: [0.6, 0], on: bar => bar < 4, spread: 0 },
}
let cfg = null, started = false
function section(name) { cfg = plan[name]; started = false }
function trigger(ev) {
  if (!cfg) return
  const step = ev.step % 16
  if (cfg.on && !cfg.on(song.bar)) return
  const beat = 60 / bpm()
  const lerp = (a, b) => a + (b - a) * song.progress
  if (step === 0) set({ level: lerp(cfg.level[0], cfg.level[1]) })
  if (!cfg.steps.includes(step)) return
  const sound = cfg.alt && song.bar % 2 === 1 ? cfg.alt : cfg.sound
  const key = song.section === "Dance" ? 64 : 62
  set({
    sound, slices: 1, sliceSeq: hits[sound], position: 0, spray: 0, scan: 0, grainSize: sound === "bells" ? 140 : 200, window: 0, stereoSpread: 0, octave: 0,
    scale: "pentatonic", scaleRoot: key, filter: 1, cutoff: 1200, resonance: 0.2,
    // a ball: the first flight is a beat and a bit, it keeps seven tenths of its speed at a bounce, and it goes from side to side
    model: 1, modelTime: 1.2 * beat, modelA: 0.72, modelB: 0.45, modelRhythm: 1, modelSpread: cfg.spread,
    mod1Source: 12, mod1Dest: 1, mod1Amount: 0.5, mod2Source: 11, mod2Dest: 5, mod2Amount: 1, mod3Source: 11, mod3Dest: 4, mod3Amount: 0.6, mod4Source: 10, mod4Dest: 3, mod4Amount: 0.9,
  })
  const tones = shared.chordFor(song.section, song.bar).tones(55, 69)
  note(tones[(song.bar * 3 + step) % tones.length], 0.9, 14)
}
