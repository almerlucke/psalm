package generators

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/patchbay"
)

// --- automation: lanes drawn over the bars of the song ---

// AutomationLanes is how many lanes an automation module has, by its preset
var AutomationLanes = map[string]int{"2 lanes": 2, "4 lanes": 4, "8 lanes": 8, "16 lanes": 16}

// AutomationPresets are the presets of automation modules
var AutomationPresets = []string{"4 lanes", "2 lanes", "8 lanes", "16 lanes"}

// Automation moves lanes drawn over the bars of the song: every lane is a line of points, each with a shape to the next, and a mod output of its own (0-1: a
// mod cable moves a setting over its range). They are drawn and edited on the page, in the lanes at the bottom of the patch, or typed. Without a song the lanes
// go round over a number of bars
type Automation struct {
	*psalm.Module
	song  *Song
	count int
	lanes atomic.Pointer[[]patchbay.LaneData]
	bars  atomic.Uint64 // the bars of a round without a song (float bits)
	vals  []patchbay.AtomicFloat
	x     patchbay.AtomicFloat // where it is, in bars from the start of the song
	rate  patchbay.AtomicFloat // bars a second
	live  atomic.Bool          // the song is playing (it has not ended)

	// recording: the lane armed (-1 none) keeps its value for the cable while the setting it moves is played by hand (the recorder writes what is played into it)
	rec     atomic.Int32
	frozen  patchbay.AtomicFloat // what the armed lane's cable has
	shown   patchbay.AtomicFloat // what the page shows of the armed lane: what is being played
	writing atomic.Bool          // a move is being written
}

// NewAutomation returns an automation module with a number of lanes, each without points
func NewAutomation(count int) *Automation {
	a := &Automation{Module: psalm.NewControl(), count: count, vals: make([]patchbay.AtomicFloat, count)}
	a.SetSelf(a)
	a.rec.Store(-1)
	a.song = SongOf(a.Env())
	a.bars.Store(math.Float64bits(16))
	empty := make([]patchbay.LaneData, count)
	for i := range empty {
		empty[i] = patchbay.LaneData{Name: fmt.Sprintf("lane %d", i+1), Points: []patchbay.Point{}}
	}
	a.lanes.Store(&empty)
	return a
}

// SetLanes sets the lanes typed (from any goroutine); a lane more than the module has is left out, one fewer stays empty
func (a *Automation) SetLanes(text string) error {
	lanes, err := patchbay.ParseLanes(text)
	if err != nil {
		return err
	}
	for len(lanes) < a.count {
		lanes = append(lanes, patchbay.LaneData{Name: fmt.Sprintf("lane %d", len(lanes)+1), Points: []patchbay.Point{}})
	}
	lanes = lanes[:a.count]
	a.lanes.Store(&lanes)
	return nil
}

// SetBars sets the bars of a round without a song, typed
func (a *Automation) SetBars(text string) error {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || v < 1 || v > 4096 {
		return fmt.Errorf("%q: a number of bars, 1 to 4096", strings.TrimSpace(text))
	}
	a.bars.Store(math.Float64bits(v))
	return nil
}

// Lanes are its lanes now
func (a *Automation) Lanes() []patchbay.LaneData { return *a.lanes.Load() }

// Value is what a lane is at, 0-1 (what the cable moves its setting to): an armed lane stays where it was when armed, the setting is played by hand
func (a *Automation) Value(lane int) float64 {
	if lane < 0 || lane >= a.count {
		return 0
	}
	if int(a.rec.Load()) == lane {
		return max(0, min(a.frozen.Load(), 1))
	}
	return max(0, min(a.vals[lane].Load(), 1))
}

// SetRecord arms a lane to record (-1: none): its cable stops moving its setting
func (a *Automation) SetRecord(lane int) {
	if lane < 0 || lane >= a.count {
		a.rec.Store(-1)
		a.writing.Store(false)
		return
	}
	a.frozen.Store(a.vals[lane].Load())
	a.shown.Store(a.vals[lane].Load())
	a.writing.Store(false)
	a.rec.Store(int32(lane))
}

// Armed is the lane armed to record, -1 for none
func (a *Automation) Armed() int { return int(a.rec.Load()) }

