// FLUTE: a modelled flute (a pipe blown over its edge, with a vibrato that comes in after the start) that accompanies the piano: long notes, one in every
// bar, that follow the chords by the smoothest way (every note is the tone of the chord that is nearest to the one before it, so the line moves by steps
// and hardly leaps), coming in a little after the piano, and singing a tone or so above the tune. In the Tongues and the Dance, in every second bar, a quick
// pickup of two notes leads into the next bar. In the Wind it is a single call now and then; it plays the tune's last note again in the Amen and stops.
const plan = {
  Wind:    { vel: 0.4, every: 4, on: bar => bar >= 4 },
  Fire:    { vel: 0.5, on: bar => bar >= 2 },
  Tongues: { vel: 0.55, pickup: true },
  Dance:   { vel: 0.62, pickup: true, up: true },
  Amen:    { vel: 0.4, on: bar => bar < 2 },
}
let cfg = null, prev = 76
function section(name) { cfg = plan[name]; prev = 76 }
// the tone of a chord nearest to p, other than p itself when there is another
function nearest(tones, p) {
  const others = tones.filter(t => t !== p)
  const pool = others.length ? others : tones
  return pool.reduce((best, t) => (Math.abs(t - p) < Math.abs(best - p) ? t : best))
}
function trigger(ev) {
  if (!cfg) return
  const step = ev.step % 16
  if (cfg.on && !cfg.on(song.bar)) return
  const c = shared.chordFor(song.section, song.bar)
  if (step === 0 && (!cfg.every || song.bar % cfg.every === 0)) {
    const lo = cfg.up ? 76 : 71
    const p = nearest(c.tones(lo, lo + 12), prev)
    prev = p
    // a little after the beat, the length of the bar and a little over, so the breath of one note goes into the next
    note(p, cfg.vel, 15.5, 0.3)
  }
  if (cfg.pickup && song.bar % 2 === 1 && step === 13) {
    const next = shared.chordFor(song.section, song.bar + 1)
    const lo = cfg.up ? 76 : 71
    const target = nearest(next.tones(lo, lo + 12), prev)
    // two quick notes: the one a step under, and the one above it, into the next bar
    note(target - 2, cfg.vel * 0.6, 1.2, 0.2)
    note(target + (target + 2 <= lo + 14 ? 2 : -3), cfg.vel * 0.55, 1.2, 0.2)
  }
}
