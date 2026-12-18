// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// obj3d is a GUI for viewing the lists of 3D objects.
package main

import (
	"os"
	"path/filepath"

	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/tree"
	"github.com/emer/envs/v2/obj3d"
)

func main() {
	ob := &obj3d.Obj3D{}
	hdir, _ := os.UserHomeDir()
	ob.Path = filepath.Join(hdir, "ccn_images/CU3D_100_plus_models_obj") // see README
	ob.NTestPerCat = 2
	ob.OpenCatPropsFS(obj3d.Content, obj3d.CU3DCatPropsFile)
	ob.Open()

	b := core.NewBody("obj3d")
	fm := core.NewForm(b).SetStruct(ob)
	b.AddTopBar(func(bar *core.Frame) {
		core.NewToolbar(bar).Maker(func(p *tree.Plan) {
			tree.Add(p, func(w *core.Button) {
				w.SetText("Open").SetIcon(icons.Open).SetTooltip("Open objects at Path").
					OnClick(func(e events.Event) {
						ob.Open()
						fm.Update()
					})
			})
		})
	})
	b.RunMainWindow()
}
