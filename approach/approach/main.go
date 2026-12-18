// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// approach is a GUI for interactive testing of the Approach env.
package main

import (
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/styles"
	"cogentcore.org/core/tree"
	"cogentcore.org/lab/tensorcore"
	"github.com/emer/envs/v2/approach"
)

func main() {
	ss := &Sim{}
	ss.Config()
	ss.ConfigGUI()
}

// Sim holds the env and GUI elements.
type Sim struct {

	// the env item
	Env approach.Approach

	// state names for each grid
	GridNames []string `display:"-"`

	// the grids
	Grids []*tensorcore.TensorGrid `display:"-"`

	// form view of the env
	EnvForm *core.Form `display:"-"`
}

// Config configures the env.
func (ss *Sim) Config() {
	ss.Env.Defaults()
	ss.Env.Init(0)
	ss.Env.Step() // need one in there
	ss.GridNames = []string{"USs", "CSs", "Pos", "Drives", "US", "Rew", "CS", "Dist", "Time", "Action"}
}

// UpdateGrids updates the grid views from the current env state.
// The tensors are reset because Init re-creates them.
func (ss *Sim) UpdateGrids() {
	for i, nm := range ss.GridNames {
		tg := ss.Grids[i]
		tg.SetTensor(ss.Env.States[nm])
		if nm == "Rew" {
			tg.GridStyle.Range.SetMin(0).SetMax(1)
		}
		tg.Update()
	}
	if ss.EnvForm != nil {
		ss.EnvForm.Update()
	}
}

// Init initializes the env.
func (ss *Sim) Init() {
	ss.Env.Init(0)
	ss.Env.Step()
	ss.UpdateGrids()
}

// Step takes an auto-generated action and steps the env.
func (ss *Sim) Step() {
	act := ss.Env.ActGen()
	ss.Env.Action(ss.Env.Acts[act], nil)
	ss.Env.Step()
	ss.UpdateGrids()
}

// Action takes the given action (without stepping, as in the original).
func (ss *Sim) Action(act string) {
	ss.Env.Action(act, nil)
	ss.UpdateGrids()
}

// ConfigGUI configures the Cogent Core GUI and runs it.
func (ss *Sim) ConfigGUI() {
	b := core.NewBody("approach").SetTitle("Approach Env")
	b.AddTopBar(func(bar *core.Frame) {
		core.NewToolbar(bar).Maker(ss.MakeToolbar)
	})
	sp := core.NewSplits(b)
	ss.EnvForm = core.NewForm(sp).SetStruct(&ss.Env)

	gf := core.NewFrame(sp)
	gf.Styler(func(s *styles.Style) {
		s.Direction = styles.Column
		s.Overflow.Set(styles.OverflowAuto)
	})
	for _, nm := range ss.GridNames {
		core.NewText(gf).SetText(nm + ":")
		tg := tensorcore.NewTensorGrid(gf)
		tg.SetTensor(ss.Env.States[nm])
		if nm == "Rew" {
			tg.GridStyle.Range.SetMin(0).SetMax(1)
		}
		ss.Grids = append(ss.Grids, tg)
	}
	sp.SetSplits(.3, .7)
	b.RunMainWindow()
}

// MakeToolbar makes the toolbar.
func (ss *Sim) MakeToolbar(p *tree.Plan) {
	tree.Add(p, func(w *core.Button) {
		w.SetText("Init").SetIcon(icons.ClearAll).SetTooltip("Init env").
			OnClick(func(e events.Event) { ss.Init() })
	})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Step").SetIcon(icons.SkipNext).
			SetTooltip("Take an auto-generated action and step the env").
			OnClick(func(e events.Event) { ss.Step() })
	})
	tree.Add(p, func(w *core.Separator) {})
	acts := []struct {
		name string
		icon icons.Icon
		tip  string
	}{
		{"Forward", icons.KeyboardArrowUp, "Step forward"},
		{"Left", icons.KeyboardArrowLeft, "Rotate left"},
		{"Right", icons.KeyboardArrowRight, "Rotate right"},
		{"Consume", icons.SentimentExcited, "Consume US -- only if zero distance"},
	}
	for _, a := range acts {
		tree.AddAt(p, a.name, func(w *core.Button) {
			w.SetText(a.name).SetIcon(a.icon).SetTooltip(a.tip).
				OnClick(func(e events.Event) { ss.Action(a.name) })
		})
	}
}
