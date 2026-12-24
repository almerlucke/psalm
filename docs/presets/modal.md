# modal

## Marimba and xylophone

| Name | Function | Sound |
|---|---|---|
| softMarimba | SoftMarimba | Marimba played with soft yarn mallets, heavy and slow: round, almost without attack |
| hardMarimba | HardMarimba | Marimba struck with hard rubber, near the end of the bar: clacking, bright, short |
| marimbaEdge | MarimbaEdge | Marimba struck almost at its end, where the fundamental hardly sounds: thin and woody |
| xyloWarm | XyloWarm | Rosewood xylophone with medium mallets, a little undercut: mellow, a short ring |
| toyXylophone | ToyXylophone | Child's xylophone: hard, thin, clicking |

## Vibraphone

| Name | Function | Sound |
|---|---|---|
| bowedVibraphone | BowedVibraphone | Vibraphone bar drawn with a bow: the note swells in and rings as long as it is held |
| vibeMotorFast | VibeMotorFast | Vibraphone with the motor at full speed, a deep fast tremolo |
| vibeDamped | VibeDamped | Vibraphone with the pedal down hard, hard mallets: a short, dry, bright note |
| vibeBell | VibeBell | Vibraphone struck like a bell: long modes in a stretched stack, the tremolo slow |
| wheelVibe | WheelVibe | Vibraphone whose motor the mod wheel turns on: the wheel brings in the tremolo and hardens the mallet |

## Mallet-bell hybrids and tines

| Name | Function | Sound |
|---|---|---|
| bellMarimba | BellMarimba | Mallet bell hybrid: the marimba bar's 1 : 4 : 10 with the partials of a bar bell above, struck with a medium mallet |
| musicBox | MusicBox | Comb of steel tines plucked by a pin: high, thin, ringing for a few seconds |
| kalimbaSoft | KalimbaSoft | Thumb piano played with the pad of the thumb, near the base of the tine: dull and woody |

## Bells and chimes

| Name | Function | Sound |
|---|---|---|
| handbellSoft | HandbellSoft | Handbell with a soft clapper |
| handbellChoir | HandbellChoir | Handbells with the pairs split wide, ringing together: a shimmering, beating chime |
| templeBell | TempleBell | Big bronze bell struck by a log: a very long hum under the strike, the pairs beating slowly |
| carillon | Carillon | Small bells of a tower: the church bell tuned high, hard and quick to die |
| tubularSoft | TubularSoft | Chimes struck with a leather hammer: the strike tone mellow, ringing and ringing |
| doorChime | DoorChime | Short tube chime: hard struck, a quick two second ring |
| keyedBell | KeyedBell | Tubular bell whose ring is shorter the higher the note, the key moving where it is struck |

## Gamelan

| Name | Function | Sound |
|---|---|---|
| gamelanSaron | GamelanSaron | Bronze bar with a hard beater, the pairs tuned to beat: bright and shimmering |
| gamelanGender | GamelanGender | Gender: thin keys over resonators, a soft disc beater, a low, humming bloom |

## Gongs

| Name | Function | Sound |
|---|---|---|
| gongAgeng | GongAgeng | Great gong ageng: huge, low, a soft beater and a long bloom |
| tamTam | TamTam | Orchestral tam-tam hit hard: it roars up from the low modes into a wash |
| gongSoft | GongSoft | Small gong tapped with a soft mallet: a low gong note and little else |
| bowedGong | BowedGong | Gong drawn with a bow on its edge: a slow swell of metal |

## Bowls, glass and bottles

| Name | Function | Sound |
|---|---|---|
| tunedBowlHigh | TunedBowlHigh | Small brass bowl struck sharply on the rim: clear and high, ringing a long time |
| tunedBowlDeep | TunedBowlDeep | Big bowl hit with a padded striker on its side: low, warm, slowly beating |
| bowedBowl | BowedBowl | Singing bowl sounded by rubbing the rim: it swells and sings as long as it is held |
| wobbleBowl | WobbleBowl | Singing bowl whose pitch the slow LFO sways, a few cents: a bowl on a rocking boat |
| glassHarmonica | GlassHarmonica | Wet glass bowls rubbed with a finger: pure, high, floating |
| bottleBow | BottleBow | Bottle sounded by a bow on the glass: the resonance of the body swells and trembles |
| bottleTap | BottleTap | Bottle tapped with a knuckle, soft: a dull, hollow plonk |

## Steel pans

| Name | Function | Sound |
|---|---|---|
| steelPanSoft | SteelPanSoft | Steel pan played with rubber-tipped sticks, rolling in a slow shimmer |
| steelPanBright | SteelPanBright | Steel pan hit hard near the rim of the note: bright and short |

## Metallic percussion and cymbals

| Name | Function | Sound |
|---|---|---|
| triangle | Triangle | Steel triangle, bright and inharmonic, shimmering at the top |
| anvil | Anvil | Steel plate hit with a hammer: a hard, ringing clang |
| crashCymbal | CrashCymbal | Crash: struck hard, the wash blooming and fading over four seconds |
| rideCymbal | RideCymbal | Ride struck on the bow with a stick: a ping over a soft, steady wash |
| hihatClosed | HihatClosed | Pair of cymbals pressed together: a tick, a breath of hiss |
| hihatOpen | HihatOpen | Same pair loose: a sizzle that rings a second |
| brushedCymbal | BrushedCymbal | Cymbal swept with a brush: a burst of noise into the modes, a soft swish |
| thunderSheet | ThunderSheet | Sheet of steel shaken: a burst of noise into a plate, rumbling |

## Wood

| Name | Function | Sound |
|---|---|---|
| claves | Claves | Are two sticks of hardwood knocked together: a bright, dry tock |
| slitDrum | SlitDrum | Hollow log struck with a padded stick: a deep, round knock |

## Matrix

These lean on the modulation matrix (four slots or more from three or more sources: velocity, key, the wheel, a random value a note, the amplitude and filter envelopes, the LFOs, cabled values). Two take an LFO as a unipolar source (it only moves a setting one way from where it is set). Every one is checked to sound different with the matrix removed. Play `mxBowlDrone` and `mxGlassSwell` held; `mxCabledVibes` takes values on InExt1 and InExt2.

| Name | Function | Sound |
|---|---|---|
| mxGlassSwell | GlassSwellPreset | Bowed glass pad: a slow unipolar LFO only opens the low pass, a second one only dips the level, the wheel presses the bow, velocity brightens |
| mxBowlDrone | BowlDronePreset | Bowed singing bowl that never holds still: LFOs sway its pitch and the resonance, the wheel brings in a tremolo, velocity widens the beat |
| mxRainMarimba | RainMarimbaPreset | Marimba of droplets: every note starts a little sharp and settles, velocity hardens the mallet, high notes ring short, the wheel adds tremolo |
| mxBellBloom | BellBloomPreset | Tubular bell whose partials stretch with the wheel, velocity hardens and roughens the strike, every note beats a little differently |
| mxWahKalimba | WahKalimbaPreset | Thumb piano through a resonant ladder: the ring closes the filter like a wah, the wheel and velocity open it |
| mxWobblePan | WobblePanPreset | Steel pan on a rocking boat: a fast LFO swings the pitch, a slow one the tremolo, velocity hardens the sticks |
| mxGongBreath | GongBreathPreset | Gong through a low pass a slow unipolar LFO only opens: it breathes, the wheel lengthens the ring, velocity moves the strike |
| mxCabledVibes | CabledVibesPreset | Bright short vibraphone that two cabled values play (mallet hardness and where it is struck), velocity deepens the tremolo, an LFO shivers the level |
