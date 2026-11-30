// CHOIR: the chants as slow clouds, the sound of examples/granular/loopup. Two choirs play this script (ROLE is "low" or "high", set
// above it): a granular synth that plays a recording of a chant, but not as phrases: a thick cloud of short grains (a few hundred
// milliseconds, thirty or forty of them at once, `overlap`) played at the speed the chant was sung, half of them backwards, scattered
// over a second or so (`spray`) round a place that glides through the recording in a straight line, so slowly (`scan`) that a section
// is half a pass. What is heard is not the words but what the singers do with breath and vowel, a colour that changes as the voice
// moves through its chant. A chant that is longer than the section goes on in the next section where it stopped.
//
// The low choir sings on the tonic of the key (D, in the Glory E), the high one a fifth above it (A, B); each chant is moved by a few
// semitones at most to that note (a chant played faster than it was sung turns into a duck), so the speed of the grains is always
// within about a fourth of the recording.
// A chant for every part of the song, in the order of the story: the Procedamus (let us go forth in peace) for the stillness, the Factus
// est repente (suddenly there came a sound from heaven, the Holy Spirit on Pentecost) for the wind and the fire, the Hymnus of St John and
// the Crux fidelis (the likeness of Christ) for the indwelling and the glory, and the Procedamus again at the end.
// level: from one end of the section to the other; vel: how loud the notes are.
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
// a chant that is played through with a wide spray is smeared more than one with a narrow; the long Procedamus has the widest
const sprays = { procedamus: 1.5, factus: 0.4, johannes: 0.6, crux: 0.6 }
// how far into each chant the last section got (0 to 1)
shared.chantAt = shared.chantAt || {}
const barSeconds = 4
let cfg = null, started = false
function section(name) { cfg = (plan[name] || {})[ROLE] || null; started = false }

// the note a chant is sung on: the note of the key (a pitch class) in the octave nearest to its own home note, never more than a
// fourth above it and mostly below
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
  set({ level: lerp(cfg.level[0], cfg.level[1]) * 1.1 })
  if (started) return
  started = true
  const chant = shared.chants[cfg.sound]
  const left = song.bars - bar
  // half a pass through the chant in the rest of the section, from where the last section stopped
  const scan = 0.5 * lengths[cfg.sound] / (left * barSeconds)
  const from = shared.chantAt[cfg.sound] || 0
  shared.chantAt[cfg.sound] = (from + 0.5) % 1
  const glory = song.section === "Glory"
  const on = sungOn(chant.root, high ? (glory ? 11 : 9) : (glory ? 4 : 2))
  set({
    sound: cfg.sound, position: from, scan, stretch: 0, sync: 0, jitter: 0.5, overlap: high ? 30 : 40, grainSize: 370, spray: sprays[cfg.sound],
    window: 0, reverse: 0.5, stereoSpread: 1, filter: 0, octave: 0, pitchSpread: 0.1, positionSeq: [], pitchSeq: [], feedback: 0,
    // every grain a different length and a different loudness (the loopup grains are 20 to 700 ms and between 0.05 and 0.35)
    mod1Source: 2, mod1Dest: 2, mod1Amount: 0.5, mod2Source: 2, mod2Dest: 4, mod2Amount: 0.6,
  })
  note([on], cfg.vel, left * 16 - 0.5)
}
