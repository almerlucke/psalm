// WATERS: the Spirit of God hovered over the face of the waters (Genesis 1:2), and the waters are rain: a simulation of drops, after examples/granular/drops.
// No recording: every drop is a short grain of a sine (a tenth of a second, a quick pluck of a shape) that begins a little below its pitch and rises to
// it (a bubble: the `glide`), at a pitch of its own (spread over an octave and a half, 520 to 1500 Hz, and held to the pentatonic scale of the key, so the rain is in
// tune), at a time of its own (grains at random: jitter 1), a loudness of its own and a place of its own in the stereo field. A slow noise makes
// the shower thicken and thin. It is rain in the Hovering (more and more of it), it thins as the wind rises, and it comes back, a few drops, in the Amen.
const plan = {
  Hovering: { level: [0.4, 1], density: [2, 7] },
  Wind:     { level: [1, 0.4], density: [7, 2.5], on: bar => bar < 9 },
  Amen:     { level: [0.7, 0], density: [4, 1.5] },
}
let cfg = null, started = false
function section(name) { cfg = plan[name]; started = false }
function trigger(ev) {
  if (!cfg || ev.step % 16 !== 0) return
  if (cfg.on && !cfg.on(song.bar)) return
  const lerp = (a, b) => a + (b - a) * song.progress
  set({ level: lerp(cfg.level[0], cfg.level[1]), density: lerp(cfg.density[0], cfg.density[1]) })
  if (started) return
  started = true
  set({
    source: 1, wave: 0, grainSize: 110, shape: 0.85, window: 0, jitter: 1, scan: 0, spray: 0, stereoSpread: 1, octave: 0,
    // a drop: begins a little more than a semitone below and rises (negative glide: a small one, a bigger swoop goes through notes that are not in the scale), the pitch of each different, within the pentatonic scale of the key
    glide: -1.2, pitchSpread: 9, scale: "pentatonic", scaleRoot: 62, filter: 1, cutoff: 3500, resonance: 0.1,
    // the size and the loudness of every drop are different, and a slow noise (one swell in about ten seconds) makes the shower thicken and thin
    mod1Source: 2, mod1Dest: 2, mod1Amount: 0.35, mod2Source: 2, mod2Dest: 4, mod2Amount: 0.7, mod3Source: 14, mod3Dest: 6, mod3Amount: 0.6, mod3Rate: 0.1,
  })
  note(81, 0.7, (song.bars - song.bar) * 16 - 0.5)
}
