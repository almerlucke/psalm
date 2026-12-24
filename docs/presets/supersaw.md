# supersaw

## Pads and strings

| Name | Function | Sound |
|---|---|---|
| stringMachine | StringMachine | Ensemble strings: a narrow supersaw through the three delay chorus, a slow swell |
| choirWash | ChoirWash | Vast, hazy wash: the cutoff low and slow, the ensemble wide and slow, the lows cut at 350 Hz |
| epicPad | EpicPad | Sixteen saws wide open, the wheel spreading them further and the velocity opening the filter |
| darkSwarm | DarkSwarm | Low, heavy swarm: a sub under a dark filter that opens and closes with a very slow LFO |
| shimmerPad | ShimmerPad | High, glittering pad: the lows cut at 900 Hz, an ensemble that breathes with LFO 2 |
| gatedPad | GatedPad | Trance gate: a pad chopped into eighth notes by the level, in time with the tempo |
| pumpPad | PumpPad | Sidechained pad: it ducks on every beat and swells back, the filter breathing with it |
| airPad | AirPad | Light, open pad: few detuned saws, the lows cut and the ensemble around it |
| analogPad | AnalogPad | Pad that is never the same twice: every note gets a random detune and a hair of random pitch |
| morphPad | MorphPad | Changes with the wheel: from a narrow, dry pad to a wide, thick ensemble |

## Leads

| Name | Function | Sound |
|---|---|---|
| anthemLead | AnthemLead | Stadium trance lead: a glide, a vibrato from LFO 2 and the wheel pulling the saws apart |
| screamingSaw | ScreamingSaw | Resonant, biting lead: the velocity opens it and pushes the resonance |
| hardstyleLead | HardstyleLead | Hard, screeching lead: seven fat saws with a sub, a short pitch kick at the start |
| trioLead | TrioLead | Lead of three saws: tight, a little glide and a vibrato |
| expressiveLead | ExpressiveLead | Answers the player: the velocity opens the filter and spreads the saws, the wheel brings in the ensemble |

## Basses

| Name | Function | Sound |
|---|---|---|
| dubstepGrowl | DubstepGrowl | Bass with its cutoff swept four times a beat, the wheel speeding the sweep |
| dropBass | DropBass | Sub drop: a sine-like low end that falls a fifth in the first moments |
| reeseBass | ReeseBass | Rolling reese: three wide saws and a sub under a filter moving slowly |
| gliderBass | GliderBass | Mono bass that slides between its notes, three saws and a sub |

## Plucks, stabs, brass

| Name | Function | Sound |
|---|---|---|
| arpSaw | ArpSaw | Short sequenced saw for arpeggios: a snappy filter, the velocity as the accent |
| houseStab | HouseStab | Chord stab with the lows cut at 150 Hz: short, bright and punchy, the velocity opens it |
| brassSection | BrassSection | Saw brass: five close saws, a swell of the filter that follows the velocity |
| ravePluck | RavePluck | Bright plucked chord with a touch of ensemble: the filter snaps shut |
| softPluck | SoftPluck | Gentle ensemble pluck: three saws, a mellow filter closing, the chorus wide |

## Effects

| Name | Function | Sound |
|---|---|---|
| dive | Dive | Effect that falls: the pitch drops an octave over the first seconds as the filter closes |
| riseUp | RiseUp | Riser: the pitch and the cutoff climb for three seconds |

## Matrix and RC envelopes

These lean on the modulation matrix (three or more slots from different sources: velocity, key, wheel, a random value a note, the envelopes, the LFOs, cabled values) and, where an analog envelope would fall away fast and then linger, on RC envelopes (`Curve` of the amp and filter envelopes). Every one is checked to sound different with the matrix removed and, with RC, different on lines.

| Name | Function | Sound |
|---|---|---|
| rcStabSaw | RCStabSaw | Trance stab on RC envelopes: the filter snaps shut and lingers, velocity opens it and widens the saws, the wheel pulls them apart |
| rcPluckSaw | RCPluckSaw | Pluck of saws on a short RC envelope: a sub that follows the touch, a random hair of detune a note |
| rcBassSaw | RCBassSaw | Unison bass that thumps: RC filter envelope and sub, velocity and wheel push the cutoff and the resonance |
| wheelWall | WheelWall | Wall of twelve saws the wheel opens, from a tight unison to a wide smear, the filter and ensemble following |
| breathStrings | BreathStrings | Strings that breathe: a slow triangle moves the ensemble and the cutoff, a random detune a note |
| touchBrass | TouchBrass | Brass the touch plays: a soft note dark and narrow, a hard one blares open and wide, a vibrato from LFO 2, the wheel adds resonance |
| randomArp | RandomArp | Arpeggio pluck that never plays a note the same way: a random value a note moves detune, cutoff and spread |
| cabledSaw | CabledSaw | Supersaw made for cables: detune, mix, cutoff and resonance moved by the four cabled values (InExt1 to InExt4) |
| gateSaw | GateSaw | Gated pad: a fast LFO chops the level, the wheel opens the filter and brings in the ensemble |
| swellLead | SwellLead | Lead on RC envelopes with a vibrato from the second LFO, the wheel bends it up a little and widens the saws |
| keyChoir | KeyChoir | Choir of five saws whose colour follows the key: dark and wide low, bright and tight high, a slow ensemble |

### An LFO taken as 0 to 1 (unipolar)

A slot with `Unipolar` takes an LFO as 0 to 1: the setting only moves one way from where it is set.

| Name | Function | Sound |
|---|---|---|
| unipolarWahSaw | UnipolarWahSaw | Wah on a supersaw: the filter rests dark and the LFO only opens it, the wheel speeds it up |
| unipolarTremSaw | UnipolarTremSaw | Supersaw with a tremolo that only dips from full level, the wheel widens the saws |
| unipolarRise | UnipolarRise | Tight unison that the slow LFO only pulls apart in detune and width, the wheel opens the filter |
