// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// fworld is a GUI for interactive testing of the FWorld env.
package main

import (
	"image/color"

	"cogentcore.org/core/base/errors"
	"cogentcore.org/core/colors"
	"cogentcore.org/core/colors/colormap"
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/styles"
	"cogentcore.org/core/tree"
	"cogentcore.org/lab/table"
	"cogentcore.org/lab/tensor"
	"cogentcore.org/lab/tensorcore"
	"github.com/emer/envs/v2/fworld"
)

func main() {
	ss := &Sim{}
	ss.Config()
	ss.ConfigGUI()
}

// Sim holds the env and GUI elements.
type Sim struct {

	// the flat world
	World fworld.FWorld

	// number of steps to take for StepN button
	StepN int

	// trace of movement
	Trace *tensor.Int `display:"no-inline"`

	// table recording env state
	State *table.Table `display:"no-inline"`

	// color strings in material order
	MatColors []string

	// view of the activity trace
	TraceView *tensorcore.TensorGrid `display:"-"`

	// view of the world
	WorldView *tensorcore.TensorGrid `display:"-"`

	// the state table view
	StateView *tensorcore.Table `display:"-"`

	// the form view of the world
	WorldForm *core.Form `display:"-"`

	// the toolbar
	Toolbar *core.Toolbar `display:"-"`

	// flag to stop running
	StopNow bool `display:"-"`

	// true when running
	IsRunning bool `display:"-"`
}

// Config configures all the elements using the standard functions
func (ss *Sim) Config() {
	// order: Empty, wall, food, water
	ss.MatColors = []string{"lightgrey", "black", "orange", "blue", "brown", "navy"}

	ss.StepN = 10
	ss.World.Config(1000)
	ss.World.Init(0)

	ss.Trace = ss.World.World.Clone().(*tensor.Int)

	dt := table.New("input")
	dt.AddStringColumn("TrialName")
	for _, nm := range []string{"Depth", "FovDepth", "Fovea", "ProxSoma", "Vestibular", "Inters", "Action"} {
		dt.AddFloat32Column(nm, ss.World.CurStates[nm].ShapeSizes()...)
	}
	dt.SetNumRows(1)
	ss.State = dt
}

// UpdateViews updates the views, if GUI is active.
func (ss *Sim) UpdateViews() {
	if ss.StateView == nil {
		return
	}
	ss.StateView.Update()
	ss.TraceView.NeedsRender()
	ss.WorldView.NeedsRender()
	ss.WorldForm.Update()
}

// Step takes one step and records in table
func (ss *Sim) Step() {
	ss.World.Step()
	for i := 1; i < ss.State.NumColumns(); i++ {
		cnm := ss.State.ColumnName(i)
		inp := ss.World.State(cnm)
		ss.State.Column(cnm).SetRowTensor(inp, 0)
	}
	ss.State.Column("TrialName").SetStringRow(ss.World.String(), 0, 0)

	if ss.World.Scene.Changed { // something important happened, refresh
		ss.Trace.CopyFrom(ss.World.World)
	}

	nc := len(ss.World.Mats)
	ss.Trace.Set(nc+ss.World.Angle/ss.World.AngInc, int(ss.World.PosI.Y), int(ss.World.PosI.X))
}

// StepAuto takes an auto-generated action and steps.
func (ss *Sim) StepAuto() {
	act := ss.World.ActGen()
	ss.World.Action(ss.World.Acts[act], nil)
	ss.Step()
}

// StepAutoN takes StepN auto-generated steps.
func (ss *Sim) StepAutoN() {
	for i := 0; i < ss.StepN; i++ {
		ss.StepAuto()
	}
}

// Run runs auto-generated steps in a separate goroutine until Stop is pressed.
func (ss *Sim) Run() {
	ss.IsRunning = true
	ss.Toolbar.Update()
	go func() {
		for !ss.StopNow {
			ss.StepAuto()
			ss.Toolbar.AsyncLock()
			ss.UpdateViews()
			ss.Toolbar.AsyncUnlock()
		}
		ss.IsRunning = false
		ss.StopNow = false
		ss.Toolbar.AsyncLock()
		ss.Toolbar.Update()
		ss.Toolbar.AsyncUnlock()
	}()
}

// Stop stops running.
func (ss *Sim) Stop() {
	ss.StopNow = true
}

// Init initializes the world.
func (ss *Sim) Init() {
	ss.World.Init(0)
	ss.Trace.CopyFrom(ss.World.World)
}

// Action takes the given action and steps.
func (ss *Sim) Action(act string) {
	ss.World.Action(act, nil)
	ss.Step()
}

