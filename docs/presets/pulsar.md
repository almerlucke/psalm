# pulsar

## Formant pads

| Name | Function | Sound |
|---|---|---|
| ahPad | AhPadPreset | Broad "ah" pad: two open formants, a slow drift of the vowel and a wide spread |
| oohPad | OohPadPreset | Closed, dark "ooh": a low formant with a faint second one, hardly any movement |
| eerieChoir | EerieChoirPreset | Thin "ee" choir with a little breath: a very low first formant under a high second one, and a slow wandering of both |
| shimmerPad | ShimmerPadPreset | Glassy pad: narrow Gaussian pulses in the highs, the second formant swayed by the second LFO of the matrix so it glitters |
| darkPad | DarkPadPreset | Brooding pad: low formants through a ladder filter that opens slowly at every note |

## Vowel leads

| Name | Function | Sound |
|---|---|---|
| aeLead | AeLeadPreset | Lead that sings "a-e-a": the formants swing slowly between the vowels |
| wahLead | WahLeadPreset | Lead played with the mod wheel and the touch: the wheel opens the formant, a hard note opens it more, the saw pulses give the wah something to bite into |
| talkLead | TalkLeadPreset | Talking synth: a fast swing of the formants, a vowel every few hundred milliseconds, the pitch gliding between the notes |
| sawVowel | SawVowelPreset | Vowel lead from saw pulsarets: all the harmonics inside the formant, a low pass keeping the top down, a random touch of formant at every note |

## Granular clouds (low notes)

| Name | Function | Sound |
|---|---|---|
| grainCloud | GrainCloudPreset | Cloud of grains for notes around 40 Hz: soft Gaussian pulses, half of them left out, the period jittering, every grain in its own place; the formant drifts |
| shimmerDust | ShimmerDustPreset | Fine dust for notes around 60 Hz: tiny high grains in two bands, sparse and wide |
| lowCloud | LowCloudPreset | Rumbling cloud for notes around 25 Hz: long soft grains in the lows that overlap and drift in and out |
| scatterBells | ScatterBellsPreset | Bells thrown about for notes around 20 Hz: sparse struck pulses in the highs, each at a place and a pitch of its own, the formant wandering |
| swarmCloud | SwarmCloudPreset | Swarm for notes around 80 Hz: buzzing mid grains, the pulse rate swaying by whole semitones so the swarm swells and thins |

## Rhythmic bursts (low notes, chopLead is a note)

| Name | Function | Sound |
|---|---|---|
| stutterTick | StutterTickPreset | Stuttering hi-hat for notes around 12 Hz: three ticks and two rests, over and over |
| gallop | GallopPreset | Low gallop for notes around 10 Hz: three dull thuds and a rest |
| clavePulse | ClavePulsePreset | Clave pattern for notes around 8 Hz: two woody knocks and three rests, a five-step feel |
| machineGun | MachineGunPreset | Burst of fire for notes around 18 Hz: four hits with a falling, snapping formant, four rests |
| chopLead | ChopLeadPreset | Pitched lead gated by its own bursts: six pulses on, two off, so the tone flutters at a quarter of the pitch |

## Crackle, rain and insect textures

| Name | Function | Sound |
|---|---|---|
| fireCrackle | FireCracklePreset | Fire for notes around 45 Hz: most pulses gone, the rest in bright pops |
| crickets | CricketsPreset | Crickets for notes around 40 Hz: short chirps of three pulses in a high band with a rest between, the chirp rate wavering |
| cicadas | CicadasPreset | Tree full of cicadas for a note: a bright buzz pulsing in and out, the level swaying with the second LFO of the matrix |
| drizzle | DrizzlePreset | Light rain for notes around 15 Hz: soft drops, half missing, the pitch of every drop a little different |
| geigerTicks | GeigerTicksPreset | Counter for notes around 30 Hz: very short clicks, nine in ten gone |

## Tonal plucks

