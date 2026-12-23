// Package playlist plays songs one after the other in a patch: every song is a patch of its own
// (psalm.NewSub), with its own tempo and its own clock, built when it is needed and taken away when
// it has rung out. While a song plays the next one is built in the background, so the next starts
// in time; a song that ends holds its clock (no new notes) and rings out under the next one, or
// the songs cross fade. Songs can be asked for next, switched off and skipped, from code or from a
// panel (Controls)
package playlist

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/filters/biquad"
	"github.com/almerlucke/psalm/modules/controls/arrange"
	arrangeui "github.com/almerlucke/psalm/modules/controls/arrange/ui"
	"github.com/almerlucke/psalm/modules/controls/panel"
)

// Song is a song of a playlist: a name, and a function building it in the patch it gets (its own
// patch: set its tempo with p.Env().SetBPM, create its modules, add them to p)
type Song struct {
	Name  string
	Build func(p *psalm.Psalm) Built
}

// Built is what building a song gives: the module to hear and how long the song plays
type Built struct {
	Out    psalm.Modular // what to hear, stereo (output 0): the master of the song's mixer
	Length float64       // seconds the song plays (an arrangement's Duration), 0 is until it is skipped

	// Transport makes the song end when its transport ended, wherever the sections took it (a
	// section skipped, repeated or asked for): its form doesn't loop then. Length is still how
	// long it plays as written: for how far the song is, and the duration of a render. The section
	// controls of the playlist (SectionControls) steer the transport of the song playing
	Transport *arrange.Transport

	// Panel is the song's own panel (panel.New(p, ...) in Build): its controls, bound to the song's
	// modules. The panel of the playlist shows the one of the song playing (SongControls); MIDI
	// reaches it, and what MIDI learn binds is kept for the song when it is built again
	Panel *panel.Panel
}

// Config sets how the songs follow each other
type Config struct {
	Gap       float64 // seconds between the end of a song and the start of the next (the song rings on)
	Crossfade float64 // seconds the next song starts before the end of one, the two fading over (no gap)
	Tail      float64 // seconds a song that ended may ring before it fades away (0 is 8)
	FadeOut   float64 // seconds a skipped song fades out (0 is 1.5)
	Loop      bool    // after the last song the first again

	// mixing like a DJ (with a cross fade)
	OnBar       bool    // the next song comes in on a bar line of the song playing, sample exact
	Phrase      int     // with OnBar, on the first bar of a phrase of this many bars (0 is 1: any bar)
	BeatsPerBar float64 // the bar of songs without a transport, for OnBar (0 is 4)
	MatchTempo  bool    // the next song starts at the tempo of the song playing and glides to its own over the cross fade
	BassSwap    bool    // the basses swap halfway the cross fade: the next song comes in without its low end, the song playing gives it up
	BassSwapAt  float64 // Hz below which the bass is swapped (0 is 180)
}

// built is a song built, ready to play
type built struct {
	index int
	sub   *psalm.Psalm
	now   *songNow // the song with its panel, made here so starting it makes nothing
	Built
}

// voice is a song sounding: playing, or ringing out
type voice struct {
	*built
	elapsed  int64 // samples played
	length   int64 // samples it plays, 0 for no end
	fade     fade
	tempo    *glide // its tempo gliding to its own (MatchTempo)
	bass     *bassCut
	ended    bool    // its clock holds: ringing out
	handed   bool    // the next song was asked for
	early    bool    // asked for before its end (a cross fade): it can still change
	progress float64 // how far it is, kept while its end isn\'t known (a song with a transport)
	ringing  int64   // samples since it ended
	quiet    int64   // samples it has been silent while ringing
	fading   bool    // fading away, then gone
	finished bool
}

// Playlist is a module playing songs one after the other, on its output 0 (stereo). Add it to the
// patch and hear it: p.Out(playlist), or a channel of a mixer
type Playlist struct {
	*psalm.Module
	host  *psalm.Psalm
	cfg   Config
	songs []Song
	live  bool // building in the background (a patch that plays through a sound card)

	// set from anywhere
	off     []atomic.Bool
	queued  atomic.Int32
	skip    atomic.Bool
	playing atomic.Int32  // the song playing, -1 none
	prog    atomic.Uint64 // float64 bits, through it (0-1)

	// the sections of the song playing (a song with a transport)
	sections      atomic.Pointer[arrange.Transport]
	sectionRepeat atomic.Bool
	sectionJump   atomic.Int32

	// the panel of the song playing, and what MIDI learn bound per song
	panel    atomic.Pointer[songNow]
	bindings sync.Map // per song name what MIDI learn bound
	values   sync.Map // per song name the values of its controls (a snapshot of its panel)

	// the audio thread
	voices  []*voice
	pending int   // the song to start, -1 none
	gapLeft int64 // samples before it starts
	onBar   bool  // the next song waits for a bar line of the song playing
	current *voice
	started bool
	done    atomic.Bool // the playlist ended

	// building
	buildMu   sync.Mutex   // guards ready and want
	ready     *built       // the song built ahead
	first     *built       // the first song built, kept ready for a restart (live)
	want      int          // the song the audio thread waits for, -1 none
	last      int          // the song taken last: the builder builds the one after it
	config    psalm.Config // the config songs are built with (taken when the playlist was made)
	wake      chan struct{}
	all       []*built // offline: every song, built up front
	once      sync.Once
	closeOnce sync.Once
	keepCh    chan kept     // songs that ended, their bindings and values to keep
	quit      chan struct{} // closed by Close: the builder stops (wake is never closed: the audio thread pokes it)
	kept      atomic.Int64  // counts what was kept (and presets loaded), for a song being built meanwhile
	stopped   chan struct{} // closed when the builder stopped
}

