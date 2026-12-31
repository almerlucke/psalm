# wavesequence

The presets of the [wave sequence synth](../synths/wavesequence.md): a sequence of waves in time with the tempo. They are made for 100 to 130 bpm, and every note starts the sequence again. `go run ./cmd/examples/wavepresets` plays them (`-kind`, `-only` and `-list` pick).

The first group is what only a wave sequencer does (figures, words, morphs, two sequences of different lengths, gates, ratchets); the second is everyday sounds with a sequence inside, the timbre moves while the note sounds: in a groove, in a little arpeggio, in a gate, or in a slow morph.

## Figures

| Name | Sound |
|---|---|
| brokenMusicBox | A music box with holes in it: double-bent glass and FM waves on a pattern of notes and rests |
| chimeFigure | Chimes of different lengths: bell, ring and FM saw waves, long steps and short steps |
| contourFigure | A figure on top of which the step number climbs an octave, bell and modulo waves: the contour is the matrix's |
| downPour | The reverse: ten steps that fall two octaves, ring FM and resonant waves, as fast as rain, and hold the bottom |
| fifthsFigure | Fifths and an octave in six steps, pulse and saw waves, three detuned oscillators and a short filter pluck |
| foldLadder | A flourish at every note: a ladder of eight steps up in whole tones that holds the top, folded waves alternating |
| glassFigure | A glass figure in one key: eight steps up and down a major seventh, double-bent glass and ring waves alternating, each plucked again by the filter |
| glassLattice | Eight steps against five on two vector morph tables, a lane of motion on each sequence moving the filter and the level of the other |
| icarusBellFigure | A pentatonic figure on two bell tables of the assets: every note is struck on a brighter frame, which the third envelope lets fall back |
| pulsingMotion | Six steps whose motion lane pulses the filter and the detune |
| ringCascade | Six notes of ring modulated bell that go up and back down (ping pong), the filter plucking each and opening a little over the run |
| sparkleFigure | High glitter at twice the speed: stretched and comb waves up in a stack of fifths |
| stairwellFigure | A minor seventh figure through a table of harmonics, the motion lane opening the filter on its own pattern |
| stringFigure | A plucked string figure on the minor pentatonic: every step another string of the string table |
| tripletFigure | A figure in triplets: nine steps of four thirds of a sixteenth, resonant and pulse waves |
| wanderFigure | A figure that is another one every note: the random value takes the table and the pitch another way |

## Vowels and words

| Name | Sound |
|---|---|
| choirWordLoop | A choir that sings a word: a, e, o, u, i, e, four sixteenths a vowel, with five unison voices |
| syllableSweep | One sweep through all the vowels at every note, from a to u, held at the end |

## Morphs and stairs

| Name | Sound |
|---|---|
| bellSlowMorph | A mallet that morphs through the frames of the stacked FM table in six slow steps, a fade of a whole step |
| bitDustStairs | Crushed, stepped and random waves in nine steps at one and a half times the speed: dust |
| colorWheel | A pad that is a different colour at every step: random spectra, nine steps against five, the motion lanes moving the filter and the position |
| combDescend | A comb that closes, step by step, and holds the end |
| foldStairs | Folded waves in six steps of two sixteenths, the step number opening the filter |
| lowAndHighMorph | A low morph of four slow steps under a high figure of bells |
| registrationStairs | An organ whose drawbars are changed in steps, up and back |
| tideStairs | A filter sweep that goes up and back through eight positions (ping pong), the filter following the steps |
| wireStairs | Ten steps through harmonics and odd and even waves: a wire that is plucked in different places |

## Polymeter and phasing

