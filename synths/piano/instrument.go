package piano

import (
	"math"
	"math/cmplx"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/effects/convolver"
)

// Piano is the whole instrument: the voices, the strings of all 88 keys ringing along with what is
// played when their dampers are up (the sustain pedal, a held key, the top keys that have no
// dampers), and the soundboard every string sounds through. It takes the messages of a poly synth
// (triggers with a duration or noteOn and noteOff); the pedals are "sustain" (0 up, 1 down, half
// pedaling in between), "sostenuto" (above 0.5 is down: the keys held when it goes down stay
// undamped until it comes up) and "soft" (above 0.5 is down). A message without a command reaches
// every voice.
//
// The voices are handed out like the keys of a piano: a key that still sounds is struck again on
// its own strings (no new voice, nothing cut off); a new key takes a free voice, or, when all sound,
// the quietest one (released keys first), faded out over a buffer
type Piano struct {
	*psalm.Module
	cfg             Config
	voices          []*Voice
	order           []int64 // when each voice was struck
	strikes         int64
	mixed           psalm.Channels
	fadeOut         psalm.Channels
	fading          bool
	fadePos         int            // how much of the fade of a voice taken has been heard
	fadeLen         int            // how much there is
	tail            psalm.Channels // the sound of a piano adopted over, fading out over the buffer after it
	tailing         bool
	tailPos         int // how much of the tail has been heard
	tailLen         int // how much there is
	bank            []*sympathetic
	br              *bridge // the bridge the voices share
	active          []*Voice
	bankIn          float64 // the bridge of the strings ringing along, of two samples
	bankPhase       int
	symPrev, symCur [2]float64           // their last two outputs, interpolated
	board           *convolver.Convolver // the soundboard
	ir              [][]float64          // its response
	listener        *listener            // where the piano is heard from
	power           []float64            // its power response, for the voicing
	hz              float64
	dry             [2][]float64 // the strings, delayed as long as the soundboard takes
	dryPos          int
	knock           [2][]float64 // the knocks of the voices, heard beside the soundboard
	sustain         float64      // the sustain pedal, 0 up to 1 down
	caught          [128]bool    // the keys the sostenuto pedal holds undamped
	sostenuto       bool
	pedal           struct { // the noise of the sustain pedal: the dampers lifting and landing
		noise, lp, hp float64
		thump         complex128
	}
	idle     int       // samples everything has been silent: the strings, the soundboard
	held     [128]bool // keys whose dampers the hand lifts
	sounding [128]bool // keys struck, their strings are the voices
}

// sympathetic is the string of a key that is not played, ringing along
type sympathetic struct {
	str
	pitch        float64
	gainL, gainR float64
	quiet        int     // samples it has been silent with its damper down
	closed       bool    // its damper is down
	target       float64 // the loop gain its damper leaves, this buffer
	drive        float64 // how much of the bridge reaches it, this buffer
}

// bankDrain is the part of the bridge drain of a key the strings ringing along lose
const bankDrain = 0.4

// bankQuiet is how many (half rate) samples a string ringing along has to be silent to rest
const bankQuiet = 2048

// idleSamples is how long the instrument has to be silent to rest (the soundboard has died away)
const idleSamples = 44100

// the noise of the sustain pedal, at Mechanics 1 and Level 1
const (
	pedalSwish = 0.0002
	pedalThump = 0.00004
)

// the coupling of the bridge to the strings that ring along, at Resonance 1
const resonanceCoupling = 0.001

