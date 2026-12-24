# wavetable

## Basses

| Name | Function | Sound |
|---|---|---|
| bass | BassPreset | A solid bass: one oscillator with a sine sub and a lowpass that snaps shut, the position snapping with it; the touch pushes the position and opens the filter, the key opens it on high notes, the wheel brings the sub. Plays on the pdSaw table |
| growl | GrowlPreset | A moving bass: a fast LFO rocks the position, a slow one (unipolar, the wheel quickens it) carries it on, a random value moves oscillator B an octave down, the touch brings the resonance up. Plays on the sawFM table |
| reese | ReesePreset | A reese bass: two oscillators detuned far apart, a sub under a dark lowpass; two slow unipolar LFOs carry the positions of both oscillators, the wheel widens the detune. Plays on the stretch table |
| acid | AcidPreset | A squelchy bass line: a resonant lowpass that snaps open at every note, with glide |
| subBass | SubBassPreset | A sine sub for the bottom of a mix: a barely brighter wave over a pure sine an octave down, a soft lowpass and a short glide; the position only breathes (envelope, slow unipolar LFO, touch). Plays on the pdSaw table |
| wobbleBass | WobbleBassPreset | The dubstep wobble: a slow LFO sweeps the cutoff of a resonant lowpass over a pair of detuned oscillators, the wheel speeds the wobble up |
| fmBass | FMBassPreset | A clanking FM bass: a sine whose phase is modulated by a sine at its own pitch, the filter envelope opening the modulation at every note, the position clanking with it; harder notes open it more. Plays on the fm table |
| syncBass | SyncBassPreset | A hard sync bass: the frame is played faster and faster at every note, closed down by a lowpass; the position falls with the note and an LFO carries it on, the wheel sweeps the sync further. Plays on the sawFM table |
| hooverBass | HooverBassPreset | The rave hoover: seven oscillators far apart, the phase bent, a pitch that scoops down into the note; an LFO carries the position on, the touch moves it, the wheel spreads the detune. Plays on the stretch table |

## Leads

| Name | Function | Sound |
|---|---|---|
| syncLead | SyncLeadPreset | A screaming sync lead on a phase distorted sawtooth table (pdSaw; the sync comes from the warp): the wheel pushes the sync ratio up, harder notes sync further and read later in the table, the filter envelope tears the position open at every note |
| mirrorLead | MirrorLeadPreset | A hollow, folding lead on a folding table: the phase is played forward then backward, a slow LFO moves how far and the position, a random value moves the second oscillator |
| fmLead | FMLeadPreset | A glassy FM lead on ring modulated FM: a sine an octave up modulates the phase, a burst of modulation (and of the position) at the start of the note settles to a singing tone, the wheel moves the position |
| superLead | SuperLeadPreset | A supersaw lead on the table of pulse widths: seven oscillators spread wide and bright, the touch, an LFO and the wheel move the widths |
| thereminLead | ThereminLeadPreset | A theremin on a table that crossfades from a sine: a nearly pure tone, a late deep vibrato and a long glide, the wheel and the touch bring in more of the wave |

## Pads

| Name | Function | Sound |
|---|---|---|
| glassPad | GlassPadPreset | A pad of glass: a thin second oscillator two octaves up in a shimmering stack, whose timbre a slow LFO moves |
| evolvingPad | EvolvingPadPreset | EvolvingPadPreset never stands still: one slow LFO travels the table, another slow one bends the phase, the wheel opens the filter further |
| voxPad | VoxPadPreset | A vocal-ish pad on the table of vowels: a resonant bandpass swept by a slow LFO that also sings the vowels, a second LFO takes a second voice through them, the wheel moves the vowel |
| ensemblePad | EnsemblePadPreset | A string machine on a comb table: two stacks an octave apart, one detuned wide, a soft lowpass, a slow bow and three LFOs that drift the position of both stacks |
| darkPad | DarkPadPreset | A brooding pad on square phase distortion: low, with a sub, the filter nearly shut and slowly breathing; a very slow LFO lets the position creep on, the touch bends it |
| shimmerPad | ShimmerPadPreset | A pad floating above the note on odd to even harmonics: a second stack a twelfth up, fading and changing colour with slow LFOs, under a highpass that the wheel lifts |
| choirPad | ChoirPadPreset | A choir: its own table of vowels ("ah" to "oh" to "oo") sung by four voices, two LFOs, the wheel and a random value move the vowels. It ignores the table it is given |