// AudioThreadOnly keeps the playlist on the audio thread of the patch (psalm.Parallel): its songs run
// within it, plugins and all
func (pl *Playlist) AudioThreadOnly() {}

// New creates a playlist playing songs in a patch and adds it to the patch. The first song is built
// at once. In a patch that plays through a sound card the next song is built in the background
// while a song plays, in an environment of its own (the rest of the program can build its own
// modules meanwhile); offline every song is built here, so a render is the same every time
func New(p *psalm.Psalm, cfg Config, songs ...Song) *Playlist {
	if len(songs) == 0 {
		panic("playlist: no songs")
	}
	if cfg.Tail <= 0 {
		cfg.Tail = 8
	}
	if cfg.FadeOut <= 0 {
		cfg.FadeOut = 1.5
	}
	pl := &Playlist{
		Module: psalm.NewModule(nil, []int{2}), host: p, cfg: cfg, songs: songs, live: p.Live(),
		off: make([]atomic.Bool, len(songs)), pending: 0, want: -1, last: -1, wake: make(chan struct{}, 1), keepCh: make(chan kept, 64), quit: make(chan struct{}),
		config: psalm.CurrentStackConfig(),
	}
	pl.SetSelf(pl)
	pl.queued.Store(-1)
	pl.playing.Store(-1)
	if pl.live {
		pl.ready = pl.build(0)
	} else {
		for i := range songs {
			pl.all = append(pl.all, pl.build(i))
		}
	}
	pl.AddTo(p)
	return pl
}

// build builds a song in a patch of its own: its modules belong to it, whatever other goroutines
// build meanwhile
func (pl *Playlist) build(i int) *built {
	sub := pl.host.NewSubWith(pl.config)
	var b Built
	sub.Within(func() { b = pl.songs[i].Build(sub) })
	if b.Out == nil {
		panic(fmt.Sprintf("playlist: song %q has nothing to hear (Built.Out)", pl.songs[i].Name))
	}
	sub.Out(b.Out)
	if b.Transport != nil {
		b.Transport.Form().Loop = false // the song ends with its last section
	}
	bl := &built{index: i, sub: sub, Built: b}
	if b.Panel != nil {
		bl.now = &songNow{index: i, panel: b.Panel}
		pl.apply(bl) // what was learned for the song the time before, its controls as they were (or a preset)
	}
	return bl
}

// apply gives a song built the bindings and values kept for it
func (pl *Playlist) apply(b *built) {
	if b.Panel == nil {
		return
	}
	name := pl.songs[b.index].Name
	if bs, ok := pl.bindings.Load(name); ok {
		b.Panel.SetBindings(bs.(map[string]panel.Binding))
	}
	if vs, ok := pl.values.Load(name); ok {
		b.Panel.Restore(vs.(map[string]float64))
	}
}

// kept is a song that ended, its bindings and values to keep (off the audio thread)
type kept struct {
	index int
	panel *panel.Panel
}

// keep keeps the bindings and values of a song that ended: in the background live (the builder
// does it), at once offline
func (pl *Playlist) keep(v *voice) {
	k := kept{index: v.index, panel: v.Panel}
	if pl.live {
		select {
		case pl.keepCh <- k:
			return
		default: // full (it never is): keep it here
		}
	}
	pl.store(k)
}

// store keeps the bindings and values of a song, and gives them to a copy of it built already
func (pl *Playlist) store(k kept) {
	name := pl.songs[k.index].Name
	pl.bindings.Store(name, k.panel.Bindings())
	pl.values.Store(name, k.panel.Snapshot())
	pl.kept.Add(1)
	pl.buildMu.Lock()
	for _, b := range []*built{pl.ready, pl.first} {
		if b != nil && b.index == k.index && b.Panel != k.panel {
			pl.apply(b)
		}
	}
	pl.buildMu.Unlock()
}