// NewPoly creates a piano with a number of voices: a voice per key that sounds at once (with the
// pedal down notes ring for many seconds, give it enough)
func NewPoly(cfg Config, numVoices int) *Piano {
	if cfg.NumChannels == 0 {
		cfg.NumChannels = psalm.Stereo
	}
	voices := make([]*Voice, numVoices)
	for i := range voices {
		voices[i] = New(cfg)
	}
	p := &Piano{
		Module: psalm.NewModule([]int{psalm.Mono}, []int{cfg.NumChannels}),
		cfg:    cfg,
		voices: voices,
		order:  make([]int64, numVoices),
	}
	p.br = newBridge(p.Config().SampleRate)
	for _, v := range voices {
		v.bridge = p.br
		v.sostenuto = &p.caught
		v.knockOut = make([]float64, p.Config().BufferSize)
	}
	p.knock = [2][]float64{make([]float64, p.Config().BufferSize), make([]float64, p.Config().BufferSize)}
	voices[0].prepareHammers() // the felts are shared by the voices of the same settings
	p.idle = idleSamples + 1   // silent until the first note
	p.mixed = psalm.NewChannels(cfg.NumChannels, p.Config().BufferSize)
	p.fadeOut = psalm.NewChannels(cfg.NumChannels, 2*p.Config().BufferSize) // a fade of at least a buffer, in runs
	p.tail = psalm.NewChannels(cfg.NumChannels, 2*p.Config().BufferSize)    // a fade of at least a buffer, in runs
	ir := cfg.SoundboardIR
	if len(ir) == 0 {
		ir = boardResponse(p.Config().SampleRate)
	}
	p.board = convolver.New(ir, convolver.Config{PartitionSize: boardPartition, Mix: 1, Gain: 1, MonoInput: true})
	p.ir = ir
	p.listener = newListener(cfg.Position, p.Config().SampleRate)
	p.power, p.hz = boardPower(ir, p.Config().SampleRate)
	p.voice()
	p.dry = [2][]float64{make([]float64, boardPartition), make([]float64, boardPartition)}
	p.buildBank()
	p.SetSelf(p)
	return p
}

// buildBank sets up the strings of all keys for ringing along: one string each, the aftersound
// polarization (the one that keeps its energy). They run at half the sample rate: they are quiet
// and their partials above a quarter of the sample rate hardly matter, so all 88 cost half
func (p *Piano) buildBank() {
	cfg := &p.cfg
	sr := p.Config().SampleRate / 2
	disp := dispersion(sr, max(0, cfg.Stiffness), max(0, min(cfg.Wound, 1)))
	p.bank = p.bank[:0]
	for key := 21; key <= 108; key++ {
		pitch := float64(key)
		drain := bankDrain
		if pitch > highestDamper {
			drain = 1 // the short strings at the top die fast
		}
		ringF, dampF, massF := woundTraits(pitch, cfg)
		d := stringDesign{
			sr: sr,
			f0: 440 * math.Exp2((stretched(pitch, cfg)-69)/12),
			// as stiff as the struck strings: ringing along needs their partials exactly in tune
			stages: disp[key].stages,
			ad:     disp[key].ad,
			// its own losses and part of what the bridge takes (the strings of a key move together
			// as the bridge drives them, a part ends up in the motions that last)
			t60:        1 / (1/(ringTime(pitch)*ringF*max(0.05, cfg.Decay)) + drain*massF*bridgeDrain(pitch)/6.91),
			damping:    highDamping * dampF * max(0, cfg.Damping),
			damperTime: max(0.02, cfg.DamperTime) * (1 + max(0, (48-pitch)/24)),
		}
		s := &sympathetic{pitch: pitch}
		s.reset(designString(d))
		pan := keyPan(pitch, cfg)
		s.gainL, s.gainR = math.Cos(pan*math.Pi/2), math.Sin(pan*math.Pi/2)
		s.damper = s.damped
		s.quiet = bankQuiet + 1 // silent until something reaches it
		p.bank = append(p.bank, s)
	}
}

// voice sets the gains of the keys that even out the soundboard (see voicing)
func (p *Piano) voice() {
	gains := voicing(p.power, p.hz, p.Config().SampleRate, p.cfg)
	for _, v := range p.voices {
		v.voicing = gains
	}
}

// AllNotesOff releases all held notes
func (p *Piano) AllNotesOff() {
	for _, v := range p.voices {
		v.NoteOff()
		v.SetID("")
	}
}

func (p *Piano) Receive(value any, index int) {
	if msg, ok := psalm.MsgVal(value); ok {
		p.ReceiveMessage(msg)
		return
	}
	for _, v := range p.voices {
		v.Receive(value, index)
	}
}