// CtrlTick moves the lanes with the song
func (a *Automation) CtrlTick(tick psalm.CtrlTick) {
	ppq := float64(a.Config().PPQ)
	beatsPerBar := 4.0
	var x float64
	if tr := a.song.Transport(); tr != nil {
		if bpb := tr.Form().BeatsPerBar; bpb > 0 {
			beatsPerBar = bpb
		}
		pos, _ := a.song.At(tick, a.Config().PPQ)
		x = float64(pos.Section.StartBar) + max(0, min(pos.Progress, 1))*float64(pos.Section.Bars)
		a.live.Store(!pos.Ended)
		if pos.Ended {
			x = float64(tr.Form().Bars())
		}
	} else {
		bars := math.Float64frombits(a.bars.Load())
		x = math.Mod(float64(tick.TickTimestamp)/ppq/beatsPerBar, bars)
		a.live.Store(true)
	}
	a.x.Store(x)
	a.rate.Store(a.BPM() / 60 / beatsPerBar)
	for i, l := range *a.lanes.Load() {
		a.vals[i].Store(l.At(x))
	}
}

// View is the lanes as the page draws them (from any goroutine)
func (a *Automation) View() *patchbay.LanesView {
	v := &patchbay.LanesView{Lanes: a.Lanes(), Length: math.Float64frombits(a.bars.Load()), Targets: make([]string, a.count)}
	h := &patchbay.LaneHead{X: math.Round(a.x.Load()*1000) / 1000, Rate: a.rate.Load(), Live: a.live.Load(), Values: make([]float64, a.count), Armed: a.Armed(), Writing: a.writing.Load()}
	for i := range h.Values {
		h.Values[i] = math.Round(a.Value(i)*1000) / 1000
	}
	if h.Armed >= 0 { // what is played, as it is played
		h.Values[h.Armed] = math.Round(max(0, min(a.shown.Load(), 1))*1000) / 1000
	}
	v.Head = h
	if tr := a.song.Transport(); tr != nil {
		v.Length = float64(tr.Form().Bars())
		for _, s := range tr.Form().Sections {
			v.Sections = append(v.Sections, patchbay.SectionView{Name: s.Name, Start: s.StartBar, Bars: s.Bars})
		}
	}
	return v
}

// AutomationHelp is what to know to type the lanes
const AutomationHelp = "a line each lane: its name, a colon, then points by commas, each a position in bars from the start (0) and a value 0 to 1 and perhaps how it goes on to the next point: `Cutoff: 0 0.2, 6 0.8 smooth, 12 0.5 step` (lin, smooth, step, exp)\n" +
	"the lanes follow the song (a song module): a position is in the bars of its form; without a song they go round over the bars below\n" +
	"drawn on the page too: the Lanes button in the bar above the patch (click adds a point, drag moves it, double-click changes its shape, Delete takes it away)\n" +
	"every lane has a mod output (0 to 1): a mod cable to any setting moves it over its range\n" +
	"Ctrl+Enter (or Run) takes them"

// automationKind is the kind of automation modules: a mod output for every lane
func automationKind() patchbay.Kind {
	return patchbay.Kind{Name: "automation", Group: "Song", Presets: AutomationPresets, Outs: []patchbay.Port{{Name: "lane 1", Type: patchbay.Mod}},
		Make: func(preset string) (*patchbay.Made, error) {
			n, ok := AutomationLanes[preset]
			if !ok {
				n = 4
			}
			a := NewAutomation(n)
			outs := make([]patchbay.Port, n)
			for i := range outs {
				outs[i] = patchbay.Port{Name: fmt.Sprintf("lane %d", i+1), Type: patchbay.Mod, Index: i}
			}
			return &patchbay.Made{Module: a, Outs: outs,
				Texts: []patchbay.Text{
					{Key: "lanes", Label: "lanes", Value: patchbay.FormatLanes(a.Lanes()), Lines: 8, Help: AutomationHelp},
					{Key: "bars", Label: "bars (without a song)", Value: "16"},
				},
				SetText: func(key, v string) error {
					if key == "bars" {
						return a.SetBars(v)
					}
					return a.SetLanes(v)
				},
				Mod:   func(out int) func() float64 { return func() float64 { return a.Value(out) } },
				Lanes: func() *patchbay.LanesView { return a.View() },
			}, nil
		}}
}

// Recording is what a recorder of a performance (a lane written as a setting moves) reads and writes of the automation
type Recording struct{ a *Automation }

// Record returns the handle a recorder uses
func (a *Automation) Record() Recording { return Recording{a} }

// Live tells whether the song is playing (it has not ended)
func (r Recording) Live() bool { return r.a.live.Load() }

// Position is where the song is, in bars from the start
func (r Recording) Position() float64 { return r.a.x.Load() }

// Rate is the bars a second
func (r Recording) Rate() float64 { return r.a.rate.Load() }

// SetWriting says whether a move is being written
func (r Recording) SetWriting(on bool) { r.a.writing.Store(on) }

// Show sets what the page shows of the armed lane
func (r Recording) Show(y float64) { r.a.shown.Store(y) }
