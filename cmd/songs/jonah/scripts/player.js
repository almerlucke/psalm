// PLAYER: plays a part of a scene from what the patch wrote in front of it, `const V = {...}`. A bar is sixteen steps and a line says what happens
// in them in words: a note a step (`D4`, `Bb3`, or a chord `D3+A3`), `-` the note before goes on, `.` a rest; in a drum part `x` is a hit, `X` a hard one,
// `o` a soft one. The line of bar n is lines[n % lines.length]. V says which kind of part it is:
//   mode "line"  the notes of the lines, with the length they are written (legato: a part of it, 0.9)
//   mode "drum"  the hits of the lines, all at one pitch (V.pitch)
//   mode "pad"   the chord of every bar (chords: ["Dm", "Dm", "Bb"]; a chord that goes on for bars is one note), voiced by voicing: "close" (close(lo)),
//                "bass" (the root and the fifth, at bass), "open" (bass, fifth and the chord above)
//   mode "arp"   the tones of the chord of the bar (between lo and hi) in the order of arp (indexes), one every `every` steps
// vel is how hard, dyn a list of factors by bar, active a list of 0 and 1 by bar (a bar that is 0 is silent); lean and jitter are a late start and its
// spread, in steps (a note is not exactly on the beat). set is what the synth gets before the first note.
// the random numbers (the little lateness of a note) begin again with every round of the loop, so every round is the same music and a file of one round loops as it is
const seed0 = (V.seed || 1) * 2654435761 >>> 0
let seed = seed0
const rand = () => { seed = (seed + 0x6D2B79F5) >>> 0; let t = seed; t = Math.imul(t ^ (t >>> 15), t | 1); t ^= t + Math.imul(t ^ (t >>> 7), t | 61); return ((t ^ (t >>> 14)) >>> 0) / 4294967296 }
const cache = {}
let started = false
function parse(text) {
  if (cache[text]) return cache[text]
  const toks = text.trim().split(/\s+/)
  if (toks.length !== 16) throw new Error("a bar has sixteen steps, this has " + toks.length + ": " + text)
  const out = toks.map(() => null)
  let on = -1
  toks.forEach((t, i) => {
    if (t === "-") { if (on >= 0) out[on].len++ }
    else if (t === ".") on = -1
    else {
      let p = null, v = 1
      if (V.mode === "drum") { p = pitch(V.pitch); v = t === "X" ? 1.25 : t === "o" ? 0.55 : 1 }
      else p = t.includes("+") ? t.split("+").map(x => pitch(x)) : pitch(t)
      out[i] = { p, len: 1, v }
      on = i
    }
  })
  return (cache[text] = out)
}
const at = (list, bar, fallback) => (list && list.length ? list[bar % list.length] : fallback)
const delay = () => Math.max(0, (V.lean || 0) + (rand() - 0.5) * (V.jitter || 0))
function trigger(ev) {
  const step = ev.step % 16, bar = song.bar
  if (!started) { started = true; if (V.set) set(V.set) }
  if (bar === 0 && step === 0) seed = seed0
  if (!at(V.active, bar, 1)) return
  const dyn = at(V.dyn, bar, 1)
  const vel = Math.min(1, (V.vel || 0.7) * dyn)
  const legato = V.legato || 0.9
  if (V.mode === "line" || V.mode === "drum") {
    const e = parse(at(V.lines, bar, ". . . . . . . . . . . . . . . ."))[step]
    if (!e) return
    const len = V.mode === "drum" ? 1 : Math.max(0.5, e.len * legato)
    note(e.p, Math.min(1, vel * e.v * (e.len >= 3 ? 1.05 : 1) * (0.94 + 0.12 * rand())), len, delay())
  } else if (V.mode === "pad" && step === 0) {
    const name = at(V.chords, bar, null)
    // a chord that is the same as in the bar before, and a bar that was not silent, goes on: it is not played again
    const before = bar > 0 ? at(V.chords, bar - 1, null) : null
    if (name === before && bar > 0 && at(V.active, bar - 1, 1)) return
    let run = 1
    while (bar + run < song.bars && at(V.chords, bar + run, null) === name && at(V.active, bar + run, 1)) run++
    const c = chord(name)
    const low = V.bass || 38
    const voicing = V.voicing || "close"
    const notes = voicing === "bass" ? [c.bass(low), c.bass(low) + 7] : voicing === "open" ? [c.bass(low), c.bass(low) + 7, ...c.close(V.lo || 55)] : [...(V.bass ? [c.bass(low)] : []), ...c.close(V.lo || 55)]
    note(notes, vel, run * 16 * legato, V.lean ? delay() : 0)
  } else if (V.mode === "arp" && step % (V.every || 2) === 0) {
    const c = chord(at(V.chords, bar, "D"))
    const tones = c.tones(V.lo || 55, V.hi || 79)
    const every = V.every || 2
    const k = (bar * 16 + step) / every
    const idx = at(V.arp, k, 0)
    const accent = step % 8 === 0 ? 1.1 : step % 4 === 0 ? 1 : 0.85
    note(tones[idx % tones.length], Math.min(1, vel * accent * (0.92 + 0.16 * rand())), every * 1.9, delay())
  }
}