func (p *Piano) ReceiveMessage(msg psalm.Message) {
	command, ok := msg.StrVal("command")
	if ok && command == "trigger" {
		tick := msg.MustTickVal("tick")
		if id, ok := msg.StrVal("noteOff"); ok {
			for _, v := range p.voices {
				if v.ID() == id {
					v.NoteOff()
					v.SetID("")
				}
			}
			return
		}
		note := msg.MustMsg("message")
		amplitude := msg.MustFltVal("amplitude")
		if id, ok := msg.StrVal("noteOn"); ok {
			v, restrike := p.allocate(note)
			v.SetID(id)
			v.strike(amplitude, note, tick, -1, restrike)
			return
		}
		p.Note(msg.MustFltVal("duration"), amplitude, note, tick, p.Config())
		return
	}
	if ok && command != "voice" {
		return
	}

	// a setting for every voice: the instrument follows it
	for _, v := range p.voices {
		v.ReceiveMessage(msg)
	}
	p.cfg = p.voices[0].cfg
	msg.IfFltVal("sostenuto", func(f float64) {
		down := f > 0.5
		if down && !p.sostenuto {
			// it catches the dampers of the keys held now
			for _, v := range p.voices {
				if v.Held() {
					p.caught[v.Key()] = true
				}
			}
		}
		if !down {
			clear(p.caught[:])
		}
		p.sostenuto = down
	})
	msg.IfFltVal("sustain", func(f float64) {
		f = max(0, min(f, 1))
		down, was := f > 0.5, p.sustain > 0.5
		if down != was {
			// all dampers lift with a soft swish, and land with a thud
			mech := max(0, min(p.cfg.Mechanics, 1)) * max(p.cfg.Level, 1e-9)
			if down {
				p.pedal.noise += mech * pedalSwish
			} else {
				p.pedal.noise += mech * pedalSwish * 0.5
				p.pedal.thump += complex(mech*pedalThump, 0)
			}
		}
		p.sustain = f
	})
	for _, k := range []string{"body", "hardness", "strikePosition", "strikeRegister", "stiffness", "decay", "damping", "wound"} {
		if _, ok := msg[k]; ok {
			p.voice()
			break
		}
	}
	for _, k := range []string{"hardness", "strikePosition", "strikeRegister", "variation", "stretch", "stiffness", "wound"} {
		if _, ok := msg[k]; ok {
			p.voices[0].prepareHammers()
			break
		}
	}
	if _, ok := msg["position"]; ok {
		p.listener = newListener(p.cfg.Position, p.Config().SampleRate)
	}
	for _, k := range []string{"stiffness", "decay", "damping", "damperTime", "width", "stretch", "position", "wound"} {
		if _, ok := msg[k]; ok {
			p.buildBank()
			return
		}
	}
}

// Note plays a note (like a trigger message with a duration)
func (p *Piano) Note(duration float64, amplitude float64, message psalm.Message, tick psalm.CtrlTick, _ psalm.Config) {
	v, restrike := p.allocate(message)
	v.strike(amplitude, message, tick, int(duration*p.Config().SampleRate)+tick.SampleOffset, restrike)
}

