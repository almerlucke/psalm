// HEAVEN: after examples/granular/heavenly. Grains of a sine, each a pluck (a quick attack and a long decay, `shape` high), between a
// tenth of a second and two and a half, a few overlapping at any moment, and the pitch of each is the next note of a melody of a hundred
// notes that is said over and over (the pitchSeq): four phrases that climb through six octaves of D major, hang over the top, fall
// into the deep and rise to a close. The grains come at random times (jitter 1), so the melody is not played but rains, a cascade of
// bells in which a tune can be felt, and it goes through the hall and a ping pong echo of two seconds (send B of the mixer).
// It comes with the wind from heaven, is a little lower in the stillnesses and in the Indwelling (an octave down: the deep of the
// melody is warm), lifts into the glory (with the key, a whole step up), and goes out in the Amen.
const freqs = [
  146.83, 220.00, 293.66, 369.99, 440.00, 587.33, 554.37, 587.33, 739.99, 880.00, 1174.66, 1108.73, 987.77, 880.00, 739.99, 659.25, 587.33, 440.00, 369.99, 293.66, 440.00, 587.33, 739.99, 880.00, 880.00,
  880.00, 1174.66, 1318.51, 1479.98, 1760.00, 2349.32, 2217.46, 1760.00, 1479.98, 1760.00, 1975.53, 1760.00, 1479.98, 1318.51, 1174.66, 987.77, 1174.66, 1479.98, 1318.51, 1174.66, 880.00, 987.77, 1174.66, 1318.51, 1174.66,
  587.33, 293.66, 146.83, 196.00, 220.00, 293.66, 440.00, 739.99, 659.25, 587.33, 369.99, 246.94, 293.66, 392.00, 493.88, 587.33, 880.00, 1108.73, 1174.66, 1479.98, 1318.51, 987.77, 880.00, 739.99, 587.33,
  440.00, 587.33, 739.99, 880.00, 1174.66, 1479.98, 1760.00, 1479.98, 1174.66, 987.77, 880.00, 739.99, 587.33, 659.25, 587.33, 440.00, 369.99, 293.66, 220.00, 146.83, 220.00, 293.66, 369.99, 293.66, 146.83,
]
// every note as a number of semitones from the D above middle C (62): the note that is played is the note of the key
const melody = freqs.map(f => Math.round(69 + 12 * Math.log2(f / 440)) - 62)
const plan = {
  Wind:       { level: [0, 0.6], down: 12, on: bar => bar >= 4, density: 5 },
  Fire:       { level: [0.6, 0.9], down: 0, density: 8 },
  Indwelling: { level: [0.5, 0.7], down: 12, density: 6 },
  Glory:      { level: [0.9, 1], down: 0, density: 9 },
  Amen:       { level: [0.7, 0], down: 12, density: 5, on: bar => bar < 8 },
}
let cfg = null, started = false
function section(name) { cfg = plan[name]; started = false }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]) * 0.7 })
  if (started) return
  started = true
  set({
    density: cfg.density, jitter: 1, grainSize: 800, window: 0, shape: 0.85, wave: 0, scan: 0, spray: 0, stereoSpread: 1, filter: 0, pitchSeq: melody,
    // every grain a different length (a tenth of a second to two and a half) and a different loudness
    mod1Source: 2, mod1Dest: 2, mod1Amount: 0.7, mod2Source: 2, mod2Dest: 4, mod2Amount: 0.5,
  })
  const key = song.section === "Glory" ? 64 : 62
  note(key - cfg.down, 0.7, (song.bars - song.bar) * 16 - 0.5)
}