| Name | Sound |
|---|---|
| clockworkBells | Two sequences of 3 and 2 steps, resonant waves against ring FM, that go like gears |
| driftingVowels | Vowels of three steps against vowels of four an octave up, slowly drifting past each other |
| fiveSevenBells | A sequence of five mallet notes against one of seven ring FM ones: they meet again after thirty five steps |
| phasingBass | A low figure on a pulse bass, the second 1.25% faster: a bass that shifts under itself |
| phasingBells | Bars in a pentatonic figure, played twice, the second 1% faster: the bells drift apart and come together |
| phasingFigure | The same figure twice, the second 1.25% faster: it phases like a Reich piece |
| phasingGlass | A figure of glass tones, the second 3% faster: it phases quickly |
| phasingMallet | Mallet strings phasing the other way (the second a little slower) |
| phasingMarimba | A marimba figure that phases the other way (the second a little slower), as in a Reich piece |
| phasingPad | A slow chord figure on a pipe and a chorus saw, twice, the second 2% faster, so the pad moves against itself |
| phasingPipes | The same figure on both sequences, the second a little faster with its speed wobbling slowly: a pipe and a string that drift apart |
| threeAgainstFour | A saw figure of three steps against a bell figure of four: the meter is twelve |
| threeAgainstTwoPulse | Pulse waves in three against two: the second sequence runs at one and a half times the speed |
| weaveStrings | Three steps against four, a string against a bell, a lane of motion on each: the weave closes every thirty-six sixteenths |

## Chops and gates

| Name | Sound |
|---|---|
| echoOfWaves | An echo of six repeats, each softer and each a different wave and a higher pitch |
| offbeatChop | Stabs on the offbeats on a saturated wave: the rests are the groove |
| stutterGlassChop | Double-bent glass and ring waves in stuttering sixteenths, with holes |
| tresilloChop | A 3+3+2 chop in pulse, pwm and sync waves, with an octave in the middle |

## Ratchets and bounces

| Name | Sound |
|---|---|
| bouncingBall | A string that bounces: every strike is shorter and lower than the one before, and then it stops |
| ratchetRise | A ratchet: steps from four sixteenths to a quarter of one, the pitch climbing, and the filter opening |
| slowingClock | The other way: ticks of stacked FM and FM that get slower and lower |

## Nature: stars, clouds, water, rain, wind, thunder, birds

| Name | Sound |
|---|---|
| birdsong | Tweets: short chirps up and down, with rests, and another bird, higher and slower, answering |
| brook | A stream: a wah that burbles, and a thin string of notes an octave up that glints over it |
| distantThunder | Thunder far off: a rumble two octaves down that swells, rolls and dies away |
| driftingClouds | Soft, wide and slow: two sequences of four and three steps, always crossfading, the filter breathing |
| gentleRain | Rain: small soft taps, high, never the same twice |
| nightCrickets | Crickets: pulses of a high pure tone in threes with a gap, two choirs a little out of step |
| shootingStar | A chirp that goes up through its table, once, and is gone |
| starfield | Twinkles high up: bars that ring and fade at pitches and moments that don't repeat (two sequences of 13 and 7 steps) |
| waterDrops | Drops: short rising chirps at high pitches, irregular, with a deeper plop now and then |
| windInTrees | Wind: a soft, tilted noise going up and back, a wah under it, the filter moving slowly |

## Basses

| Name | Sound |
|---|---|
| arpBass | A bass note that is a little arpeggio, 0, 12, 7, 12 in eighths, on a string plucked at a point, held |
| dawnSub | A sub bass on a soft additive table: every note opens on a brighter place of the table and the filter, and closes |
| eighthPulseBass | A pulse bass in eighths: the rests and the waves are the groove, RC envelopes |
| foldSweepBass | A bass on the OPFoldFMFB table: the wave starts folded and closes in a quarter of a second, on every note (the third envelope); velocity and the step number open it |
| growlBass | A bass whose timbre has a rhythm: eight sixteenths, plain to rough, crossfaded, on RC envelopes |
| octaveSubBass | A sub in eighths that hops an octave and a fifth on the sine to square table, the wave a little brighter on the hops |
| reeseDriftBass | A reese that swells every beat, with a chorus saw second sequence that slowly changes its wave |
| squareHopBass | A hollow clarinet bass that hops: down a fourth, up an octave, in eighths |
| vowelWobbleBass | A wobble bass whose wobble is a formant moving through vowels, in triplets |

## Pads

