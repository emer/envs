// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// saccade is a GUI for testing the saccade generator.
package main

import (
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/tree"
	"cogentcore.org/lab/tensorcore"
	"github.com/emer/envs/v2/saccade"
)

func main() {
	sc := &saccade.Saccade{}
	sc.Defaults()
	sc.AddRows = true
	sc.Init()
	sc.Step() // need one in there

	b := core.NewBody("saccade")
	sp := core.NewSplits(b)
	fm := core.NewForm(sp).SetStruct(sc)
	tb := tensorcore.NewTable(sp).SetTable(sc.Table)
	sp.SetSplits(.3, .7)
	update := func() {
		fm.Update()
		tb.Update()
	}
	b.AddTopBar(func(bar *core.Frame) {
		core.NewToolbar(bar).Maker(func(p *tree.Plan) {
			tree.Add(p, func(w *core.Button) {
				w.SetText("Init").SetIcon(icons.Update).SetTooltip("Init the saccade generator").
					OnClick(func(e events.Event) {
						sc.Table.SetNumRows(0)
						sc.Init()
						update()
					})
			})
			tree.Add(p, func(w *core.Button) {
				w.SetText("Step").SetIcon(icons.SkipNext).SetTooltip("Step the saccade generator").
					OnClick(func(e events.Event) {
						sc.Step()
						update()
					})
			})
		})
	})
	b.RunMainWindow()
}