## Plucks and keys

| Name | Function | Sound |
|---|---|---|
| syncPluck | SyncPluckPreset | A pluck whose sync sweeps down at every note, from tearing to round, the position falling with it; the touch tears more and opens the filter, the key closes it on high notes. Plays on the pdSaw table |
| fmPluck | FMPluckPreset | A plucked FM string: the phase modulation and the position burst and die with the note; a random value gives every note another oscillator B an octave up. Plays on the fm table |
| harpPluck | HarpPluckPreset | A harp on the table of a plucked string: the position runs through the table as the string dies, a soft octave overtone with a random position, the key lets the high strings die sooner. Plays on the karplus table |
| marimba | MarimbaPreset | A marimba: a sine with a short ring two octaves up that dies in a blink, the position giving the strike its knock; a random value moves the position of the ring for each bar. Plays on the stackedFM table |
| tineKeys | TineKeysPreset | An electric piano: a near sine whose phase an overtone three octaves up bends at the strike, the bark harder with the velocity, the position falling as the tine rings out; the second LFO is the tremolo. Plays on the fm table |
| clavKeys | ClavKeysPreset | A clavinet: a bright, thin wave with a snap, no sustain to speak of; the touch and the key move the position, a random value moves oscillator B, the wheel brings the resonance up. Plays on the pdSaw table |

## Bells

| Name | Function | Sound |
|---|---|---|
| musicBox | MusicBoxPreset | A music box: a sine with a thin tine three octaves and a fifth up, ringing short and high; the position goes from the strike to the pure ring, a random value moves the tine's position. Plays on the bell table |
| fmBell | FMBellPreset | A DX style bell: a sine modulated by a sine at 3.5 times its pitch, the modulation dying away so the bell turns pure as it rings; the position falls with it, a slow LFO shimmers it, a random value moves oscillator B. Plays on the stackedFM table |
| tubularBell | TubularBellPreset | A tubular bell: a stack of sines with a strike partial at about 2.8 times the pitch, a long ring; the position goes from the strike to the hum, a random value and a slow LFO move the strike's position. Plays on the bell table |

## Brass and strings

| Name | Function | Sound |
|---|---|---|
| brassSection | BrassSectionPreset | A big brass section on FM of a sawtooth: two stacks a few cents apart, the filter and the position swelling into each note, the touch digging in |
| synthBrass | SynthBrassPreset | The Jupiter brass on a sweeping resonance table: a bent saw with a squealing filter swell, the position swells with it, the wheel bends the saw |
| cello | CelloPreset | A solo cello on FM of a sawtooth: a warm saw with its octave under, the bow rasp thrown in at the start of every note, a slow bow and a heavy vibrato |
| violin | ViolinPreset | A solo violin on phase distortion of a sawtooth: bright, a quick vibrato with the wheel in the filter, a bow that bends the table at every note |

## Organs and winds

| Name | Function | Sound |
|---|---|---|
| drawbarOrgan | DrawbarOrganPreset | A drawbar organ with a key click: its own table, from a soft registration to the full organ, the click a quick flick towards the full registration, and the slight wobble of a rotating speaker. It ignores the table it is given |
| churchOrgan | ChurchOrganPreset | A pipe organ: its own table from a flute to a full principal chorus, a 16' pedal under, a breath of attack and a long release. It ignores the table it is given |
| percOrgan | PercOrganPreset | A rock organ: the drawbars out and a decaying third harmonic percussion that bites at every note. It ignores the table it is given |
| clarinet | ClarinetPreset | A clarinet: its own table of odd harmonics, darkest in the low register and brighter as it is blown harder. It ignores the table it is given |
| flute | FlutePreset | A breathy flute: its own, nearly pure table, a puff of the second harmonic and the phase wobbled by a sine for air. It ignores the table it is given |

## Arps

| Name | Function | Sound |
|---|---|---|
| arpPluck | ArpPluckPreset | For arpeggios: short, the filter and the fold of the phase snapping closed, and a new random brightness at every note |
| arpGlass | ArpGlassPreset | A glassy arpeggio voice: a bright FM ping with a different amount of bite at every note; the position falls with the ping, the touch and the key move it, the wheel opens the filter. Plays on the stackedFM table |

## Drones

