// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// images is a GUI for interactively testing the images ImagesEnv.
package main

import (
	"os"
	"path/filepath"

	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/tree"
	_ "cogentcore.org/lab/gosl/slbool/slboolcore" // include to get gui views
	"cogentcore.org/lab/tensorcore"
	"github.com/emer/envs/v2/images"
)

func main() {
	ss := &Sim{}
	ss.Config()
	ss.ConfigGUI()
}

// Sim holds the env and GUI elements.
type Sim struct {
	// Env is the images env.
	Env images.ImagesEnv

	// imageView displays the current transformed image.
	imageView *core.Image

	// tabs holds the state views.
	tabs *core.Tabs

	// form displays the env.
	form *core.Form
}

// Config configures the env.
func (ss *Sim) Config() {
	hdir, _ := os.UserHomeDir()
	// see README.md for download info
	path := filepath.Join(hdir, "ccn_images/CU3D_100_plus_renders")
	ev := &ss.Env
	ev.Defaults()
	ev.Name = "Train"
	ev.ImageFile = "cu3d100plus"
	ev.Images.NTestPerCat = 2
	ev.Images.SplitByItm = true
	// switch the next two lines to use saved splits:
	// ev.Images.SetPath(path, []string{".png"}, "_")
	// ev.OpenConfig()
	ev.Images.OpenPath(path, []string{".png"}, "_")
	ev.SaveConfig()
	ev.Config(1, nil)
	ev.Init(0)
	ev.Step()
}

// Init initializes the env.
func (ss *Sim) Init() {
	ss.Env.Init(0)
	ss.Update()
}

// Step steps the env and updates the display.
func (ss *Sim) Step() {
	ss.Env.Step()
	ss.Update()
}

// Update updates the display.
func (ss *Sim) Update() {
	if ss.imageView == nil {
		return
	}
	ss.imageView.SetImage(ss.Env.Trial(0).Image)
	ss.form.Update()
	ss.tabs.Update()
}

// ConfigGUI configures the Cogent Core GUI and runs it.
func (ss *Sim) ConfigGUI() {
	b := core.NewBody("images").SetTitle("Images Env Test")
	sp := core.NewSplits(b)
	ss.form = core.NewForm(sp).SetStruct(&ss.Env)
	tb := core.NewTabs(sp)
	ss.tabs = tb
	tf, _ := tb.NewTab("Image")
	ss.imageView = core.NewImage(tf).SetImage(ss.Env.Trial(0).Image)
	for _, vp := range ss.Env.V1c.V1cParams {
		tf, _ = tb.NewTab("V1c " + vp.Name)
		tensorcore.NewTensorGrid(tf).SetTensor(&vp.Output)
	}
	for _, vp := range ss.Env.V1c.DoGParams {
		tf, _ = tb.NewTab("DoG " + vp.Name)
		tensorcore.NewTensorGrid(tf).SetTensor(&vp.Output)
	}
	tf, _ = tb.NewTab("Output")
	tensorcore.NewTensorGrid(tf).SetTensor(&ss.Env.Output)
	sp.SetSplits(.3, .7)

	b.AddTopBar(func(bar *core.Frame) {
		core.NewToolbar(bar).Maker(func(p *tree.Plan) {
			tree.Add(p, func(w *core.Button) {
				w.SetText("Init").SetIcon(icons.Update).SetTooltip("Init env")
				w.OnClick(func(e events.Event) { ss.Init() })
			})
			tree.Add(p, func(w *core.Button) {
				w.SetText("Step").SetIcon(icons.SkipNext).SetTooltip("Step env: process next input")
				w.OnClick(func(e events.Event) { ss.Step() })
			})
		})
	})
	b.RunMainWindow()
}