// builder builds the song that comes next, in the background
func (pl *Playlist) builder() {
	defer close(pl.stopped)
	for {
		select {
		case k := <-pl.keepCh:
			pl.store(k)
			continue
		case <-pl.quit:
			pl.storeWaiting() // what is left to keep
			return
		case <-pl.wake:
		}
	build:
		for {
			pl.buildMu.Lock()
			next := pl.want
			if next < 0 {
				next = pl.next(pl.last)
			}
			first := pl.firstOn()
			has := func(b *built, i int) bool { return b != nil && b.index == i }
			needNext := next >= 0 && !has(pl.ready, next) && !has(pl.first, next)
			needFirst := first >= 0 && !has(pl.first, first)
			pl.buildMu.Unlock()
			switch {
			case needNext: // the song due first
				b := pl.buildKept(next)
				pl.buildMu.Lock()
				pl.ready = b
				pl.buildMu.Unlock()
			case needFirst: // then the first song, for a restart
				b := pl.buildKept(first)
				pl.buildMu.Lock()
				pl.first = b
				pl.buildMu.Unlock()
			default:
				break build
			}
		}
	}
}

// storeWaiting keeps the songs waiting to be kept
func (pl *Playlist) storeWaiting() {
	for {
		select {
		case k := <-pl.keepCh:
			pl.store(k)
		default:
			return
		}
	}
}

// buildKept builds a song with what is kept for it, also what was kept while it was being built (a
// preset loaded, a song that ended)
func (pl *Playlist) buildKept(i int) *built {
	before := pl.kept.Load()
	b := pl.build(i)
	if pl.kept.Load() != before {
		pl.apply(b)
	}
	return b
}

// poke wakes the builder up
func (pl *Playlist) poke() {
	select {
	case pl.wake <- struct{}{}:
	default:
	}
}

// take returns a song built, nil while it isn't there yet (it is asked for)
func (pl *Playlist) take(i int) *built {
	if !pl.live {
		return pl.fresh(i)
	}
	if !pl.buildMu.TryLock() {
		return nil
	}
	var b *built
	switch {
	case pl.ready != nil && pl.ready.index == i:
		b, pl.ready = pl.ready, nil
	case pl.first != nil && pl.first.index == i: // the first song (a restart): the builder makes another
		b, pl.first = pl.first, nil
	default:
		pl.want = i
	}
	if b != nil {
		pl.want, pl.last = -1, i
	}
	pl.buildMu.Unlock()
	pl.poke()
	return b
}

// fresh returns an offline song, from its start (a song played again is restarted)
func (pl *Playlist) fresh(i int) *built {
	b := pl.all[i]
	b.sub.HoldClock(false)
	b.sub.Restart()
	return b
}

// next returns the song after one: the one asked for, else the next that is on (from the first
// again when the playlist loops), -1 for none
func (pl *Playlist) next(after int) int {
	if q := pl.queued.Load(); q >= 0 {
		return int(q)
	}
	n := len(pl.songs)
	for k := 1; k <= n; k++ {
		i := after + k
		if i >= n {
			if !pl.cfg.Loop {
				return -1
			}
			i -= n
		}
		if !pl.off[i].Load() {
			return i
		}
	}
	return -1
}

func (pl *Playlist) seconds(s float64) int64 {
	return int64(math.Round(s * pl.Config().SampleRate))
}

// fade is the gain of a song moving from one level to another over a number of samples, by an equal
// power curve: two songs fading over each other keep their loudness
type fade struct {
	from, to float64
	pos, len int64
}

// gain returns the gain a number of samples on
func (f *fade) gain(ahead int64) float64 {
	if f.len <= 0 || f.pos+ahead >= f.len {
		return f.to
	}
	x := float64(f.pos+ahead) / float64(f.len) * math.Pi / 2
	return f.from*math.Cos(x) + f.to*math.Sin(x)
}

func (f *fade) done() bool { return f.pos >= f.len }

// fadeTo sets a voice moving to a gain over a number of samples, from where it is
func (pl *Playlist) fadeTo(v *voice, to float64, samples int64) {
	v.fade = fade{from: v.fade.gain(0), to: to, len: max(1, samples)}
}

// fade sets a voice moving to a gain over some seconds
func (pl *Playlist) fade(v *voice, to, seconds float64) { pl.fadeTo(v, to, pl.seconds(seconds)) }

// glide is a tempo gliding from one to another over a number of samples
type glide struct {
	from, to float64
	pos, len int64
}

// bassCut is a high pass taking the low end of a song away, or giving it back, halfway a cross fade
type bassCut struct {
	filters [2]*biquad.Biquad
	pos     float64 // 0 is open (no cut), 1 the cut at its frequency
	target  float64
	at      int64 // the sample of the fade it starts moving
	hz      float64
}

// cutoff returns the frequency of the high pass at a position: 20 Hz open, hz cut
func (b *bassCut) cutoff() float64 { return 20 * math.Pow(b.hz/20, b.pos) }