| Name | Function | Sound |
|---|---|---|
| darkDrone | DarkDronePreset | A cavern on the table of a string dying away: seven slow oscillators, a sub, a second stack an octave down, two very slow LFOs let the harsher frames in |
| tensionDrone | TensionDronePreset | Uneasy on a folding table: a second oscillator a tritone away, the phase folding slowly while two LFOs carry the two positions on |

## Effects

| Name | Function | Sound |
|---|---|---|
| windFx | WindFXPreset | Wind on a saturating table: heavy phase modulation turns seven oscillators to noise, a bandpass wanders over it, an LFO swells the position and another gusts the level |

## Matrix and RC envelopes

These lean on the modulation matrix (three or more slots from different sources: velocity, key, wheel, a random value a note, the envelopes, the LFOs, cabled values) and, for plucks, bells and kicks, on envelopes that follow an RC curve (the amplitude and filter envelopes `Curve` setting: fast at first, then lingering). Every one is checked to sound different with the matrix removed and, with RC, different on lines. Two take an LFO as a unipolar source: the setting only moves one way from where it is set.

| Name | Function | Sound |
|---|---|---|
| rcGlassPing | RCGlassPingPreset | A glassy pluck on RC envelopes: a sine folds the phase and the filter envelope takes the fold away as the ping dies; the velocity opens the filter, the key closes it for high notes, the wheel moves the position |
| rcMalletBell | RCMalletBellPreset | A mallet and a bell: an inharmonic second oscillator is thrown up at the strike by the RC filter envelope and sinks; the velocity turns it up, a random value a note detunes it, the wheel moves its position |
| rcThump | RCThumpPreset | A kick-bass thump: the RC filter envelope drops the pitch from over an octave up; the velocity brings in the fold of the phase and the sub, the wheel opens the cutoff |
| rcRandomArp | RCRandomArpPreset | An arpeggio pluck that is never the same note twice: a random value a note picks both positions, the RC filter envelope bends the phase, the velocity opens the filter |
| wheelMorph | WheelMorphPreset | A pad the wheel plays: it moves the position, opens the filter, spreads the stereo field and the cents; a slow LFO breathes the second oscillator |
| cabledTable | CabledTablePreset | Made for cables: the four cabled values move the position, the warp, the cutoff and the level of the second oscillator |
| unipolarBloom | UnipolarBloomPreset | A pad that blooms: the position rests at the start of the table and an LFO only moves it on (unipolar); the wheel quickens it, the velocity and the key open the filter |
| unipolarGrind | UnipolarGrindPreset | A grinding bass: a synced oscillator rests nearly in tune and an LFO only drives the sync up from there (unipolar); the wheel quickens it, the velocity pushes the sync, the filter envelope bites |

## Position

These are made for a table of their own (`gen.For(name)` gives it, the patcher and the tour play them on it; on another table they sound different) and the position moves in every one of them: with the key, the touch, a random value a note, an envelope or an LFO. The tables follow the families of tables that wavetable synths are known for: phase distortion (`gen.PhaseDistortion`), walsh functions (`gen.Walsh`), a plucked string dying away (`gen.Karplus`), an operator that modulates itself (`gen.SelfFeedbackFM`), ring modulated FM (`gen.RingFM`) and modulo distortion (`gen.Modulo`). The brightness table is a full sawtooth from a third of the way on, so the position is heard on tables that change along all their frames.

| Name | Function | Table | Sound |
|---|---|---|---|
| pdBloom | PDBloomPreset | pdSaw | A pad that opens like a flower: the position rests at the sine and a slow LFO only carries it on (unipolar), the wheel quickens it, the velocity pushes it further |
| keyMorphKeys | KeyMorphKeysPreset | fm | Keys whose timbre follows the keys: low notes read the first frames, high ones the later; the touch moves it further, a random value moves the second oscillator |
| touchPDPluck | TouchPDPluckPreset | pdSquare | An RC pluck whose bend falls with the note (position envelope), a hard touch starts it further along and opens the filter |
| walshArp | WalshArpPreset | walsh | An arpeggio where every note lands on another frame of walsh functions, the RC filter envelope closes after the start |
| stringDies | StringDiesPreset | karplus | A plucked string made of the table: the position envelope runs through a cycle of noise losing its highs, the pluck rings out darker and darker |
| feedbackLead | FeedbackLeadPreset | selfFeedback | A lead on a self-modulating operator: the wheel pushes the position into the feedback, an LFO brings it in and out (unipolar), high notes take it down |
| ringBellMorph | RingBellMorphPreset | ringFM | A bell that goes from the busy ring modulated end to the plain tone as it dies, a random value gives every strike another second oscillator |
| moduloDrone | ModuloDronePreset | modulo | A drone that never turns the same way twice: two slow LFOs only carry the two positions on (unipolar), a random value moves the first at every note |

