// PIANO: the one instrument that is not granular, a modelled piano, and in this piece the one that has the tune: sixteen bars of a lilting melody in D
// (over the D, A, Bm and G of the Fire, four bars each), a call and an answer in every two bars. It is not on the beat: every note is a little late or a little
// early by its own amount (and the notes in between the beats lean back more), the long notes are held into the next (the pedal stays down, so it is a wash of
// sound) and every four bars the phrase swells. The left hand is not an oom-pah but chords that are rolled from the bottom up, wide, that ring: the root, the fifth and a tenth, and in the busier
// sections a softer roll of the chord an octave and more up, halfway through the bar. The Fire plays the tune as it is, the Tongues play it over other chords (the long notes are moved
// to the chords), and the Dance a whole step up, in E, with the long notes doubled an octave below and a soft octave above. In the Wind only the beginning of
// every second bar is heard, like a thing remembered; in the Hovering and the Amen it is single bells, and the piece ends on one soft chord. The granular KEYS follow every note.
const tune = [
  // D
  "F#5 - . D5 . F#5 - . A5 - - - F#5 - . .", "E5 - . C#5 . E5 - . F#5 - - - D5 - . .",
  "F#5 - . D5 . F#5 - . A5 - - - F#5 - . .", "A5 - . F#5 . D5 - . F#5 - - - D5 - . .",
  // A
  "E5 - . A4 . C#5 - . E5 - - - C#5 - . .", "D5 - . B4 . D5 - . E5 - - - C#5 - . .",
  "E5 - . A4 . C#5 - . E5 - - - C#5 - . .", "E5 - . C#5 . A4 - . C#5 - - - A4 - . .",
  // Bm
  "D5 - . B4 . D5 - . F#5 - - - D5 - . .", "C#5 - . A4 . C#5 - . D5 - - - B4 - . .",
  "D5 - . B4 . D5 - . F#5 - - - D5 - . .", "F#5 - . D5 . B4 - . D5 - - - B4 - . .",
  // G
  "B4 - . G4 . B4 - . D5 - - - B4 - . .", "A4 - . F#4 . A4 - . B4 - - - G4 - . .",
  "B4 - . G4 . B4 - . D5 - - - B4 - . .", "D5 - . B4 . G4 - . B4 - - - D5 - - -",
]
const plan = {
  Hovering: { vel: 0.42, gain: 12, bell: true },
  Wind:     { vel: 0.5, gain: 13, memory: true },
  Fire:     { vel: 0.58, gain: 14, left: 1 },
  Tongues:  { vel: 0.6, gain: 14, left: 2, fit: true },
  Dance:    { vel: 0.64, gain: 14, left: 2, up: 2, double: true },
  Amen:     { vel: 0.45, gain: 12, bell: true },
}
const rand = (() => { let a = 61; return () => { a = (a + 0x6D2B79F5) >>> 0; let t = a; t = Math.imul(t ^ (t >>> 15), t | 1); t ^= t + Math.imul(t ^ (t >>> 7), t | 61); return ((t ^ (t >>> 14)) >>> 0) / 4294967296 } })()
let cfg = null, last = null, tick = 0
const queue = new Map() // tick -> notes [{ p, v, len }]
// what the piano is going to play, for the KEYS (the granular piano that follows it): planned two ticks ahead, so they see it whatever script goes first
shared.pianoLine = queue
const put = (k, e) => queue.set(k, [...(queue.get(k) || []), e])
function section(name) { cfg = plan[name]; last = null; set({ level: cfg ? cfg.gain : 12 }) }
const keyTones = (lo, hi) => { const r = song.section === "Dance" ? 4 : 2, pcs = [0, 2, 4, 7, 9].map(x => (x + r) % 12), out = []; for (let p = lo; p <= hi; p++) if (pcs.includes(p % 12)) out.push(p); return out }
// the bar of the tune that is played in this bar of the song
function barOfTune() {
  if (song.section === "Dance" && song.bar >= 16) return song.bar - 16 // the last eight bars begin the tune again
  return song.bar % 16
}
function play(c) {
  const steps = shared.line(tune[barOfTune()])
  // the phrase swells over four bars, and falls back a little at the end of it
  const sw = [0.88, 0.96, 1.06, 0.94][song.bar % 4]
  steps.forEach((e, step) => {
    if (!e) return
    if (cfg.memory && (song.bar % 2 !== 0 || step > 3)) return // a thing remembered: the beginning of every second bar
    let p = e.pitch + (cfg.up || 0)
    if (cfg.fit && e.len >= 3) p = shared.fit(p, c)
    // not on the beat: a little late by its own amount, the notes between the beats leaning back more, the long ones a touch more
    const lean = (step % 4 !== 0 ? 0.18 : 0.05) + (e.len >= 3 ? 0.08 : 0) + (rand() - 0.4) * 0.14
    const accent = e.len > 1 ? 1.1 : 1
    const v = cfg.vel * sw * accent * (0.9 + 0.2 * rand())
    const len = Math.min(14, e.len * 3 + 1) // held into the next
    put(tick + 2 + step, { p, v, len, d: Math.max(0, lean) })
    if (e.len >= 3) put(tick + 2 + step, { p: p + 12, v: v * 0.3, len: len - 1, d: Math.max(0, lean) + 0.1 }) // a soft octave above, a breath later
    if (cfg.double && e.len >= 3) put(tick + 2 + step, { p: p - 12, v: v * 0.55, len, d: Math.max(0, lean) })
  })
  // the left hand: a chord rolled from the bottom up, wide, that rings
  const low = c.bass(40)
  const wide = [low, low + 7, c.close(52)[0] || low + 16]
  wide.forEach((p, k) => put(tick + 2, { p, v: cfg.vel * (0.62 - 0.07 * k) * sw, len: 15, d: 0.05 + 0.4 * k }))
  if (cfg.left >= 2) c.close(60).slice(0, 3).forEach((p, k) => put(tick + 2 + 8, { p, v: cfg.vel * (0.36 - 0.03 * k), len: 7, d: 0.1 + 0.3 * k })) // a softer roll an octave up, halfway
}
function trigger(ev) {
  tick++
  if (!cfg) return
  const step = ev.step % 16
  const c = shared.chordFor(song.section, song.bar)
  // the last chord of the piece: soft, wide, ringing
  if (song.section === "Amen" && song.bar === song.bars - 2 && step === 14) {
    const b = c.bass(38)
    put(tick + 2, { p: [b, b + 7, ...c.close(55)], v: 0.28, len: 4 * 16, chord: true })
  }
  if (song.section === "Amen" && song.bar === song.bars - 1 && step === 0) {
    ;(queue.get(tick) || []).forEach(e => note(e.p, e.v, e.len, e.d || 0))
    queue.delete(tick - 3)
    return
  }
  // the pedal: up where the chord changes, down a sixteenth later
  if (step === 0 && c !== last) { set({ sustain: 0 }); last = c }
  if (step === 1 && (song.bar === 0 || shared.chordFor(song.section, song.bar - 1) !== c)) set({ sustain: 1 })
  if (step === 0 && !(song.section === "Amen" && song.bar >= song.bars - 2)) {
    if (cfg.bell) {
      if (song.bar % 2 === 0 && !(song.section === "Hovering" && song.bar < 2)) {
        const t = keyTones(72, 86)
        put(tick + 2, { p: shared.fit(t[Math.floor(rand() * t.length)], c), v: cfg.vel, len: 28 })
      }
    } else {
      play(c)
    }
  }
  ;(queue.get(tick) || []).forEach(e => note(e.p, Math.min(e.v, 0.8), e.len, e.d || 0))
  queue.delete(tick - 3) // kept a few ticks: the keys may look at a tick after the piano did
}
