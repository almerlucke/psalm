// CHOIR: the chants, sung slowly from beginning to end. (Before: grains from the places where the chant rests on its home note, in
// another order for every chord; it was nervous and the phrases were never heard. Now each choir takes its chant once through the
// section, stretched to the length of the section, near its own pitch, and holds the note for the whole section.)
//
// Older text, still true of the pitch: the chants. Two choirs play this script (ROLE is "low" or "high", set above it): a granular synth that
// plays a recording of a chant, grain by grain. The grains are not taken from anywhere: they come from the places where the
// singers rest on their home note (shared.chants says where, and how far off each one is), so every grain is
// put right to the note that is played, the chords are in tune and the chant is never a clash.
// A chant for every part of the song, in the order of the story: the Ad te levavi (to you I lift up my soul) for the stillness,
// the Factus est repente (suddenly there came a sound from heaven, the Holy Spirit on Pentecost) for the wind and the fire, the
// Epistle of Easter (Christ is risen, and the Spirit of him who raised him lives in you) for the indwelling, the Crux
// fidelis (the likeness of Christ) for the glory, and the Ad te levavi again at the end.
// level: from one end of the section to the other; vel: how loud the notes are; size, spray: the grains.
const high = ROLE === "high"
const plan = {
  Waiting:    { low: { sound: "procedamus", level: [0.35, 0.6], vel: 0.5, density: 7, size: 520, spray: 0.03, on: bar => bar >= 1 } },
  Wind:       { low: { sound: "factus", level: [0.32, 0.63], vel: 0.5, density: 10, size: 420, spray: 0.04 },
                high: { sound: "factus", level: [0, 0.42], vel: 0.5, density: 8, size: 380, spray: 0.03, on: bar => bar >= 5 } },
  Fire:       { low: { sound: "johannes", level: [0.56, 0.7], vel: 0.5, density: 12, size: 360, spray: 0.03 },
                high: { sound: "factus", level: [0.42, 0.63], vel: 0.55, density: 11, size: 300, spray: 0.03, octave: 0.02, echo: 0.25 } },
  Indwelling: { low: { sound: "crux", level: [0.63, 0.7], vel: 0.5, density: 12, size: 380, spray: 0.03, both: true },
                high: { sound: "johannes", level: [0.35, 0.56], vel: 0.5, density: 9, size: 400, spray: 0.03, on: bar => bar >= 4 } },
  Glory:      { low: { sound: "crux", level: [0.7, 0.7], vel: 0.55, density: 14, size: 340, spray: 0.03, both: true },
                high: { sound: "procedamus", level: [0.56, 0.7], vel: 0.5, density: 12, size: 320, spray: 0.03, octave: 0.02, echo: 0.3 } },
  Amen:       { low: { sound: "procedamus", level: [0.42, 0.21], vel: 0.55, density: 8, size: 480, spray: 0.03 },
                high: { sound: "factus", level: [0.42, 0], vel: 0.45, density: 7, size: 420, spray: 0.03, on: bar => bar < 8, echo: 0.25 } },
}
// how long each chant is, in seconds, and how long a bar is (the tempo of the song is 60)
const lengths = { procedamus: 132.5, factus: 10, johannes: 41, crux: 43.9 }
// how far into each chant the last section got (0 to 1): a chant longer than a section goes on where it stopped
shared.chantAt = shared.chantAt || {}
const barSeconds = 4
let cfg = null, started = false
function section(name) { cfg = (plan[name] || {})[ROLE] || null; started = false }

// the note a chant is sung on: the tonic of the key (D, in the Glory E) in the octave nearest to its own home note, never more than a
// fourth above it (a voice sung faster than recorded turns into a duck) and mostly below
function sungOn(home, pc) {
  let best = null
  for (let n = Math.ceil(home - 9); n <= Math.floor(home + 4); n++) {
    if (((n % 12) + 12) % 12 === pc && (best === null || Math.abs(n - home) < Math.abs(best - home))) best = n
  }
  return best
}

function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  const bar = song.bar
  if (cfg.on && !cfg.on(bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  // the level moves through the section, a bar at a time
  set({ level: lerp(cfg.level[0], cfg.level[1]) })
  if (started) return
  started = true
  const chant = shared.chants[cfg.sound]
  const left = song.bars - bar
  // the chant is stretched so that it ends with the section (and at least to one and a half times its length)
  const stretch = Math.max(1.5, left * barSeconds / lengths[cfg.sound])
  // a long chant (the Procedamus) is not heard whole in a section: it starts where the last section left it
  const seconds = left * barSeconds / stretch
  const fraction = Math.min(1, seconds / lengths[cfg.sound])
  const from = fraction >= 0.99 ? 0 : (shared.chantAt[cfg.sound] || 0)
  shared.chantAt[cfg.sound] = fraction >= 0.99 ? 0 : (from + fraction) % 1
  const on = sungOn(chant.root, song.section === "Glory" ? 4 : 2)
  set({
    sound: cfg.sound, stretch, position: from, overlap: 4, grainSize: high ? 600 : 700, spray: 0.01, jitter: 0.3,
    octave: 0, pitchSpread: 0.08, positionSeq: [], pitchSeq: [],
    // every grain has a filter, opened a little and closed by a slow lfo (a breath of about 14 s); the high choir has a soft echo of itself
    filter: 1, cutoff: cfg.cut || (high ? 5500 : 3800), resonance: 0.1, keyTrack: 0.3,
    mod1Source: 1, mod1Dest: 5, mod1Amount: 0.3, mod1Rate: high ? 0.06 : 0.08,
    feedback: cfg.echo || 0, feedbackTime: 0.9, feedbackPitch: 0,
  })
  // the low choir sings the chant and the same chant a fifth below it, as the monks did (organum); the high one only the chant
  note(high ? [on] : [on, on - 7], cfg.vel, left * 16 - 0.5)
}
