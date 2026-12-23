package patchbay

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Lanes: the data of what an automation module draws over the bars of a song (a lane is a name and points), as it is typed, kept in a patch and drawn on a page. A module
// shows them through Made.Lanes.

// Point is a point of a lane: a position in bars from the start of the song, a value 0-1, and how the lane goes on from it to the next point
type Point struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Shape string  `json:"shape,omitempty"` // "" or "lin": a straight line; "smooth": eased; "step": stays until the next point; "exp": even steps per octave
}

// LaneData is a lane: a name and its points, from the first bar on
type LaneData struct {
	Name   string  `json:"name"`
	Points []Point `json:"points"`
}

// At is the value of a lane at a position in bars: the first value before the first point, the last after the last, 0 for a lane without points
func (l LaneData) At(x float64) float64 {
	p := l.Points
	if len(p) == 0 {
		return 0
	}
	if x <= p[0].X {
		return p[0].Y
	}
	last := p[len(p)-1]
	if x >= last.X {
		return last.Y
	}
	i := sort.Search(len(p), func(i int) bool { return p[i].X > x }) // the first point after x
	a, b := p[i-1], p[i]
	t := (x - a.X) / (b.X - a.X)
	switch a.Shape {
	case "step":
		return a.Y
	case "smooth":
		t = 0.5 - 0.5*math.Cos(math.Pi*t)
	case "exp":
		if a.Y > 0 && b.Y > 0 {
			return a.Y * math.Pow(b.Y/a.Y, t)
		}
	}
	return a.Y + (b.Y-a.Y)*t
}

// laneShapes are the shapes a point can have
var laneShapes = []string{"lin", "smooth", "step", "exp"}

// ParseLanes reads lanes typed, a line each: a name, a colon, then the points by commas, each a position in bars and a value 0-1 and perhaps how it goes
// on to the next ("Cutoff: 0 0.2, 6 0.8 smooth, 12 0.5 step"); a lane without points is a line of its name; blank lines and lines after # are left out
func ParseLanes(text string) ([]LaneData, error) {
	var out []LaneData
	for n, line := range strings.Split(text, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, rest, _ := strings.Cut(line, ":")
		lane := LaneData{Name: strings.TrimSpace(name), Points: []Point{}}
		for _, part := range strings.Split(rest, ",") {
			f := strings.Fields(part)
			if len(f) == 0 {
				continue
			}
			if len(f) < 2 || len(f) > 3 {
				return nil, fmt.Errorf("line %d: %q: a position, a value and perhaps a shape (6 0.8 smooth)", n+1, strings.TrimSpace(part))
			}
			x, errX := strconv.ParseFloat(f[0], 64)
			y, errY := strconv.ParseFloat(f[1], 64)
			if errX != nil || errY != nil || math.IsNaN(x+y) || math.IsInf(x+y, 0) {
				return nil, fmt.Errorf("line %d: %q: a position in bars and a value", n+1, strings.TrimSpace(part))
			}
			if x < 0 {
				return nil, fmt.Errorf("line %d: %q: a position of 0 (the start) or more", n+1, strings.TrimSpace(part))
			}
			pt := Point{X: x, Y: max(0, min(y, 1))}
			if len(f) == 3 {
				if !slicesContains(laneShapes, f[2]) {
					return nil, fmt.Errorf("line %d: %q: lin, smooth, step or exp", n+1, f[2])
				}
				if f[2] != "lin" {
					pt.Shape = f[2]
				}
			}
			lane.Points = append(lane.Points, pt)
		}
		sort.SliceStable(lane.Points, func(i, j int) bool { return lane.Points[i].X < lane.Points[j].X })
		out = append(out, lane)
	}
	return out, nil
}

func slicesContains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// FormatLanes writes lanes as ParseLanes reads them
func FormatLanes(lanes []LaneData) string {
	num := func(v float64, places int) string {
		return strconv.FormatFloat(math.Round(v*math.Pow10(places))/math.Pow10(places), 'f', -1, 64)
	}
	var b strings.Builder
	for _, l := range lanes {
		b.WriteString(strings.Join(strings.Fields(strings.NewReplacer(":", " ", ",", " ", "#", " ").Replace(l.Name)), " "))
		b.WriteString(":")
		for i, p := range l.Points {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(" " + num(p.X, 3) + " " + num(p.Y, 4))
			if p.Shape != "" && p.Shape != "lin" {
				b.WriteString(" " + p.Shape)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// LanesView is what the page draws of the lanes: the lanes over the bars of the song, and where it is
type LanesView struct {
	Lanes    []LaneData    `json:"lanes"`
	Length   float64       `json:"length"` // bars, the song's or the round's
	Sections []SectionView `json:"sections,omitempty"`
	Targets  []string      `json:"targets"` // what the mod cable of every lane moves ("" none): the module and its setting
	Head     *LaneHead     `json:"-"`       // where it is: it changes all the time, so the page gets it apart from the rest
}

// LaneHead is where the lanes are now
type LaneHead struct {
	X      float64   `json:"x"`      // bars from the start
	Rate   float64   `json:"rate"`   // bars a second
	Live   bool      `json:"live"`   // the song is playing
	Values []float64 `json:"values"` // of every lane
	Armed  int       `json:"armed"`  // the lane armed to record, -1 for none
	// Writing is true while a move is being written into the armed lane
	Writing bool `json:"writing"`
}

// SectionView is a section of the song on the ruler of the lanes
type SectionView struct {
	Name  string `json:"name"`
	Start int    `json:"start"`
	Bars  int    `json:"bars"`
}