| Name | Sound |
|---|---|
| breathingMotionPad | A pipe organ pad that breathes: the motion lane opens and closes the filter and the detune in steps |
| choirStepPad | A choir pad that moves through the vowels, four beats to a vowel |
| driftingStringPad | A string pad on the bow point table: its wave moves in steps, a chorus saw second sequence against it |
| gateChordPad | A pad of stacked octaves chopped into sixteenths by the levels of its steps: no LFO or envelope does the gate |
| glassStepPad | A glass pad that walks the frames of the bent glass table up and back, a mallet second sequence an octave up under it |
| harmBloomPad | A pad that blooms: the position opens through each note (the third envelope, 2.5 seconds), the filter with it |
| stringBloom | A pad of string frames that bloom through each note (the third envelope), a pipe figure on the second sequence opening the filter at its high notes |
| sweepPad | A pad whose wave is a wah that sweeps up and back through eight places, half a bar a step |
| vsMorphPad | A pad of two sequences of six and five steps, the lane of motion of the second moving the position and the filter |

## Leads

| Name | Sound |
|---|---|
| growlLead | A lead on a soft fold whose timbre goes to and fro in eighths |
| oohAahLead | A lead that opens from ooh to aah in the first beat of the note |
| pingPongLead | A lead that sweeps up and back through five places of the bent phase distortion table, crossfaded |
| pipeBreathLead | A lead on pipe and string tables where every note is a breath: the position opens and settles, a light vibrato behind it |
| pulsePhaseLead | A lead on a pulse table of the assets, each note biting for a moment (the third envelope) and settling, a vibrato, the step number moving the place in the table |
| syncSweepLead | A sync lead that sweeps once at every note |

## Keys

| Name | Sound |
|---|---|
| clavStepKeys | A thin clavinet (no fundamental) that chops itself: eight sixteenths, the levels a funk pattern, staccato |
| tableTurnsKeys | Sustained keys whose wave goes from the golden ratio table to an FM piano and back, a beat each |
| terraKeys | Keys that play a gated figure on two Terra tables, each hit struck on a brighter frame and closing within a quarter of a second |
| tineEPianoKeys | An electric piano of a tine and an FM piano wave that breathe in eighths while the note dies away slowly |

## Plucked

| Name | Sound |
|---|---|
| harpPluckSeq | A harp arpeggio inside one note: 0, 7, 12, 16, 12, 7, plucked again by the filter, bright |
| stutterPluck | A marimba that stutters 3 + 3 + 2 and rests, in one note, short |
| terraBendPluck | A pluck that starts on a bright frame of the Terra Bend table and settles to its soft end (a negative third envelope), the filter closing with it |

## Strings

| Name | Sound |
|---|---|
| bowedStringsBody | A bowed note whose self feedback body breathes between two places of the table |

## Brass

| Name | Sound |
|---|---|
| biteBrassSwell | A brass note whose saturated wave swells and relaxes a beat at a time while the filter opens |

## Bells

| Name | Sound |
|---|---|
| bellGarden | Bells that ring through each other at moments that do not repeat (13 steps against 7), each struck on a brighter frame |
| celestaBells | A celesta: four hits an octave up, soft and loud in turn |
| churchBell | A church bell: low, three bells a little apart in pitch that beat, a ring of nine seconds |
| echoBellKeys | A metal bar that comes back: an octave up, a fifth, an octave, each softer, then silence |
| gamelanPair | Two sets of bars that interlock: three steps against five, the second an octave up |
| musicBoxBell | A music box: eight plucked bell tones, a figure that goes round |
| tubularBells | A long tube: the strike, then a ring that opens and settles over six beats |
| windChimes | Wind chimes: tubes that sound when they happen to, high, pentatonic, two sequences of 13 and 7 steps |

## Gongs

| Name | Sound |
|---|---|
| metalPlate | A struck metal plate on a Buchla 259 table that darkens as it rings, with a few quiet echoes of a random spectrum |
| templeGong | A gong that swells after the strike: the bar's partials come in over eight beats |

## Mallets

| Name | Sound |
|---|---|
| steelPan | A steel pan: a figure of notes on a bar that rings, 0, 7, 12, 7, 0, -5 |

## Organ

| Name | Sound |
|---|---|
| rotaryOrganStep | An organ whose registration turns round in eighths, like a rotary speaker |
