// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// corpus is a GUI for interactively testing the corpus CorpusEnv.
package main

import (
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/math32/vecint"
	"cogentcore.org/core/tree"
	"cogentcore.org/lab/table"
	"cogentcore.org/lab/tensorcore"
	"github.com/emer/envs/v2/corpus"
)

func main() {
	ss := &Sim{}
	ss.Config()
	ss.ConfigGUI()
}

// Sim holds the env and GUI elements.
type Sim struct {
	// InputSize is the size of the input.
	InputSize vecint.Vector2i

	// Env is the corpus env.
	Env corpus.CorpusEnv

	// Table records the env state for each Step.
	Table *table.Table `display:"-"`

	// tableView displays the Table.
	tableView *tensorcore.Table

	// form displays the Sim.
	form *core.Form
}

// Config configures the env.
func (ss *Sim) Config() {
	ss.InputSize = vecint.Vec2i(25, 25)
	ev := &ss.Env
	ev.Name = "Corpus"
	ev.Trial.Max = 1000
	// note: run from this directory, with the corpus file in the parent.
	ev.Config(false, "../cbt_valid_filt.json", 5, ss.InputSize, false, false, 0.1)
	ev.Init(0)

	ss.Table = table.New("Input")
	ss.Table.AddStringColumn("TrialName")
	ss.Table.AddFloat64Column("Input", ss.InputSize.Y, ss.InputSize.X)
	ss.Step() // need one in there
}

// Init initializes the env and resets the table.
func (ss *Sim) Init() {
	ss.Env.Init(0)
	ss.Table.SetNumRows(0)
	ss.Update()
}

// Step takes one step and records in table.
func (ss *Sim) Step() {
	ss.Env.Step()
	row := ss.Table.NumRows()
	ss.Table.SetNumRows(row + 1)
	ss.Table.Column("Input").SetRowTensor(ss.Env.State("Input"), row)
	ss.Table.Column("TrialName").SetString1D(ss.Env.String(), row)
	ss.Update()
}

// Update updates the display.
func (ss *Sim) Update() {
	if ss.tableView == nil {
		return
	}
	ss.form.Update()
	ss.tableView.Update()
}

// ConfigGUI configures the Cogent Core GUI and runs it.
func (ss *Sim) ConfigGUI() {
	b := core.NewBody("corpus").SetTitle("Corpus Env Test")
	sp := core.NewSplits(b)
	ss.form = core.NewForm(sp).SetStruct(ss)
	tb := core.NewTabs(sp)
	tf, _ := tb.NewTab("Table")
	ss.tableView = tensorcore.NewTable(tf).SetTable(ss.Table)
	tf, _ = tb.NewTab("Input")
	tensorcore.NewTensorGrid(tf).SetTensor(&ss.Env.Input)
	sp.SetSplits(.3, .7)

	b.AddTopBar(func(bar *core.Frame) {
		core.NewToolbar(bar).Maker(func(p *tree.Plan) {
			tree.Add(p, func(w *core.Button) {
				w.SetText("Init").SetIcon(icons.Update).SetTooltip("Init env")
				w.OnClick(func(e events.Event) { ss.Init() })
			})
			tree.Add(p, func(w *core.Button) {
				w.SetText("Step").SetIcon(icons.SkipNext).SetTooltip("Step env")
				w.OnClick(func(e events.Event) { ss.Step() })
			})
		})
	})
	b.RunMainWindow()
}