// Synthesize plays the songs sounding into the output, and moves the playlist on
func (pl *Playlist) Synthesize() {
	if !pl.started {
		pl.started = true
		if pl.live {
			pl.once.Do(func() {
				pl.stopped = make(chan struct{})
				go pl.builder()
			})
		}
		switch q := pl.queued.Load(); { // the song asked for, else the first that is on
		case q >= 0:
			pl.pending = int(q)
		case pl.off[0].Load():
			pl.pending = pl.firstOn()
		}
	}
	buffer := int64(pl.Frames())
	out := pl.Output(0).Channels
	out.Clear()

	// a skip: the song playing fades out, the next starts now
	if pl.skip.Swap(false) && pl.current != nil && !pl.current.ended {
		cur := pl.current
		pl.end(cur)
		pl.fade(cur, 0, pl.cfg.FadeOut)
		cur.fading = true
		if !cur.handed {
			cur.handed = true
			pl.pending, pl.gapLeft = pl.next(cur.index), 0
		}
	}

	// songs reaching their end hold their clock and ring out (a song fading under the next one too):
	// a song with a transport when its transport ended, the others at their length
	for _, v := range pl.voices {
		if !v.ended && ((v.Transport != nil && v.Transport.Ended()) || (v.Transport == nil && v.length > 0 && v.elapsed >= v.length)) {
			pl.end(v)
		}
	}

	// the next song asked for early (a cross fade) but not in yet: the end of the song playing may
	// have moved (a section asked for, a repeat: it plays on, the next comes later), or another song
	// was tapped (that one comes in)
	if cur := pl.current; cur != nil && cur.handed && cur.early && !cur.ended && pl.pending >= 0 {
		if due, _ := pl.due(cur); !due {
			cur.handed, cur.early, pl.pending, pl.onBar = false, false, -1, false
		} else if q := pl.queued.Load(); q >= 0 && int(q) != pl.pending {
			pl.pending = int(q)
		}
	}

	// the song playing near its end: the next one is asked for, early for a cross fade
	if cur := pl.current; cur != nil && !cur.handed {
		if due, early := pl.due(cur); due {
			cur.handed, cur.early = true, early
			pl.pending = pl.next(cur.index)
			pl.gapLeft, pl.onBar = 0, early && pl.cfg.OnBar
			if pl.cfg.Crossfade == 0 {
				pl.gapLeft = pl.seconds(pl.cfg.Gap)
			}
		}
	}

	// the next song: when the gap is over (or on the bar line) and it is built
	if pl.pending >= 0 {
		delay, onTheBar := 0.0, true
		if pl.onBar {
			delay, onTheBar = pl.barLine(buffer)
		}
		switch {
		case pl.gapLeft > 0:
			pl.gapLeft -= buffer
		case !onTheBar:
		default:
			if b := pl.take(pl.pending); b != nil {
				onBar := pl.onBar
				pl.onBar = false
				pl.start(b) // the tempo is set (MatchTempo)
				if onBar {  // its first tick comes a tick after it starts: wait the rest
					b.sub.DelayStart(max(0, delay-b.sub.SamplesPerTick()))
				}
			}
		}
	}

	// every song sounding, at its gain
	kept := pl.voices[:0]
	for _, v := range pl.voices {
		pl.sound(v, out)
		if !v.finished {
			kept = append(kept, v)
		}
	}
	clear(pl.voices[len(kept):])
	pl.voices = kept
	pl.done.Store(pl.pending < 0 && len(pl.voices) == 0)

	if cur := pl.current; cur != nil && !cur.ended {
		pl.playing.Store(int32(cur.index))
		pl.prog.Store(math.Float64bits(pl.progress(cur)))
	} else {
		pl.playing.Store(-1)
	}
}

// due tells whether the next song is due after a song: when it ended, or (with a cross fade) when
// its end is less than the cross fade away; early is the latter
func (pl *Playlist) due(v *voice) (due, early bool) {
	if v.ended {
		return true, false
	}
	if pl.cfg.Crossfade <= 0 {
		return false, false
	}
	if v.Transport != nil {
		beats, known := v.Transport.BeatsLeft()
		return known && beats*60/v.sub.Env().BPM() <= pl.cfg.Crossfade, true
	}
	return v.length > 0 && v.elapsed >= v.length-pl.seconds(pl.cfg.Crossfade), true
}

// barLine tells whether the song playing reaches the first bar of a phrase within the coming buffer,
// and how many samples into it its first tick comes (the next song's first tick then comes there,
// sample exact); a song that ended (or none) doesn't hold the next one up
func (pl *Playlist) barLine(buffer int64) (float64, bool) {
	cur := pl.current
	if cur == nil || cur.ended {
		return 0, true
	}
	bpb := pl.cfg.BeatsPerBar
	if cur.Transport != nil {
		bpb = cur.Transport.Form().BeatsPerBar
	}
	if bpb <= 0 {
		bpb = 4
	}
	phrase := float64(max(1, pl.cfg.Phrase))
	every := int64(math.Round(phrase * bpb * float64(cur.sub.Config().PPQ))) // ticks between two phrase starts
	ticks := cur.sub.Ticks()                                                 // the positions 0 to ticks-1 came
	next := (ticks + every - 1) / every * every                              // the first phrase start to come
	samples := cur.sub.SamplesUntil(next)
	if samples >= float64(buffer) {
		return 0, false
	}
	return samples, true
}

