# organ

## Soul, jazz and gospel

| Name | Function | Sound |
|---|---|---|
| jimmySmith | JimmySmith | 884002000 with a long third harmonic percussion, a little drive and the Leslie turning up to the chorale: the soul jazz trio organ |
| funkyStab | FunkyStab | 8', 4' and 2 2/3' with the fast second percussion and a lot of click, dry: a clipped, clavinet like chop |
| gospelFast | GospelFast | 888800000 with the deep chorus into a Leslie at tremolo: the church band at full gallop |
| gospelSlow | GospelSlow | 886000000 on the light chorus and the Leslie at its chorale: a sweet, round shout |
| bluesGrit | BluesGrit | 868000000 with a bit of drive, the light chorus and a slow Leslie: a smoky club organ |
| ballpark | Ballpark | 838380000 with the fast second percussion and the tremolo Leslie: the stadium organ |

## Rock and overdrive

| Name | Function | Sound |
|---|---|---|
| rockOverdrive | RockOverdrive | 838808000 into a preamp driven hard and bright, the Leslie at tremolo, all the click |

## Solo, flute and reed voices

| Name | Function | Sound |
|---|---|---|
| brightSolo | BrightSolo | High drawbars of a lead line, 008888000 with the second percussion and a bright preamp |
| softFlute | SoftFlute | 8', 4' and 2' very softly, 004840000, with the vibrato of a flute stop |
| nasalReed | NasalReed | 008060606: the odd mixtures over the 8', a hollow, oboe like reed |
| pipeFlute | PipeFlute | Single 4', through a low pass: a hollow wooden pipe |
| glassOrgan | GlassOrgan | Only the highest drawbars, 000008806: a glassy, whistling organ |
| stringOrgan | StringOrgan | Keen high drawbars of an organ string stop, 003003868, with the chorus |

## Church, theatre and pads

| Name | Function | Sound |
|---|---|---|
| softPad | SoftPad | Slow pad, 808000000, in a chorale Leslie |
| theatreTibia | TheatreTibia | Heavy 8' tibia with the 16' and a deep slow vibrato: the cinema organ |
| churchPlenum | ChurchPlenum | Whole chorus of a church organ, the 8' and 4' strong, the mixtures filling in, dry |
| principalChoir | PrincipalChoir | Principals, 004865432: the 4' leading with no 16' under it |
| diapason | Diapason | Foundation of a church organ, 006866420: round, full and without the 16' |
| cathedral | Cathedral | Low, dark registration, 863000600, a long way off: the highs rolled away |
| mellowFull | MellowFull | Every drawbar out, through a low pass: all the weight and none of the edge |

## Scanner and Leslie variants

| Name | Function | Sound |
|---|---|---|
| chorusV1 | ChorusV1 | 338600000 with the lightest vibrato, V1, and no Leslie: the plain scanner |
| warmChorus | WarmChorus | 848000000 on the middle chorus, C2, straight into the amp |
| deepVibrato | DeepVibrato | 008060000 on the deepest vibrato, V3 doubled, without the dry sound |
| leslieStopped | LeslieStopped | 884400000 with the rotors parked: the cabinet's tone with no movement |
| leslieFast | LeslieFast | 888800000 with the rotors at tremolo, the microphones far apart |

## Bass and character

| Name | Function | Sound |
|---|---|---|
| subBass | SubBass | 16' and the 5 1/3' alone, 870000000, dry and with plenty of click |
| carnival | Carnival | Fairground organ, 008806000 on the fast vibrato at 8 Hz, a little bright |
| horror | Horror | Drooping 808000600 with the scanner at 3 Hz, deep: a haunted house organ |

## Matrix and filter

| Name | Function | Sound |
|---|---|---|
| wheelLeslie | WheelLeslie | 888800000 in the Leslie: the mod wheel speeds the rotors from the chorale up to the tremolo |
| wheelDrive | WheelDrive | 808800000 clean until the mod wheel pushes the preamp into saturation |
| wahOrgan | WahOrgan | Sweeps a resonant low pass over 888600000 with a slow LFO: a wah organ |
| swellFilter | SwellFilter | Opens a low pass over 888888888 with the first key of a phrase, like a swell pedal |

## Matrix

Presets that lean on the modulation matrix (three or more slots from different sources: velocity, key, wheel, random value per note, the amplitude and filter envelopes, the two LFOs, cabled values). The two LFOs of the matrix are sines: LFO 1 runs at the speed of the scanner (`vibratoHz`), LFO 2 at `lfo2Rate`.

| Name | Function | Sound |
|---|---|---|
| dippingTremolo | DippingTremolo | 888888000 whose level rests at full and LFO 2 (unipolar) only dips it: a tremolo that never swells above; velocity clicks, the wheel brings in the scanner |
| openingWah | OpeningWah | 886400000 through a dark resonant low pass that LFO 1 (unipolar) only opens, a slow wah; the wheel adds resonance, velocity and key open it |
| touchLead | TouchLead | Bright 008888400 lead: the harder the key, the more drive and click; the higher the key, the brighter; the wheel brings in vibrato |
| driftChoir | DriftChoir | Wide 806040302 choir where every note has its own pitch and click; LFO 2 breathes the leakage, the wheel speeds the rotors |
| punchPerc | PunchPerc | 888000000 with fast third percussion that velocity decides, the amplitude drives the preamp, the key sharpens the click |
| pedalSwell | PedalSwell | 888880008 under a slow low pass swell: the filter envelope also brightens the tone and brings in the Leslie; the wheel is the pedal by hand |
| keyGrowl | KeyGrowl | 16' and 8' bass that growls on low keys (key to drive), opens up the keyboard, with an LFO 2 wobble on the cutoff |
| cabledRotor | CabledRotor | 888800000 in the Leslie with Ext 1 to 3 cabled to the Leslie speed, the drive and the vibrato depth, ready to be patched |