// allocate returns the voice for a note: the voice of its key if that still sounds (to strike it
// again), a free voice, or the quietest (a released key before a held one), faded out
func (p *Piano) allocate(note psalm.Message) (*Voice, bool) {
	pitch := 60.0
	note.IfFltVal("pitch", func(f float64) { pitch = f })
	note.IfFltVal("frequency", func(f float64) { pitch = 69 + 12*math.Log2(f/440) })
	key := keyOf(pitch)
	p.strikes++

	pick := func(i int, restrike bool) (*Voice, bool) {
		p.order[i] = p.strikes
		return p.voices[i], restrike
	}

	// the key is still sounding: strike it again (the latest voice of the key)
	same := -1
	for i, v := range p.voices {
		if v.IsActive() && v.Key() == key && (same < 0 || p.order[i] > p.order[same]) {
			same = i
		}
	}
	if same >= 0 {
		return pick(same, true)
	}
	for i, v := range p.voices {
		if !v.IsActive() {
			return pick(i, false)
		}
	}

	// all voices sound: take the quietest, keys held down count as louder
	quietest, least := 0, math.Inf(1)
	for i, v := range p.voices {
		level := v.peak
		if v.Held() {
			level *= 4
		}
		if level < least {
			quietest, least = i, level
		}
	}
	v := p.voices[quietest]
	// what sounds goes on for at least a buffer, ramped down, and is heard over the runs after,
	// whatever their lengths; what was left of an earlier fade goes on under it
	rest := 0
	if p.fading {
		rest = p.fadeLen - p.fadePos
		for _, ch := range p.fadeOut {
			copy(ch, ch[p.fadePos:p.fadeLen])
			clear(ch[rest:])
		}
	}
	run := p.Frames() // the frames a voice renders (its sockets are not sliced to the run)
	total := (p.Config().BufferSize + run - 1) / run * run
	v.bridgeOff = true // outside the bridge: it is rendered alone
	for at := 0; at < total; at += run {
		v.Synthesize()
		for c, ch := range v.Output(0).Channels {
			for i, x := range ch[:run] {
				p.fadeOut[c][at+i] += x * (1 - float32(at+i)/float32(total))
			}
		}
	}
	v.bridgeOff = false
	p.fadeLen, p.fadePos = max(rest, total), 0
	p.fading = true
	v.Clear()
	return pick(quietest, false)
}

func (p *Piano) Synthesize() {
	p.synthesize()
	if p.tailing { // what sounded before an Adopt, fading out: heard over the runs, whatever their lengths
		n := min(len(p.Output(0).Channels[0]), p.tailLen-p.tailPos)
		for c, ch := range p.Output(0).Channels {
			for i, x := range p.tail[c][p.tailPos : p.tailPos+n] {
				ch[i] += x
			}
		}
		if p.tailPos += n; p.tailPos >= p.tailLen {
			p.tail.Clear()
			p.tailing = false
		}
	}
}

// Adopt takes over the whole inner state of another piano in place of its own: what a piano made at
// a preset is (the voices with their strings and hammers, the strings of the bank that ring along,
// the bridge, the soundboard's convolution and the listener), handed to the piano already in a patch
// (its cables stay). What sounds is faded out over the next buffer (no click); the keys held, the
// pedals and the notes to come are let go (a pedal held down on the keyboard has to go down again).
// It returns false (and changes nothing) when other isn't a piano with the same number of channels.
// Call it on the audio thread (patch.Do): it makes nothing, so it doesn't allocate once the other is
// made. The other must not be used afterwards: they share what it was made of
func (p *Piano) Adopt(other psalm.Modular) bool {
	x, ok := other.(*Piano)
	if !ok || x == p || len(x.Output(0).Channels) != len(p.Output(0).Channels) ||
		len(x.tail) != len(p.tail) || len(x.tail[0]) != len(p.tail[0]) {
		return false
	}
	if p.idle <= idleSamples || p.fading || p.tailing {
		// what sounds goes on for at least a buffer, ramped down, and is heard over the runs after,
		// whatever their lengths: as many runs of it as that takes, and what was left of an earlier
		// fade goes on under it
		rest := 0
		if p.tailing {
			rest = p.tailLen - p.tailPos
			for _, ch := range p.tail {
				copy(ch, ch[p.tailPos:p.tailLen])
				clear(ch[rest:])
			}
		}
		p.Fit() // the sockets still have the length of the run before
		run := p.Frames()
		total := (p.Config().BufferSize + run - 1) / run * run
		for at := 0; at < total; at += run {
			p.synthesize()
			for c, ch := range p.Output(0).Channels {
				for i, v := range ch {
					p.tail[c][at+i] += v * (1 - float32(at+i)/float32(total))
				}
			}
		}
		p.tailLen, p.tailPos = max(rest, total), 0
		p.tailing = true
	}
	mod, mixed, fadeOut, tail, tailing, tailPos, tailLen := p.Module, p.mixed, p.fadeOut, p.tail, p.tailing, p.tailPos, p.tailLen // (the fade of a voice taken is cleared below)
	*p = *x
	p.Module, p.mixed, p.fadeOut, p.tail, p.tailing, p.tailPos, p.tailLen = mod, mixed, fadeOut, tail, tailing, tailPos, tailLen
	p.fadeOut.Clear()
	p.fading = false
	for _, v := range p.voices {
		v.sostenuto = &p.caught // the voices look at the sostenuto of the piano they are in
	}
	return true
}

