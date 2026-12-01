// HANDS: more percussion, played like the pulse (a hit of a recording for every grain, found by its onset, in a rhythm of levels) but
// from other recordings, a new one for every part of the song: wooden tubes in the Wind (a few soft knocks), a tambourine in the Fire
// (a light shake on the off beats), a tabla in the Indwelling (the Spirit speaking quietly in us), conga drums in the Glory (the hands
// that clap for joy), and the wooden tubes again, sparse, in the Amen. The tubes, the tabla and the conga have notes of their own: with `tune` every grain is pulled to the nearest tone of the pentatonic scale of the key (the pitch of each hit is tracked), so they cannot be out of tune with the rest. The tambourine of the Fire is not cut into hits but played as the loop it is (2 bars at 90 bpm: `loopBPM`), so that it goes at the tempo of the song. They sit above the heartbeat of the pulse and never on top of it.
const walk = genny.rwalk(30, 0, 63, 9)
const plan = {
  Wind:       { sound: "tubes", level: [1.2, 2.2], sync: 2,   amps: [0.8, 0, 0, 0.5, 0, 0, 0.6, 0], on: bar => bar >= 4, cut: 6000, note: 60, tune: 1 },
  Fire:       { sound: "tamb",  level: [1.05, 1.75], sync: 0, amps: [], loop: 90, density: 26, cut: 2800, note: 57 },
  Indwelling: { sound: "tabla", level: [0.9, 1.3], sync: 0.5, amps: [0.8, 0, 0.4, 0, 0.6, 0.3, 0, 0], cut: 5500, note: 62, tune: 1 },
  Glory:      { sound: "conga", level: [0.7, 1],   sync: 0.5, amps: [0.7, 0.3, 0.5, 0, 0.6, 0.3, 0.5, 0.4], cut: 6000, note: 62, tune: 1 },
  Amen:       { sound: "tubes", level: [1.2, 0.3], sync: 2,   amps: [0.7, 0, 0, 0, 0, 0.4, 0, 0], on: bar => bar < 6, cut: 5000, note: 60, tune: 1 },
}
let cfg = null, count = 0
function section(name) { cfg = plan[name]; count = 0 }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]) })
  if (song.bar % 4 !== 0 && count > 0) return
  count++
  set({
    sound: cfg.sound, reverse: 1, slices: cfg.loop ? 0 : 1, loopBPM: cfg.loop || 0, position: 0, spray: 0, scan: 0, sync: cfg.sync, jitter: cfg.loop ? 0.15 : 0.04,
    density: cfg.density || 30, grainSize: cfg.loop ? 90 : 260, window: cfg.loop ? 1 : 0, shape: cfg.loop ? 0.2 : 0.75,
    filter: 1, cutoff: cfg.cut, resonance: 0.1, keyTrack: 0.2, pitchSpread: cfg.tune ? 0 : 0.03, stereoSpread: 0.8,
    // the notes of the key, for the sounds that have a pitch of their own (the pitch of every hit is tracked)
    tune: cfg.tune || 0, scale: cfg.tune ? "pentatonic" : 0, scaleRoot: song.section === "Glory" ? 64 : 62,
    sliceSeq: walk.take(16).map(Math.round), ampSeq: cfg.amps,
  })
  note(cfg.note, 0.6, Math.min(4, song.bars - song.bar) * 16 - 0.5)
}
