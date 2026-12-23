// Package page is the editor of a roll (modules/controls/panel/noteroll) on a panel: the plugin
// with its script and style, and Add. The roll itself needs no panel.
package page

import (
	_ "embed"

	"github.com/almerlucke/psalm/modules/controls/panel"
	"github.com/almerlucke/psalm/modules/controls/panel/noteroll"
)

//go:embed noteroll.js
var script string

//go:embed noteroll.css
var styles string

// Plugin is the plugin (Add uses it)
var Plugin = panel.Plugin{Name: "noteroll", JS: script, CSS: styles}

// Kind is the kind of its controls
const Kind panel.Kind = "noteroll"

// Add adds the editor of a roll to a panel (and the plugin to its page)
func Add(ctl *panel.Panel, name string, roll *noteroll.Roll) *panel.Param {
	ctl.Use(Plugin)
	return ctl.Custom(Kind, name, nil, panel.NoDefault(),
		panel.Live(roll.View),
		panel.OnMessage(roll.Message))
}