// progress returns how far a song is (0-1): a song with a transport by what it played and what is
// left (the sections skipped or repeated count; while the end isn't known, a section asked for or
// repeating, it stays where it was), the others by their length
func (pl *Playlist) progress(v *voice) float64 {
	if v.Transport != nil {
		if beats, known := v.Transport.BeatsLeft(); known {
			left := beats * 60 / v.sub.Env().BPM() * pl.Config().SampleRate
			v.progress = float64(v.elapsed) / max(1, float64(v.elapsed)+left)
		}
		return v.progress
	}
	if v.length > 0 {
		return min(1, float64(v.elapsed)/float64(v.length))
	}
	return 0
}

// firstOn returns the first song that is on, -1 for none
func (pl *Playlist) firstOn() int {
	for i := range pl.songs {
		if !pl.off[i].Load() {
			return i
		}
	}
	return -1
}

// start starts a song built: it fades in over the cross fade (at once without), the song before
// fades out over it
func (pl *Playlist) start(b *built) {
	pl.queued.CompareAndSwap(int32(b.index), -1)
	pl.pending = -1
	for _, other := range pl.voices { // the same song again (offline it is the same patch): from its start
		if other.sub == b.sub {
			other.finished = true
		}
	}
	kept := pl.voices[:0]
	for _, other := range pl.voices {
		if !other.finished {
			kept = append(kept, other)
		}
	}
	pl.voices = kept
	if pl.current != nil && pl.current.sub == b.sub {
		pl.current = nil
	}
	v := &voice{built: b, length: pl.seconds(b.Length), fade: fade{from: 1, to: 1}}
	if prev := pl.current; prev != nil && pl.cfg.Crossfade > 0 && !prev.fading {
		n := pl.seconds(pl.cfg.Crossfade)
		v.fade = fade{from: 0, to: 1, len: n}
		pl.fadeTo(prev, 0, n)
		prev.fading = true
		if pl.cfg.MatchTempo { // the next song at the tempo of the song playing, gliding to its own
			env := b.sub.Env()
			if from, own := prev.sub.Env().BPM(), env.BPM(); from != own {
				env.SetBPM(from)
				v.tempo = &glide{from: from, to: own, len: n}
			}
		}
		if pl.cfg.BassSwap { // halfway: the low end goes over from the song playing to the next
			hz := pl.cfg.BassSwapAt
			if hz <= 0 {
				hz = 180
			}
			sr := pl.Config().SampleRate
			newCut := func(pos, target float64) *bassCut {
				b := &bassCut{pos: pos, target: target, at: n / 2, hz: hz}
				for c := range b.filters {
					b.filters[c] = biquad.New(biquad.HighPass, b.cutoff(), 0.707, 0, sr)
				}
				return b
			}
			v.bass = newCut(1, 0)
			prev.bass = newCut(0, 1)
		}
	}
	pl.voices = append(pl.voices, v)
	pl.current = v
	pl.playing.Store(int32(b.index))
	if tr := b.Transport; tr != nil { // the section controls steer it
		tr.SetRepeat(pl.sectionRepeat.Load()).SetJump(arrange.JumpAt(pl.sectionJump.Load()))
	}
	pl.sections.Store(b.Transport)
	pl.panel.Store(b.now) // nil for a song without a panel
}

// end ends a song: its clock holds, what sounds rings out
func (pl *Playlist) end(v *voice) {
	if !v.ended {
		v.ended = true
		v.sub.HoldClock(true)
		if v.Transport != nil {
			pl.sections.CompareAndSwap(v.Transport, nil)
		}
		if v.Panel != nil {
			if now := pl.panel.Load(); now != nil && now.panel == v.Panel {
				pl.panel.CompareAndSwap(now, nil)
			}
			pl.keep(v)
		}
	}
}

// sound runs a song for a buffer and adds it to the output at its gain; a song that rang out (or
// faded away) is finished
func (pl *Playlist) sound(v *voice, out psalm.Channels) {
	buffer := int64(len(out[0]))
	if g := v.tempo; g != nil { // gliding to its own tempo
		g.pos += buffer
		if g.pos >= g.len {
			v.sub.Env().SetBPM(g.to)
			v.tempo = nil
		} else {
			v.sub.Env().SetBPM(g.from + (g.to-g.from)*float64(g.pos)/float64(g.len))
		}
	}
	v.sub.ResetRun()
	v.sub.Run()
	in := v.sub.Output(0).Channels
	b := v.bass
	if b != nil && v.fade.pos >= b.at && b.pos != b.target { // the swap: over a quarter of a second
		step := float64(buffer) / float64(pl.seconds(0.25))
		if b.target > b.pos {
			b.pos = min(b.target, b.pos+step)
		} else {
			b.pos = max(b.target, b.pos-step)
		}
		for _, f := range b.filters {
			f.SetFrequency(b.cutoff())
		}
	}
	if b != nil && b.pos == 0 && b.target == 0 { // open again: no filter
		v.bass, b = nil, nil
	}
	loud := false
	for i := range out[0] {
		g := v.fade.gain(int64(i))
		for c := range out {
			x := in[c%len(in)][i]
			if b != nil {
				x = float32(b.filters[c%2].Process(float64(x)))
			}
			if x > 1e-5 || x < -1e-5 {
				loud = true
			}
			out[c][i] += x * float32(g)
		}
	}
	v.fade.pos += buffer
	v.elapsed += buffer
	if !v.ended {
		return
	}
	v.ringing += buffer
	if loud {
		v.quiet = 0
	} else {
		v.quiet += buffer
	}
	switch {
	case v.fading && v.fade.done() && v.fade.to == 0:
		v.finished = true
	case v.quiet >= pl.seconds(0.5): // rung out
		v.finished = true
	case !v.fading && v.ringing >= pl.seconds(pl.cfg.Tail):
		pl.fade(v, 0, 0.5)
		v.fading = true
	}
}

