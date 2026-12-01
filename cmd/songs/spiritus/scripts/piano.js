// PIANO: the one instrument that is not granular, a modelled piano that dances along: short, light notes that skip about the pentatonic scale of
// the key on a rhythm that is off the beat (four small patterns of hits that change from bar to bar), with a left hand that goes oom-pah
// (the root and then the fifth above it) from the Fire on. The notes are short and soft, so it is all steps and no weight; the pedal
// only lifts and falls where the chord changes. In the Hovering and the Amen it plays single bells (a note every two bars), and the piece ends on one soft chord.
// The granular KEYS follow every note of it. The random numbers are seeded, so a render is always the same.
const rand = (() => { let a = 61; return () => { a = (a + 0x6D2B79F5) >>> 0; let t = a; t = Math.imul(t ^ (t >>> 15), t | 1); t ^= t + Math.imul(t ^ (t >>> 7), t | 61); return ((t ^ (t >>> 14)) >>> 0) / 4294967296 } })()
const rhythms = [[0, 3, 6, 8, 11, 14], [0, 2, 6, 7, 10, 12, 15], [0, 4, 6, 10, 12, 14], [2, 3, 8, 10, 11, 14]]
const plan = {
  Hovering: { vel: 0.42, gain: 11, bell: true },
  Wind:     { vel: 0.5, gain: 12, thin: 3, lo: 64, hi: 84 },
  Fire:     { vel: 0.55, gain: 13, oompah: true, lo: 62, hi: 86 },
  Tongues:  { vel: 0.58, gain: 13, oompah: true, lo: 62, hi: 88 },
  Dance:    { vel: 0.62, gain: 13, oompah: true, lo: 64, hi: 90, double: true },
  Amen:     { vel: 0.45, gain: 11, bell: true },
}
let cfg = null, last = null, tick = 0, n = 0
const queue = new Map() // tick -> notes [{ p, v, len }]
// what the piano is going to play, for the KEYS (the granular piano that follows it): planned two ticks ahead, so they see it whatever script goes first
shared.pianoLine = queue
const put = (k, e) => queue.set(k, [...(queue.get(k) || []), e])
function section(name) { cfg = plan[name]; last = null; set({ level: cfg ? cfg.gain : 12 }) }
// the pentatonic scale of the key (D, and E in the Dance)
const keyTones = (lo, hi) => { const r = song.section === "Dance" ? 4 : 2, pcs = [0, 2, 4, 7, 9].map(x => (x + r) % 12), out = []; for (let p = lo; p <= hi; p++) if (pcs.includes(p % 12)) out.push(p); return out }
let at = 0 // where in the scale the tune is
function dance(c) {
  const t = keyTones(cfg.lo, cfg.hi)
  const r = cfg.thin ? rhythms[n % rhythms.length].filter((_, k) => k % cfg.thin === 0) : rhythms[(n + (rand() < 0.4 ? 1 : 0)) % rhythms.length]
  n++
  if (n === 1 || at >= t.length) at = Math.floor(t.length * 0.4)
  r.forEach((step, k) => {
    // a walk: mostly a step, now and then a skip, and a pull back to the middle of the scale
    const d = [-2, -1, -1, 1, 1, 2, 3][Math.floor(rand() * 7)] + (at > t.length * 0.7 ? -1 : at < t.length * 0.25 ? 1 : 0)
    at = Math.max(0, Math.min(t.length - 1, at + d))
    let p = t[at]
    if (k === r.length - 1) p = shared.fit(p, c) // the last of the bar lands on a tone of the chord
    const accent = [3, 6, 11, 14].includes(step) ? 1.15 : 1
    put(tick + 2 + step, { p, v: cfg.vel * accent * (0.9 + 0.2 * rand()), len: 3 })
    if (cfg.double && k === 0) put(tick + 2 + step, { p: p - 12, v: cfg.vel * 0.6, len: 3 })
  })
  if (cfg.oompah) {
    put(tick + 2, { p: c.bass(40), v: cfg.vel * 0.75, len: 5 })
    put(tick + 2 + 8, { p: c.bass(40) + 7, v: cfg.vel * 0.6, len: 5 })
  }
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
    ;(queue.get(tick) || []).forEach(e => note(e.p, e.v, e.len))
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
    } else if (cfg) {
      dance(c)
    }
  }
  ;(queue.get(tick) || []).forEach(e => note(e.p, Math.min(e.v, 0.8), e.len))
  queue.delete(tick - 3) // kept a few ticks: the keys may look at a tick after the piano did
}
