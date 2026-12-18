// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// obj3dsac renders 3D objects with saccadic eye movements, either
// interactively in a GUI, or with -gen, saving a full set of images
// and data.tsv files to the SaveDir.
package main

import (
	"flag"
	"fmt"
	"os"

	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/styles"
	"cogentcore.org/core/styles/units"
	"cogentcore.org/core/tree"
	"cogentcore.org/lab/tensorcore"
	"github.com/emer/envs/v2/obj3dsac"
)

func main() {
	gen := flag.Bool("gen", false, "generate images and data.tsv without the GUI")
	test := flag.Bool("test", false, "use the test set of objects instead of train")
	epochs := flag.Int("epochs", 0, "number of epochs to generate (0 = default)")
	trials := flag.Int("trials", 0, "number of trials per epoch (0 = default)")
	dir := flag.String("dir", "", "base directory to save into (default images)")
	flag.Parse()

	ob := &obj3dsac.Obj3DSac{}
	ob.Defaults()
	ob.Train = !*test
	if *epochs > 0 {
		ob.NEpcs = *epochs
	}
	if *trials > 0 {
		ob.NTrials = *trials
	}
	if *dir != "" {
		ob.SaveDir = *dir
	}
	if err := ob.Config(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *gen {
		ob.Run()
		return
	}
	gui := &GUI{Obj: ob}
	gui.Run()
}

// GUI provides an interactive view of an [obj3dsac.Obj3DSac].
type GUI struct {

	// Obj is the renderer.
	Obj *obj3dsac.Obj3DSac

	// StepN is the number of steps to take for the Step N button.
	StepN int

	body  *core.Body
	form  *core.Form
	image *core.Image
	table *tensorcore.Table
}

// Run makes and runs the GUI.
func (gu *GUI) Run() {
	gu.StepN = 8
	b := core.NewBody("obj3dsac")
	gu.body = b
	b.AddTopBar(func(bar *core.Frame) {
		core.NewToolbar(bar).Maker(gu.MakeToolbar)
	})
	sp := core.NewSplits(b)
	gu.form = core.NewForm(sp).SetStruct(gu.Obj)
	tv := core.NewTabs(sp)
	itab, _ := tv.NewTab("Image")
	gu.image = core.NewImage(itab)
	gu.image.Styler(func(s *styles.Style) {
		s.Min.Set(units.Dp(512))
	})
	ttab, _ := tv.NewTab("Saccade")
	gu.table = tensorcore.NewTable(ttab).SetTable(gu.Obj.Sac.Table)
	sp.SetSplits(.3, .7)
	b.RunMainWindow()
}

// Step takes one step and updates the display.
func (gu *GUI) Step() {
	gu.Obj.Step()
	gu.Update()
}

// Update updates the display (must be called on the main thread
// or within AsyncLock).
func (gu *GUI) Update() {
	if gu.Obj.Image != nil {
		gu.image.SetImage(gu.Obj.Image)
	}
	gu.image.NeedsRender()
	gu.form.Update()
	gu.table.Update()
}

func (gu *GUI) MakeToolbar(p *tree.Plan) {
	tree.Add(p, func(w *core.Button) {
		w.SetText("Init").SetIcon(icons.Update).SetTooltip("Init env").
			OnClick(func(e events.Event) {
				gu.Obj.Init()
				gu.Update()
			})
	})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Step").SetIcon(icons.SkipNext).SetTooltip("Step env").
			OnClick(func(e events.Event) {
				gu.Step()
			})
	})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Step N").SetIcon(icons.FastForward).SetTooltip("Step env StepN times").
			OnClick(func(e events.Event) {
				for range gu.StepN {
					gu.Obj.Step()
				}
				gu.Update()
			})
	})
	tree.Add(p, func(w *core.Separator) {})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Run").SetIcon(icons.PlayArrow).
			SetTooltip("Run full set of trials and epochs, saving images and data.tsv to SaveDir")
		w.FirstStyler(func(s *styles.Style) { s.SetEnabled(!gu.Obj.IsRunning) })
		w.OnClick(func(e events.Event) {
			go func() {
				gu.Obj.Run()
				gu.body.AsyncLock()
				gu.Update()
				gu.body.AsyncUnlock()
			}()
		})
	})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Stop").SetIcon(icons.Stop).SetTooltip("Stop running").
			OnClick(func(e events.Event) {
				gu.Obj.Stop()
			})
	})
}