// ConfigWorldView configures the color map and grid style for the given
// world-like tensor.
func (ss *Sim) ConfigWorldView(tsr tensor.Tensor) {
	cnm := "FWorldColors"
	_, ok := colormap.AvailableMaps[cnm]
	if !ok {
		cm := &colormap.Map{}
		cm.Name = cnm
		cm.Indexed = true
		nc := len(ss.World.Mats)
		cm.Colors = make([]color.RGBA, nc+ss.World.NRotAngles)
		cm.NoColor = colors.Black
		for i := 0; i < min(nc, len(ss.MatColors)); i++ {
			cm.Colors[i] = errors.Log1(colors.FromString(ss.MatColors[i]))
		}
		ch := colormap.AvailableMaps["ColdHot"]
		for i := 0; i < ss.World.NRotAngles; i++ {
			nv := float32(i) / float32(ss.World.NRotAngles-1)
			cm.Colors[nc+i] = ch.Map(nv) // color map of rotation
		}
		colormap.AvailableMaps[cnm] = cm
	}
	tensorcore.AddGridStylerTo(tsr, func(s *tensorcore.GridStyle) {
		s.ColorMap = core.ColorMapName(cnm)
		s.GridFill = 1
		s.Size.Min = 1
		s.TotalSize = 800
	})
}

// ConfigGUI configures the Cogent Core GUI and runs it.
func (ss *Sim) ConfigGUI() {
	b := core.NewBody("fworld").SetTitle("Flat World")
	b.AddTopBar(func(bar *core.Frame) {
		ss.Toolbar = core.NewToolbar(bar)
		ss.Toolbar.Maker(ss.MakeToolbar)
	})

	sp := core.NewSplits(b)
	ss.WorldForm = core.NewForm(sp).SetStruct(&ss.World)

	tv := core.NewTabs(sp)
	st, _ := tv.NewTab("State")
	sps := core.NewSplits(st)
	sps.Styler(func(s *styles.Style) {
		s.Direction = styles.Column
	})
	ss.StateView = tensorcore.NewTable(sps)
	ss.StateView.SetTable(ss.State)

	ss.ConfigWorldView(ss.Trace)
	ss.TraceView = tensorcore.NewTensorGrid(sps).SetTensor(ss.Trace)
	sps.SetSplits(.3, .7)

	wt, _ := tv.NewTab("World")
	ss.ConfigWorldView(ss.World.World)
	ss.WorldView = tensorcore.NewTensorGrid(wt).SetTensor(ss.World.World)

	sp.SetSplits(.3, .7)
	b.RunMainWindow()
}

// MakeToolbar makes the toolbar.
func (ss *Sim) MakeToolbar(p *tree.Plan) {
	notRunning := func(s *styles.Style) { s.SetEnabled(!ss.IsRunning) }
	button := func(name string, icon icons.Icon, tip string, fun func()) {
		tree.AddAt(p, name, func(w *core.Button) {
			w.SetText(name).SetIcon(icon).SetTooltip(tip)
			w.FirstStyler(notRunning)
			w.OnClick(func(e events.Event) {
				fun()
				ss.UpdateViews()
			})
		})
	}
	button("Init", icons.ClearAll, "Init env", ss.Init)
	button("Step", icons.SkipNext, "Step one auto-generated action", ss.StepAuto)
	button("StepN", icons.FastForward, "Step N auto-generated actions", ss.StepAutoN)
	tree.Add(p, func(w *core.Separator) {})
	button("Run", icons.PlayArrow, "Run until Stop pressed", ss.Run)
	tree.Add(p, func(w *core.Button) {
		w.SetText("Stop").SetIcon(icons.Stop).SetTooltip("Stop running")
		w.FirstStyler(func(s *styles.Style) { s.SetEnabled(ss.IsRunning) })
		w.OnClick(func(e events.Event) { ss.Stop() })
	})
	tree.Add(p, func(w *core.Separator) {})
	act := func(name string, icon icons.Icon, tip string) {
		button(name, icon, tip, func() { ss.Action(name) })
	}
	act("Left", icons.KeyboardArrowLeft, "Rotate left")
	act("Right", icons.KeyboardArrowRight, "Rotate right")
	act("Forward", icons.KeyboardArrowUp, "Step forward")
	act("Backward", icons.KeyboardArrowDown, "Step backward")
	tree.Add(p, func(w *core.Separator) {})
	act("Eat", icons.SentimentExcited, "Eat food -- only if directly in front")
	act("Drink", icons.Water, "Drink water -- only if directly in front")
	tree.Add(p, func(w *core.Separator) {})
	tree.Add(p, func(w *core.FuncButton) {
		w.SetFunc(ss.World.OpenWorld).SetText("Open World").SetIcon(icons.Open)
		w.Args[0].SetTag(`extension:".tsv"`)
		w.SetAfterFunc(func() {
			ss.Trace.CopyFrom(ss.World.World)
			ss.UpdateViews()
		})
	})
	tree.Add(p, func(w *core.FuncButton) {
		w.SetFunc(ss.World.SaveWorld).SetText("Save World").SetIcon(icons.Save)
		w.Args[0].SetTag(`extension:".tsv"`)
	})
	tree.Add(p, func(w *core.FuncButton) {
		w.SetFunc(ss.World.OpenPats).SetText("Open Pats").SetIcon(icons.Open)
		w.Args[0].SetTag(`extension:".json"`)
	})
	tree.Add(p, func(w *core.FuncButton) {
		w.SetFunc(ss.World.SavePats).SetText("Save Pats").SetIcon(icons.Save)
		w.Args[0].SetTag(`extension:".json"`)
	})
}