| Name | Function | Sound |
|---|---|---|
| pluckPulsar | PluckPulsarPreset | Tonal pluck: a struck pulse whose formant falls fast from high, like a string losing its brightness |
| harpPulsar | HarpPulsarPreset | Harp: narrow Gaussian pulses with a second formant an octave and a half up, ringing long and the notes spread over the stereo field |
| kalimba | KalimbaPreset | Thumb piano: soft triangle pulsarets, a woody tine with a short ring |

## Basses

| Name | Function | Sound |
|---|---|---|
| squareBass | SquareBassPreset | Hollow square bass: odd harmonics inside a formant that follows the pitch, a low pass that snaps |
| reeseBass | ReeseBassPreset | Thick, moving bass: a saw in a formant a little slow of the pitch, the vibrato wide and slow so the harmonics beat |
| acidPulsar | AcidPulsarPreset | Acid line: saw pulses through a resonant ladder snapping shut at every note, the notes sliding into each other |

## Drones

| Name | Function | Sound |
|---|---|---|
| deepDrone | DeepDronePreset | Drone in the cellar: a formant far under the pitch, the notes spread, a very slow swell of the formant |
| beatingDrone | BeatingDronePreset | Drone of two formants a hair apart, which beat against each other slowly; the vibrato is slow and shallow |
| ghostDrone | GhostDronePreset | Hollow drone with the breath of a ghost: some pulses gone, a band pass that sweeps slowly by itself |

## Noise sweeps

| Name | Function | Sound |
|---|---|---|
| noiseSweep | NoiseSweepPreset | Riser: a pulse train torn to noise by a full jitter, the formant climbing four octaves over three seconds |
| windGust | WindGustPreset | Wind: noisy pulses through a resonant band pass, the formant and the pass swaying about in slow, unrelated cycles |

## Buzzing leads

| Name | Function | Sound |
|---|---|---|
| hornet | HornetPreset | Buzzing lead: rectangular pulses in a bright formant that follows the notes, a quick vibrato like wings |
| sawLead | SawLeadPreset | Classic saw lead out of pulses: all the harmonics, a formant opening at the start, a touch of slide |
| zapLead | ZapLeadPreset | Lead with a zap in it: tapered pulses and a formant swung fast and wide by its LFO, pitch and wheel sending it further |

## Matrix and RC envelopes

| Name | Function | Sound |
|---|---|---|
| rcGlassPluck | RCGlassPluckPreset | Glassy pluck on RC envelopes: the formant and the amplitude fall fast and linger; the velocity lifts the formant, the key narrows the duty up the keyboard, the formant envelope blends in the triangle pulsaret at the strike and a random touch moves the second formant |
| rcPulseStab | RCPulseStabPreset | Chord stab: tapered saw-blend pulses through a ladder that snaps shut on an RC curve; the velocity and the wheel open the cutoff, the key lifts the formant and a random hair of jitter roughens every note |
| rcPulseKick | RCPulseKickPreset | Kick: a sine formant under the pitch with an RC dive, the formant envelope pushing the pitch down from an octave up; the velocity lifts the formant, the wheel adds grit and a random touch makes every hit its own |
| elasticPulseBass | ElasticPulseBassPreset | Rubbery bass: the formant envelope pushes the duty so the note starts full and thins out as it falls, the velocity opens the ladder, the wheel blends in the square pulsaret, the key closes the resonance up the keyboard |
| cabledVowel | CabledVowelPreset | Sung vowel played from outside: Ext 1 moves the first formant, Ext 2 the second, Ext 3 blends in the saw pulsaret, the second LFO adds a gentle vibrato |
| wheelGrowl | WheelGrowlPreset | Lead that growls under the wheel: jitter and the saw pulsaret come in with it, the velocity lifts the formant, a random pitch detunes every note and the second LFO sways the second formant |
| unipolarVowelSwell | UnipolarVowelSwellPreset | Pad whose vowel only opens: the second LFO lifts the first formant from where it rests and never below; the wheel brings in the triangle pulsaret, the velocity widens the duty, the key lifts the second formant |
| unipolarCrumble | UnipolarCrumblePreset | Held tone that crumbles: the formant LFO only takes pulses away (masking up to 70%), never below a clean train; the wheel speeds it up, the velocity brightens the formant, a random pitch detunes every note |
