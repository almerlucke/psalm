// Package script is the Script module of the patchbay, which moved to modules/patchbay/script: this keeps the names it had here.
// The budgets (CallBudget, StartBudget, RenderBudget) are copies: what is written to them counts when the ones in modules/patchbay/script are left alone.
package script

import (
	"time"

	s "github.com/almerlucke/psalm/modules/patchbay/script"
)

type (
	Gen          = s.Gen
	HeldNote     = s.HeldNote
	Piece        = s.Piece
	RenderedNote = s.RenderedNote
	Runtime      = s.Runtime
	Script       = s.Script
	Shaper       = s.Shaper
)

const (
	Help = s.Help
)

var (
	CallBudget   = s.CallBudget
	Code         = s.Code
	Compile      = s.Compile
	Kind         = s.Kind
	New          = s.New
	NewRuntime   = s.NewRuntime
	Presets      = s.Presets
	RenderBudget = s.RenderBudget
	RenderScript = s.RenderScript
	StartBudget  = s.StartBudget
)

func init() {
	s.LegacyBudgets = func() (start, call, render time.Duration) { return StartBudget, CallBudget, RenderBudget }
}
