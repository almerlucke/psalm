// PLAY: a groove that makes itself: a row of sixteen cells that follows a rule (a cellular automaton), played as hits of conga drums and a tabla.
// A generation is a grain: the cells that are on set how loud, the two halves of the row which hit and where it is in the stereo field and in pitch.
// A new row begins every four bars, from a rule that is more disorderly the further the dance goes (90, the pattern of triangles, then 110, then 54).
const hits = { conga: [1, 4, 2, 7, 3, 9, 5, 12, 6, 10, 8, 14], tabla: [2, 5, 1, 8, 4, 11, 3, 14, 6, 9, 7, 13] }
const plan = {
  Fire:    { sound: "conga", rule: 0.05, level: [0.4, 0.6] },
  Tongues: { sound: "tabla", rule: 0.4, level: [0.6, 0.8] },
  Dance:   { sound: "conga", rule: 0.8, level: [0.8, 1], rule2: 1 },
  Amen:    { sound: "tabla", rule: 0.05, level: [0.5, 0], on: bar => bar < 4 },
}
let cfg = null
function section(name) { cfg = plan[name] }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const beat = 60 / bpm()
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]) })
  if (song.bar % 4 !== 0) return
  const key = song.section === "Dance" ? 64 : 62
  const rule = cfg.rule2 && song.bar >= 12 ? cfg.rule2 : cfg.rule
  set({
    sound: cfg.sound, slices: 1, sliceSeq: hits[cfg.sound], position: 0, spray: 0, scan: 0, grainSize: 200, window: 0, stereoSpread: 0, octave: 0,
    scale: "pentatonic", scaleRoot: key, filter: 1, cutoff: 3500, resonance: 0.2,
    model: 15, modelTime: 2.2 * beat, modelA: rule, modelB: 0, modelRhythm: 1, modelSpread: 0,
    mod1Source: 10, mod1Dest: 1, mod1Amount: 0.6, mod2Source: 11, mod2Dest: 3, mod2Amount: 1, mod3Source: 12, mod3Dest: 4, mod3Amount: 0.7,
  })
  note(key - 2 + (song.bar % 8 === 4 ? 5 : 0), 0.8, 4 * 16 - 0.5)
}
