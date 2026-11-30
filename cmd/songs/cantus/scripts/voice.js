// VOICE: one cloud of a chant, in the way of examples/granular/loopup. Before this script the patch has written `const V = {...}`: the
// voice. A grain is a short piece of the chant (a few hundred milliseconds, a hundred of them at once: `overlap`), played at about the
// speed it was sung (the note is the note the chant rests on, so the speed is one within a few cents), half of the grains backwards, in a
// place that scatters over a second or so (spray) round a position that glides through the recording in a straight line (scan: the
// recording moves by this much of its own speed, 0.05 is one pass in twenty times its length).
//
// The voice is silent until its time (`in`, in bars: a note that begins then and lasts to the end of `out`), swells in, stays and goes
// away again, and while the others join, its grains spread a little in pitch (a thicker, less pure choir). All times are in bars from the
// beginning of the piece, counted here (a trigger is a sixteenth).
let tick = -1
const smooth = (x, a, b) => x <= a ? 0 : x >= b ? 1 : 0.5 * (1 - Math.cos(Math.PI * (x - a) / (b - a)))
function trigger() {
  tick++
  if (tick % 4 !== 0) return // a beat
  const bar = tick / 16
  const gain = V.level * smooth(bar, V.in[0], V.in[1]) * (1 - smooth(bar, V.out[0], V.out[1]))
  const thick = smooth(bar, 38, 75) * (1 - smooth(bar, 90, 115))
  if (tick === Math.round(V.in[0] * 16)) {
    set({
      sound: V.sound, position: V.start, scan: V.scan, stretch: 0, sync: 0, jitter: 0.5,
      overlap: V.overlap, grainSize: V.size, spray: V.spray, window: 0, reverse: 0.5, stereoSpread: 1, filter: 0, octave: 0,
      // every grain a different length and a different loudness (the loopup grains are 20 to 700 ms and between 0.05 and 0.35)
      mod1Source: 2, mod1Dest: 2, mod1Amount: 0.5, mod2Source: 2, mod2Dest: 4, mod2Amount: 0.6,
    })
    note(V.note, 0.8, (V.out[1] - V.in[0]) * 16 - 0.5)
  }
  if (bar >= V.in[0] && bar < V.out[1]) set({ level: gain, pitchSpread: 0.06 + 0.3 * thick })
}
