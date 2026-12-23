// Package page is the editor of a chord model (modules/controls/panel/chordmodel) on a panel: the
// plugin with its script and style, and Add. The model itself needs no panel.
package page

import (
	_ "embed"

	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/panel/chordmodel"
)

//go:embed chordmodel.js
var script string

//go:embed chordmodel.css
var styles string

// Plugin is the plugin (Add uses it)
var Plugin = panel.Plugin{Name: "chordmodel", JS: script, CSS: styles}

// Kind is the kind of its controls
const Kind panel.Kind = "chordmodel"

// Add adds the editor of a model to a panel (and the plugin to its page)
func Add(ctl *panel.Panel, name string, m *chordmodel.Module) *panel.Param {
	ctl.Use(Plugin)
	return ctl.Custom(Kind, name, nil, panel.NoDefault(),
		panel.Live(m.View),
		panel.OnMessage(m.Message))
}
