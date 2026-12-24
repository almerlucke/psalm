# vocal

## Solo voices

| Name | Function | Sound |
|---|---|---|
| bassAh | BassAh | One bass singing "a", a natural vibrato late in coming |
| bassOo | BassOo | One bass humming a closed "u", dark and close |
| tenorOh | TenorOh | One tenor on a round "o", an LF source |
| tenorEe | TenorEe | One tenor on a bright "i", pressed |
| altoAh | AltoAh | One alto on "a", warm, with the singer's formant |
| altoEh | AltoEh | One alto on an open "e", a little breath |
| sopranoAh | SopranoAh | One soprano on "a", the first formant following the pitch up: the open head voice |
| sopranoEe | SopranoEe | One soprano on a thin, high "i" |
| childOo | ChildOo | Child singing "u": small, pure, almost without edge |
| childAh | ChildAh | Child shouting "a": bright, open, the voice a little pressed |

## Choirs

| Name | Function | Sound |
|---|---|---|
| bassChoir | BassChoir | Six basses on "o", slow in and slow out |
| tenorChoir | TenorChoir | Five tenors on "e" with an LF source, forward and wide |
| altoChoir | AltoChoir | Eight altos on "e": a thick middle voice |
| sopranoChoir | SopranoChoir | Ten sopranos on "i" with the singer's formant: a high, silvery section |
| childrenChoir | ChildrenChoir | Twelve children on "u", pure and a little out of tune |
| gospelChoir | GospelChoir | Six voices wide open on "a", bright and loud, a fast shouting vibrato |

## Humming and whisper

| Name | Function | Sound |
|---|---|---|
| humming | Humming | One voice with the lips closed: the nose open, an "m" with a pitch |
| hummingChoir | HummingChoir | Eight voices humming together, close and warm |
| whisperSoft | WhisperSoft | Quiet whisper of an "a": air and no pitch |
| whisperBreath | WhisperBreath | Half whispered "o": the voice under a sigh of air |

## Words and syllables

| Name | Function | Sound |
|---|---|---|
| chantMantra | ChantMantra | Sings "mo ma ni pa me u" one syllable a note, low and even |
| kyrie | Kyrie | Sings "ki ri e e le i so ne" slowly, a tenor on the beat |
| spokenWords | SpokenWords | Talks "ne lo wa ta ma ni": an alto speaking on the beat, no vibrato, no song |
| syllableStab | SyllableStab | Short "ta" stabbed on the note: a tenor, a hard attack, gone at once |
| consonantStab | ConsonantStab | Choir spitting "ke po": hard stops before an "o", short |
| liquidLa | LiquidLa | Sings "la le li lo lu ra re": liquids and glides moving into their vowels, one a note |

## Trained and pop voices

| Name | Function | Sound |
|---|---|---|
| operaTenor | OperaTenor | Trained tenor: the singer's formant, a wide natural vibrato, a full LF source |
| operaSoprano | OperaSoprano | Trained soprano whose first formant follows the note: an open, ringing "a" with a natural vibrato |
| operaBass | OperaBass | Trained bass, "o" ringing in the singer's formant, a slow wide vibrato |
| popBreathy | PopBreathy | Close, intimate pop voice: an LF source with a high Rd and a lot of air |
| popBright | PopBright | Forward, pressed pop voice, an LF source at a low Rd |

## Drones and pads

| Name | Function | Sound |
|---|---|---|
| monkDrone | MonkDrone | Four monks on a closed "o", a pitch held still for a long time |
| throatLow | ThroatLow | Giant's throat: the formants shifted far down, a rough, pressed source |
| overtoneSweep | OvertoneSweep | Low voice whose vowel sweeps slowly up and down: the overtones whistle out of the drone |
| padWarm | PadWarm | Ten voices on "o" opening slowly to "a": a warm, wide pad |
| padDark | PadDark | Dark pad of low "u" voices, slow |
| padAir | PadAir | Pad of breath: a whisper of "e" voices, wide, with a faint tone under it |

## Diphthongs and matrix

| Name | Function | Sound |
|---|---|---|
| diphthongAi | DiphthongAi | Glides each note from "a" to "i", slowly: a long, open "ai" |
| diphthongOu | DiphthongOu | Glides each note from "o" to "u", a choir closing its mouth |
| wheelVowel | WheelVowel | Sings an "a" whose vowel the mod wheel moves toward "u" through the vowels between |
| wheelWhisper | WheelWhisper | Sung "e" the mod wheel turns into a whisper |

## Matrix

Presets that lean on the modulation matrix (three or more slots from three or more sources each). The vocal voice feeds the velocity, the key, the mod wheel, a random value per note, the envelope of the note, LFO1 (the vibrato's sine, at its rate) and LFO2 (a sine at 2 Hz). The two with a unipolar LFO only move a setting one way from where it is set.

| Name | Function | Sound |
|---|---|---|
| vowelBloom | VowelBloom | Slow choir pad on a closed "u" (two basses, a trained voice) that opens towards "i" and "o" as it swells; velocity brightens, the wheel widens the vibrato, high notes lose air |
| driftingChoir | DriftingChoir | Twelve-voice drone that every note scatters differently: random tuning, vowel and width per note, a 2 Hz sway of the vowel, the wheel spreads and detunes them |
| breathingVowel | BreathingVowel | Solo "o" that breathes on a 0.35 Hz cycle: a unipolar LFO only turns the vowel towards "u" and only adds air |
| gaspTremolo | GaspTremolo | Choir "a" that gasps at 2 Hz: a unipolar LFO only dips the level and lets a whisper in at each dip; the wheel turns the vowel |
| expressiveLead | ExpressiveLead | Soprano lead played by hand: velocity moves the vowel and brightness, the wheel brings in a wide vibrato and opens a low pass, the key tilts the filter |
| formantPluck | FormantPluck | Short "i"-ish pluck: the filter envelope opens the cutoff and the vowel, the pitch slides up from a semitone flat, a random vowel per note |
| cabledMorph | CabledMorph | Held choir played by four cabled values: the vowel, a whisper, air and the width |
| growlBass | GrowlBass | Low pressed voice through a ladder filter: a 3 Hz LFO wobbles the cutoff and vowel, the wheel adds a whisper rasp and drops the pitch |