// Restart goes back to the start of the playlist (psalm.Restarter, from Psalm.Restart): the first
// song that is on plays from its start at once, the song playing fades out quickly (a song asked
// for next is forgotten). Live the first song is kept built for it, so it starts right away
func (pl *Playlist) Restart() {
	first := pl.firstOn()
	if first < 0 {
		return
	}
	pl.queued.Store(-1)
	pl.gapLeft = 0
	cur := pl.current
	if cur != nil && !cur.ended && cur.index == first && !cur.fading {
		// the first song playing: from its start, in place
		cur.sub.Restart()
		cur.elapsed, cur.handed = 0, false
		pl.pending = -1
		for _, v := range pl.voices { // a next song cross fading in already: gone
			if v != cur {
				pl.fade(v, 0, restartFade)
				v.fading = true
				pl.end(v)
			}
		}
		return
	}
	for _, v := range pl.voices {
		if !v.fading {
			pl.end(v)
			pl.fade(v, 0, restartFade)
			v.fading, v.handed = true, true
		}
	}
	pl.current = nil
	pl.pending = first
}

// restartFade is how fast the songs sounding fade away on a restart: quick, without a click
const restartFade = 0.08

// Queue asks for a song to play next (when the song playing ends, or now with Skip); -1 takes
// the request back
func (pl *Playlist) Queue(i int) *Playlist {
	if i >= -1 && i < len(pl.songs) {
		pl.queued.Store(int32(i))
		pl.poke()
	}
	return pl
}

// QueueSong asks for a song by name, it panics on a name the playlist doesn't have
func (pl *Playlist) QueueSong(name string) *Playlist {
	for i, s := range pl.songs {
		if s.Name == name {
			return pl.Queue(i)
		}
	}
	panic(fmt.Sprintf("playlist: no song %q", name))
}

// Skip ends the song playing: it fades out (Config.FadeOut) and the next starts at once
func (pl *Playlist) Skip() { pl.skip.Store(true) }

// SetEnabled switches a song on or off: a song that is off is passed over (it plays when asked for)
func (pl *Playlist) SetEnabled(i int, on bool) *Playlist {
	if i >= 0 && i < len(pl.songs) {
		pl.off[i].Store(!on)
		pl.poke()
	}
	return pl
}

// Playing returns the song playing and how far it is (0-1, 0 for a song without a length), -1 for
// none
func (pl *Playlist) Playing() (int, float64) {
	i := int(pl.playing.Load())
	if i < 0 {
		return -1, 0
	}
	return i, math.Float64frombits(pl.prog.Load())
}

// Done tells whether the playlist ended: the last song played and rang out (never when it loops)
func (pl *Playlist) Done() bool { return pl.done.Load() }

// Duration returns the seconds the songs that are on play one after the other, offline (where
// every song is built): their lengths and the gaps, less the cross fades; the last song's tail is
// not in it. Live it is 0
func (pl *Playlist) Duration() float64 {
	if pl.live {
		return 0
	}
	total, n := 0.0, 0
	for i, b := range pl.all {
		if !pl.off[i].Load() {
			total += b.Length
			n++
		}
	}
	if n > 1 {
		if pl.cfg.Crossfade > 0 {
			total -= float64(n-1) * pl.cfg.Crossfade
		} else {
			total += float64(n-1) * pl.cfg.Gap
		}
	}
	return total
}

// Names returns the names of the songs
func (pl *Playlist) Names() []string {
	names := make([]string, len(pl.songs))
	for i, s := range pl.songs {
		names[i] = s.Name
	}
	return names
}

// Close stops building songs in the background; it returns once a song being built is done
func (pl *Playlist) Close() {
	pl.once.Do(func() {}) // never start the builder after this
	pl.closeOnce.Do(func() {
		close(pl.quit)
		if pl.stopped == nil { // no builder: keep what is waiting here
			pl.storeWaiting()
		}
	})
	if pl.stopped != nil {
		<-pl.stopped
	}
}

// the playlist as a cue list on a panel (panel.Cuer)

func (pl *Playlist) CueNames() []string { return pl.Names() }

