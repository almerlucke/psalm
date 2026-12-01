// DROPS: single drops of water, a soft pluck of a sine that begins a little under its pitch and rises to it (the `glide` of the grains synth), few of
// them and far apart, each its own pitch (within a scale), loudness and place, with a long hall to fall into. Settings from V: density (drops a
// second), pitch (the middle note), spread (semitones), level, cutoff, scale, root.
let started = false
function trigger(ev) {
  if (ev.step % 16 !== 0 || song.bar !== 0) return
  if (!started) {
    started = true
    set({
    source: 1, wave: 0, grainSize: V.size || 140, shape: 0.9, window: 0, jitter: 1, scan: 0, spray: 0, stereoSpread: 1, octave: 0,
    glide: -1.2, pitchSpread: V.spread || 9, scale: V.scale || "pentatonic", scaleRoot: V.root || 62, filter: 1, cutoff: V.cutoff || 2500, resonance: 0.1,
    density: V.density || 1, level: V.level || 0.8,
    mod1Source: 2, mod1Dest: 4, mod1Amount: 0.7, mod2Source: 14, mod2Dest: 6, mod2Amount: 0.5, mod2Rate: 0.08,
    })
  }
  note(V.pitch || 76, 0.7, song.bars * 16 - 0.5) // one note for the loop, again at the beginning of the next
}