func (p *Piano) synthesize() {
	// the voices, and a voice taken while sounding fading out
	faded := p.fading
	p.mixed.Clear()
	if p.fading {
		n := min(p.Frames(), p.fadeLen-p.fadePos)
		for c, ch := range p.mixed {
			copy(ch[:n], p.fadeOut[c][p.fadePos:p.fadePos+n])
		}
		if p.fadePos += n; p.fadePos >= p.fadeLen {
			p.fadeOut.Clear()
			p.fading = false
		}
	}
	clear(p.knock[0])
	clear(p.knock[1])
	p.active = p.active[:0]
	for _, v := range p.voices {
		if v.IsActive() {
			clear(v.knockOut)
			if v.begin() {
				p.active = append(p.active, v)
			}
		}
	}

	// nothing sounds: rest (the soundboard tail and the strings ringing along have died away)
	if p.idle > idleSamples && len(p.active) == 0 && !faded && p.pedal.noise < 1e-9 && cmplx.Abs(p.pedal.thump) < 1e-9 {
		p.Output(0).Clear()
		return
	}

	var (
		cfg = &p.cfg
		in  = p.mixed
		out = p.Output(0).Channels
		sr  = p.Config().SampleRate
		// the dampers of the strings ringing along glide (at half the rate, see buildBank)
		bankGlide = 1 - math.Exp(-1/(0.01*sr/2))
		level     = cfg.Level
	)
	if level <= 0 {
		level = 1
	}
	coupling := resonanceCoupling * max(0, min(cfg.Resonance, 1)) / level
	body := max(0, min(cfg.Body, 1))
	direct := 1 - 0.7*body
	pedalLP := 1 - math.Exp(-2*math.Pi*800/sr)
	pedalHP := 1 - math.Exp(-2*math.Pi*150/sr)
	pedalDecay := math.Exp(-1 / (0.06 * sr))
	pedalRot := cmplx.Rect(math.Exp(-1/(0.05*sr)), 2*math.Pi*45/sr)
	boardIn := p.board.Input(0).Channels

	// the keys whose dampers are lifted by the hand, and the keys sounding (their strings ring in
	// the voices, they are not driven again here; a key held down silently does ring along)
	clear(p.held[:])
	clear(p.sounding[:])
	for _, v := range p.voices {
		key := max(0, min(int(math.Round(v.Pitch())), 127))
		if v.Held() {
			p.held[key] = true
		}
		if v.IsActive() && v.force > 1e-4 {
			p.sounding[key] = true
		}
	}

	// the dampers of the strings ringing along, for this buffer: how much of the bridge reaches
	// them (not the keys sounding, whose strings are the voices) and the loop gain they leave
	for _, s := range p.bank {
		key := int(s.pitch)
		contact := 0.0
		if s.pitch <= highestDamper && !p.held[key] && !p.caught[key] {
			contact = damperContact(p.sustain, s.pitch)
		}
		s.closed = contact == 1
		s.target = dampedGain(s.damped, contact)
		s.drive = 1 - contact
		if p.sounding[key] {
			s.drive = 0
		}
	}

	bridged := false
	for _, v := range p.active {
		bridged = bridged || v.bridgeAmt > 0
	}
	for i := range out[0] {
		// the voices step together, so the strings of all keys meet on the bridge every sample:
		// they put their force on it, it moves, and moves them
		for _, v := range p.active {
			v.stringsStep(i)
		}
		if bridged {
			p.br.tick()
		}
		for _, v := range p.active {
			v.outStep(i)
			for c, ch := range v.Output(0).Channels {
				in[c][i] += ch[i]
			}
			p.knock[0][i] += v.knockOut[i] * v.gainL
			p.knock[1][i] += v.knockOut[i] * v.gainR
		}

		l := float64(in[0][i])
		r := l
		if len(in) > 1 {
			r = float64(in[1][i])
		}

		// the strings that ring along: what is played reaches them through the bridge. They run at
		// half the sample rate: the mean bridge of two samples drives them once, their output is
		// interpolated back (two samples late, which a resonance doesn't mind)
		p.bankIn += (l + r) * 0.5 * coupling
		p.bankPhase = 1 - p.bankPhase
		if p.bankPhase == 0 && coupling > 0 {
			bridge := p.bankIn / 2 // the mean of the two
			p.bankIn = 0
			var symL, symR float64
			for _, s := range p.bank {
				if s.quiet > bankQuiet && (s.closed || bridge == 0) {
					continue // silent and nothing reaches it, nothing to do
				}
				x := bridge * s.drive
				s.damper += (s.target - s.damper) * bankGlide
				y := s.tick(x)
				if math.Abs(y) < 1e-7 {
					s.quiet++
				} else {
					s.quiet = 0
				}
				symL += y * s.gainL
				symR += y * s.gainR
			}
			p.symPrev, p.symCur = p.symCur, [2]float64{symL, symR}
		}
		symL, symR := p.symPrev[0], p.symPrev[1]
		if p.bankPhase == 1 {
			symL, symR = (p.symPrev[0]+p.symCur[0])/2, (p.symPrev[1]+p.symCur[1])/2
		}
		l += symL * level
		r += symR * level

		// the pedal
		if p.pedal.noise > 1e-9 || cmplx.Abs(p.pedal.thump) > 1e-9 {
			n := (p.Rand().Float64()*2 - 1) * p.pedal.noise
			p.pedal.lp += pedalLP * (n - p.pedal.lp)
			p.pedal.hp += pedalHP * (p.pedal.lp - p.pedal.hp)
			p.pedal.noise *= pedalDecay
			p.pedal.thump *= pedalRot
			x := p.pedal.lp - p.pedal.hp + real(p.pedal.thump)
			l += x
			r += x
		}

		// the strings reach the soundboard through the bridge, and are heard directly, delayed as
		// long as the soundboard takes to answer
		m := float32((l + r) * 0.5)
		boardIn[0][i], boardIn[1][i] = m, m
		dl, dr := p.dry[0][p.dryPos], p.dry[1][p.dryPos]
		// the knock joins the direct sound (which is scaled by direct later)
		p.dry[0][p.dryPos], p.dry[1][p.dryPos] = l+p.knock[0][i]/direct, r+p.knock[1][i]/direct
		p.dryPos = (p.dryPos + 1) % len(p.dry[0])
		out[0][i] = float32(dl)
		if len(out) > 1 {
			out[1][i] = float32(dr)
		}
	}

	for _, v := range p.active {
		v.end()
	}
	p.board.Synthesize()
	wet := p.board.Output(0).Channels
	for i := range out[0] {
		// nearly all of a piano's sound is radiated by the board, some of the strings is kept
		// for clarity
		l := direct*float64(out[0][i]) + body*float64(wet[0][i])
		r := direct*float64(out[len(out)-1][i]) + body*float64(wet[1][i])
		l, r = p.listener.process(l, r)
		if math.Abs(l)+math.Abs(r) < 1e-7 {
			p.idle++
		} else {
			p.idle = 0
		}
		if len(out) == 1 {
			out[0][i] = float32((l + r) * 0.5)
		} else {
			out[0][i] = float32(l)
			out[1][i] = float32(r)
		}
	}
}

// SignalLatency: the strings are heard as late as the soundboard answers
func (p *Piano) SignalLatency() int { return boardPartition }

// silent returns whether all samples are zero
func silent(c psalm.Channels) bool {
	for _, ch := range c {
		for _, v := range ch {
			if v != 0 {
				return false
			}
		}
	}
	return true
}