Older presets move the position too: wobbleBass and clavKeys (and see the older presets below).

## Older presets on tables of their own

The first presets (pad, lead, pluck, strings, brass and the others of the first lists) were played on the brightness table and hardly moved the position. They now move it (an envelope, the built-in LFO, LFOs as unipolar sources, the touch, the key, the wheel, a random value a note) and have a table each (`gen.For(name)`); the matrix has three slots or more in every one. choirPad has a table of its own and ignores the one it is given.

| Name | Table |
|---|---|
| pad | pdDouble |
| lead | pdBend |
| pluck | sawFM |
| sweep | harmonicWalk |
| keys | stackedFM |
| anthem | saturate |
| strings | stretch |
| vox, voxPad | vowels |
| brass | fm |
| organ | drawbars |
| stab | sync |
| drone, thereminLead | vector |
| glass | stackedFM |
| riser, violin, syncLead | pdSaw |
| mirrorLead | fold |
| fmLead | ringFM |
| superLead | pwm |
| ensemblePad | comb |
| darkPad | pdSquare |
| shimmerPad | oddEven |
| brassSection, cello | sawFM |
| synthBrass | filter |
| darkDrone | karplus |
| tensionDrone | foldBias |
| windFx | saturate |

## More phase distortion, FM and folding

Each is made for a table of its own (`gen.For(name)` gives it): the pulse, the double and the bend of phase distortion, FM of a sawtooth (`gen.SawFM`), a folded wave with a bias (`gen.Fold`) and the balance between odd and even harmonics (`gen.OddEven`). The position moves in every one, with four slots or more of the matrix.

| Name | Function | Table | Sound |
|---|---|---|---|
| pulseVowel | PulseVowelPreset | pdPulse | A vowel on a narrowing pulse: a band pass filter swung by an LFO, another LFO takes the position back and forth, a random value places each note |
| bendBass | BendBassPreset | pdBend | An RC bass whose sharp edge falls back to the sine as the note decays (position envelope), the touch bends it more, the filter envelope bites |
| doubleGlass | DoubleGlassPreset | pdDouble | A glass pluck: the squeeze of the sine runs away as it rings (RC position envelope), a random value and the key shift the start, oscillator B follows the touch |
| foldGrowl | FoldGrowlPreset | foldBias | A growl for effects: a slow LFO carries the fold, a fast one (the wheel quickens it) chops the position, the touch brings the mirror warp in |
| hollowChoir | HollowChoirPreset | oddEven | A choir that breathes between hollow (odd harmonics) and open (even): two slow LFOs move the two positions against each other, the wheel quickens the first |

## More tables

Presets made for the tables that follow the character of a sound. Each has a table of its own (the Table column), moves the position and leans on the matrix.

| Name | Function | Table | Sound |
|---|---|---|---|
| bellStrike | BellStrikePreset | bell | A struck bell: the RC position envelope takes the table from the strike with all its partials to the soft tone left; a hard strike starts brighter, a random value detunes the second oscillator |
| stiffString | StiffStringPreset | stretch | A stiff string or plate: it settles from metallic, pushed-apart partials towards a plain sawtooth as it dies; the key keeps high notes plainer, the wheel moves the second position |
| roughBuzz | RoughBuzzPreset | noiseTilt | A buzzing bass on a fixed cycle of noise: an LFO tilts it up and down, the filter envelope barks, the touch brings the highs back, the wheel speeds the LFO |
| formantWalker | FormantWalkerPreset | harmonicWalk | A gliding lead on one harmonic that walks up the spectrum (an LFO, unipolar); the touch and the key push it further, the wheel quickens the LFO |
| glassStack | GlassStackPreset | stackedFM | A glassy arpeggio pluck on stacked FM: the RC position envelope takes the sidebands away as it dies, the wheel mirrors the phase |
| vectorPad | VectorPadPreset | vector | A wide pad drifting between sine, triangle, sawtooth and square: two slow LFOs swing the two positions against each other, the wheel quickens the first |