func (pl *Playlist) CueState() panel.CueState {
	i, p := pl.Playing()
	st := panel.CueState{Playing: i, Progress: p, Queued: int(pl.queued.Load()), Enabled: make([]bool, len(pl.songs))}
	for k := range pl.off {
		st.Enabled[k] = !pl.off[k].Load()
	}
	return st
}

func (pl *Playlist) QueueCue(i int)           { pl.Queue(i) }
func (pl *Playlist) EnableCue(i int, on bool) { pl.SetEnabled(i, on) }

// Controls puts the playlist on a panel: a tile per song (tap one to play it next, its dot to
// switch it off; the song playing shows how far it is; every tile is a button "<name>/<song>" a
// MIDI pad can play) and a Next button ("<name> next") skipping to the next song
func (pl *Playlist) Controls(ctl *panel.Panel, name string) *Playlist {
	ctl.Cues(name, pl)
	ctl.Button(name+" next", pl.Skip, panel.Label("Next"))
	return pl
}

// sections shows the sections of the song playing as a cue list on a panel (panel.Cuer)
type sections struct{ pl *Playlist }

func (c sections) CueNames() []string {
	if tr := c.pl.sections.Load(); tr != nil {
		return tr.Sections()
	}
	return nil
}

func (c sections) CueState() panel.CueState {
	st := panel.CueState{Playing: -1, Queued: -1}
	tr := c.pl.sections.Load()
	if tr == nil {
		return st
	}
	playing, progress := tr.Playing()
	queued := tr.Queued()
	for i, name := range tr.Sections() {
		if name == playing {
			st.Playing, st.Progress = i, progress
		}
		if name == queued {
			st.Queued = i
		}
		st.Enabled = append(st.Enabled, tr.Enabled(name))
	}
	return st
}

func (c sections) QueueCue(i int) {
	if tr := c.pl.sections.Load(); tr != nil {
		if names := tr.Sections(); i < 0 {
			tr.Queue("")
		} else if i < len(names) {
			tr.Queue(names[i])
		}
	}
}

func (c sections) EnableCue(i int, on bool) {
	if tr := c.pl.sections.Load(); tr != nil {
		if names := tr.Sections(); i >= 0 && i < len(names) {
			tr.SetEnabled(names[i], on)
		}
	}
}

// SetSectionRepeat makes the section playing repeat, in the song playing and in the songs after it
func (pl *Playlist) SetSectionRepeat(on bool) *Playlist {
	pl.sectionRepeat.Store(on)
	if tr := pl.sections.Load(); tr != nil {
		tr.SetRepeat(on)
	}
	return pl
}

// SetSectionJump sets when a section asked for starts, in the song playing and the songs after it
func (pl *Playlist) SetSectionJump(at arrange.JumpAt) *Playlist {
	pl.sectionJump.Store(int32(at))
	if tr := pl.sections.Load(); tr != nil {
		tr.SetJump(at)
	}
	return pl
}

// PartControls puts the parts of the song playing on a panel (songs built with a Transport, whose
// form has the parts): a tile per part, changing with the song; tap one to switch the part off or on,
// the parts playing in the section light up (arrange.Form.PartControls for one song). The tiles'
// buttons are named by position ("<name>/1", ...) for MIDI pads. A song played again is built again:
// its parts start on, as written
func (pl *Playlist) PartControls(ctl *panel.Panel, name string) *Playlist {
	ctl.Cues(name, arrangeui.PartCues(func() *arrange.Form {
		if tr := pl.sections.Load(); tr != nil {
			return tr.Form()
		}
		return nil
	}), panel.CueSlots(sectionSlots), panel.CueToggles())
	return pl
}

// Sections returns the transport of the song playing (a song with a transport), nil for none
func (pl *Playlist) Sections() *arrange.Transport { return pl.sections.Load() }

// sectionSlots is how many section tiles have a button of their own for MIDI
const sectionSlots = 16

// SectionControls puts the sections of the song playing on a panel (songs built with a
// Transport): a tile per section, changing with the song (tap one to play it next, its dot to
// switch it off), Repeat and Jump at, like a transport's Controls (arrange). The tiles' buttons are
// named by position ("<name>/1", "<name>/2", ...) for MIDI pads; which sections are on is not in
// presets (every song has its own), Repeat and Jump at are, and count for every song
func (pl *Playlist) SectionControls(ctl *panel.Panel, name string) *Playlist {
	ctl.Cues(name, sections{pl}, panel.CueSlots(sectionSlots))
	ctl.Toggle(name+" repeat", panel.Func(func(v float64) { pl.SetSectionRepeat(v >= 0.5) }), panel.Label("Repeat"))
	ctl.Select(name+" jump", []string{"section end", "next bar"}, func(i int) { pl.SetSectionJump(arrange.JumpAt(i)) },
		panel.Label("Jump at"))
	return pl
}

// songPanel mounts the panel of the song playing (panel.Mounter)
type songPanel struct{ pl *Playlist }

func (m songPanel) Mounted() *panel.Panel {
	if now := m.pl.panel.Load(); now != nil {
		return now.panel
	}
	return nil
}

// songNow is the song playing with a panel
type songNow struct {
	index int
	panel *panel.Panel
}

// SnapshotMount gives the values of the controls of every song, as "<song>/<control>": of the song
// playing as they are now, of the others as they were when they played (or were loaded); songs that
// didn't play yet are left out (panel.MountKeeper: they are in the presets of the playlist's panel)
func (m songPanel) SnapshotMount() map[string]float64 {
	values := map[string]float64{}
	now := m.pl.panel.Load()
	m.pl.values.Range(func(k, v any) bool {
		for key, x := range v.(map[string]float64) {
			values[k.(string)+"/"+key] = x
		}
		return true
	})
	if now != nil {
		name := m.pl.songs[now.index].Name
		for key := range values { // the song playing: as it is now
			if strings.HasPrefix(key, name+"/") {
				delete(values, key)
			}
		}
		for key, x := range now.panel.Snapshot() {
			values[name+"/"+key] = x
		}
	}
	return values
}

// RestoreMount sets the controls of the songs: the song playing at once, the songs built already
// (ahead, or every one offline) too, the others when they are built (panel.MountKeeper). It runs on
// the goroutine loading the preset, never on the audio thread
func (m songPanel) RestoreMount(values map[string]float64) {
	per := map[string]map[string]float64{}
	for _, s := range m.pl.songs {
		prefix := s.Name + "/"
		for key, x := range values {
			if rest, ok := strings.CutPrefix(key, prefix); ok {
				if per[s.Name] == nil {
					per[s.Name] = map[string]float64{}
				}
				per[s.Name][rest] = x
			}
		}
	}
	now := m.pl.panel.Load()
	for name, vs := range per {
		m.pl.values.Store(name, vs)
		if now != nil && m.pl.songs[now.index].Name == name {
			now.panel.Restore(vs)
		}
	}
	m.pl.kept.Add(1) // a song being built now gets them too
	m.pl.buildMu.Lock()
	builtAlready := append([]*built{m.pl.ready, m.pl.first}, m.pl.all...)
	m.pl.buildMu.Unlock()
	for _, b := range builtAlready {
		if b != nil && (now == nil || b.Panel != now.panel) {
			m.pl.apply(b)
		}
	}
}

// BindingsMount gives what MIDI learn bound on the controls of every song, as "<song>/<control>":
// of the song playing as they are now, of the others as they were kept (panel.MountBinder: they are
// in the bindings of the playlist's panel, KeepBindings saves them)
func (m songPanel) BindingsMount() map[string]panel.Binding {
	bs := map[string]panel.Binding{}
	m.pl.bindings.Range(func(k, v any) bool {
		for key, b := range v.(map[string]panel.Binding) {
			bs[k.(string)+"/"+key] = b
		}
		return true
	})
	if now := m.pl.panel.Load(); now != nil {
		name := m.pl.songs[now.index].Name
		for key := range bs {
			if strings.HasPrefix(key, name+"/") {
				delete(bs, key)
			}
		}
		for key, b := range now.panel.Bindings() {
			bs[name+"/"+key] = b
		}
	}
	return bs
}

// SetBindingsMount binds the controls of every song: the song playing at once, the songs built
// already too, the others when they are built (panel.MountBinder, from LoadBindings)
func (m songPanel) SetBindingsMount(bs map[string]panel.Binding) {
	now := m.pl.panel.Load()
	for _, s := range m.pl.songs {
		mine := map[string]panel.Binding{}
		for key, b := range bs {
			if rest, ok := strings.CutPrefix(key, s.Name+"/"); ok {
				mine[rest] = b
			}
		}
		m.pl.bindings.Store(s.Name, mine)
		if now != nil && m.pl.songs[now.index].Name == s.Name {
			now.panel.SetBindings(mine)
		}
	}
	m.pl.kept.Add(1) // a song being built now gets them too
	m.pl.buildMu.Lock()
	builtAlready := append([]*built{m.pl.ready, m.pl.first}, m.pl.all...)
	m.pl.buildMu.Unlock()
	for _, b := range builtAlready {
		if b != nil && b.Panel != nil && (now == nil || b.Panel != now.panel) {
			if bs, ok := m.pl.bindings.Load(m.pl.songs[b.index].Name); ok {
				b.Panel.SetBindings(bs.(map[string]panel.Binding))
			}
		}
	}
}

// SongPanel returns the panel of the song playing (a song built with a Panel), nil for none
func (pl *Playlist) SongPanel() *panel.Panel { return songPanel{pl}.Mounted() }

// SongControls shows the controls of the song playing on a panel (songs built with a Panel): its
// panel, as on its own page, changing with the song; the heading is the title of the song's panel.
// The control changes and notes of MIDI reach it, MIDI learn binds its controls (kept for the song)
func (pl *Playlist) SongControls(ctl *panel.Panel, name string) *Playlist {
	ctl.Mount(name, songPanel{pl})
	return pl
}
