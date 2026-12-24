// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// objmorph is a viewer for 3D object morphs made by blending signed
// distance fields (see package objmorph). Objects A and B are
// rendered as in obj3dsac, with the morph at proportion T between
// them, and morph series can be saved as .obj files. The Overlaps
// tab lists pairs of objects from different shape categories,
// sorted by how much their normalized shapes overlap: pairs with
// higher overlap generally make cleaner morphs.
package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"

	"cogentcore.org/core/base/errors"
	"cogentcore.org/core/colors"
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/icons"
	"cogentcore.org/core/math32"
	"cogentcore.org/core/styles"
	"cogentcore.org/core/styles/units"
	"cogentcore.org/core/tree"
	"cogentcore.org/core/xyz"
	"cogentcore.org/core/xyz/xyzcore"
	"cogentcore.org/lab/plotcore"
	"cogentcore.org/lab/tensorcore"
	"github.com/emer/envs/v2/obj3dsac"
	"github.com/emer/envs/v2/objmorph"
)

// Alt1Cats is the self-organized shape category of each object
// category, from axon sims/deepvision rsa.go (Alt1Cats).
var Alt1Cats = map[string]string{
	"layercake": "1-vertical", "trafficcone": "1-vertical", "sailboat": "1-vertical",
	"person": "1-vertical", "guitar": "1-vertical", "tablelamp": "1-vertical",
	"donut": "2-box", "piano": "2-box", "handgun": "2-box", "elephant": "2-box",
	"heavycannon": "3-wheels", "trex": "3-wheels", "motorcycle": "3-wheels",
	"car": "3-wheels", "slrcamera": "3-wheels",
	"stapler": "4-horiz", "banana": "4-horiz", "fish": "4-horiz",
	"chair": "6-chair", "doorknob": "7-doorknob",
}

func main() {
	gen := flag.Bool("gen", false, "generate morphs between all pairs of categories without the GUI")
	dir := flag.String("dir", "morphs", "directory to save generated morphs into")
	nper := flag.Int("nper", 1, "number of object pairs per category pair")
	alt := flag.Bool("alt", false, "only generate pairs of categories in different Alt1 categories")
	res := flag.Int("res", 0, "grid resolution (0 = default: 64 for -gen and -controls, which is plenty at the rendered size)")
	ctrl := flag.String("controls", "", "generate the controls (the objects of each pair by themselves) for the morphs in the given directory, into directories with _orig and _remesh added to its name, without the GUI")
	flag.Parse()

	gu := &GUI{}
	if err := gu.Config(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *res > 0 {
		gu.Morph.Grid.Res = *res
	}
	if (*gen || *ctrl != "") && *res == 0 {
		gu.Morph.Grid.Res = 64
	}
	if *ctrl != "" {
		n, err := GenControls(&gu.Morph, *ctrl)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("generated %d controls in %s_orig and _remesh\n", n, filepath.Clean(*ctrl))
		return
	}
	if *gen {
		gn := &GenParams{}
		gn.Defaults()
		gn.Dir = *dir
		gn.NPerPair = *nper
		gn.CrossAlt = *alt
		ix, err := gu.Generate(gn)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("generated %d morphs in %s\n", ix.NumRows(), gn.Dir)
		return
	}
	gu.Run()
}

// GUI is the morph viewer.
type GUI struct {

	// Morph has the morph parameters, including the objects A and B.
	Morph objmorph.Morph

	// ViewRot is the initial euler rotation (degrees) of the objects
	// for viewing. Drag in each view to rotate the camera around the
	// object, scroll to zoom, and press space to reset the camera.
	ViewRot math32.Vector2

	// NSteps is the number of morph steps from A to B for Save series.
	NSteps int

	// SaveDir is the directory to save morph series into.
	SaveDir string

	// OverlapRes is the grid resolution for computing Overlaps.
	OverlapRes int

	// OverlapAniso normalizes each axis separately for Overlaps, as
	// for Morph.Aniso, which removes differences in aspect ratio.
	// If false, shapes are compared as presented (uniform scaling).
	OverlapAniso bool

	// NClusters is the number of clusters to cut the category cluster
	// tree into for Overlaps (0 = number of Alt1 categories).
	NClusters int

	// Obj is the obj3dsac renderer, used for its object list and
	// parameters, and for offscreen rendering.
	Obj obj3dsac.Obj3DSac `display:"-"`

	// Overlaps has the results of the overlaps analysis.
	Overlaps *Overlaps `display:"-"`

	tmpDir  string
	body    *core.Body
	form    *core.Form
	views   [3]*xyzcore.Scene
	groups  [3]*xyz.Group
	labels  [3]*core.Text
	slider  *core.Slider
	pairs   *tensorcore.Table
	cats    *tensorcore.Table
	plot    *plotcore.Editor
	summary *core.Text
	chA     *core.Chooser
	chB     *core.Chooser
}

// Config configures the objects and renderer.
func (gu *GUI) Config() error {
	gu.Obj.Defaults()
	if err := gu.Obj.Config(); err != nil {
		return err
	}
	gu.Morph.Defaults()
	gu.Morph.Path = gu.Obj.Objs.Path
	gu.Morph.A = "trafficcone/trafficcone_001.obj"
	gu.Morph.B = "banana/banana_001.obj"
	gu.Morph.T = 0.5
	gu.ViewRot.Set(10, 30)
	gu.NSteps = 10
	gu.SaveDir = "morphs"
	gu.OverlapRes = 48
	gu.Overlaps = &Overlaps{Pairs: newPairsTable()}
	var err error
	gu.tmpDir, err = os.MkdirTemp("", "objmorph")
	return err
}

// Objects returns the list of objects (training set).
func (gu *GUI) Objects() []string {
	return gu.Obj.Objs.FlatTrain
}

// Run makes and runs the GUI.
func (gu *GUI) Run() {
	b := core.NewBody("objmorph")
	gu.body = b
	b.AddTopBar(func(bar *core.Frame) {
		core.NewToolbar(bar).Maker(gu.MakeToolbar)
	})
	sp := core.NewSplits(b)
	gu.form = core.NewForm(sp).SetStruct(gu)
	gu.form.OnChange(func(e events.Event) {
		gu.slider.SetValue(gu.Morph.T)
		gu.Update()
	})
	tv := core.NewTabs(sp)
	mtab, _ := tv.NewTab("Morph")
	row := core.NewFrame(mtab)
	row.Styler(func(s *styles.Style) { s.Grow.Set(1, 1) })
	names := []string{"A", "Morph", "B"}
	for i := range 3 {
		col := core.NewFrame(row)
		col.Styler(func(s *styles.Style) {
			s.Direction = styles.Column
			s.Grow.Set(1, 1)
		})
		gu.labels[i] = core.NewText(col).SetText(names[i])
		sw := xyzcore.NewScene(col)
		sw.Styler(func(s *styles.Style) {
			s.Min.Set(units.Dp(320))
			s.Grow.Set(1, 1)
		})
		gu.views[i] = sw
		gu.groups[i] = gu.configView(sw.SceneXYZ())
	}
	srow := core.NewFrame(mtab)
	core.NewText(srow).SetText("T:")
	gu.slider = core.NewSlider(srow).SetMin(0).SetMax(1).SetStep(0.05).SetValue(gu.Morph.T)
	gu.slider.Styler(func(s *styles.Style) { s.Min.X.Dp(600) })
	// update the morph live while dragging (Input), skipping repeats
	gu.slider.OnInput(func(e events.Event) {
		if gu.slider.Value == gu.Morph.T {
			return
		}
		gu.Morph.T = gu.slider.Value
		gu.UpdateMorph()
	})
	gu.slider.OnChange(func(e events.Event) {
		if gu.slider.Value != gu.Morph.T {
			gu.Morph.T = gu.slider.Value
			gu.UpdateMorph()
		}
		gu.form.Update()
	})

	otab, _ := tv.NewTab("Overlaps")
	otv := core.NewTabs(otab)
	st, _ := otv.NewTab("Summary")
	gu.summary = core.NewText(st).SetText("Press Overlaps in the toolbar to compute (takes about 10 seconds).")
	ct, _ := otv.NewTab("Categories")
	gu.cats = tensorcore.NewTable(ct)
	clt, _ := otv.NewTab("Cluster")
	gu.plot = plotcore.NewEditor(clt)
	pt, _ := otv.NewTab("Pairs")
	gu.pairs = tensorcore.NewTable(pt).SetTable(gu.Overlaps.Pairs)

	sp.SetSplits(.2, .8)
	b.OnShow(func(e events.Event) { gu.Update() })
	b.RunMainWindow()
}

// configView configures the given xyz scene to view objects as
// obj3dsac renders them, returning the group to load objects into.
func (gu *GUI) configView(sc *xyz.Scene) *xyz.Group {
	ob := &gu.Obj
	sc.Background = colors.Uniform(ob.Background)
	sc.Camera.FOV = ob.FOV
	sc.Camera.Pose.Pos = ob.CamPos
	sc.Camera.LookAt(math32.Vector3{}, math32.Vec3(0, 1, 0))
	xyz.NewDirectional(sc, "dir", 1, xyz.DirectSun).Pos.Set(0, 1, 1)
	gp := xyz.NewGroup(sc)
	gp.SetName("obj-gp")
	return gp
}

// MakeToolbar makes the toolbar.
func (gu *GUI) MakeToolbar(p *tree.Plan) {
	tree.Add(p, func(w *core.Text) { w.SetText("A:") })
	tree.Add(p, func(w *core.Chooser) {
		gu.chA = w
		w.SetEditable(true).SetStrings(gu.Objects()...).SetCurrentValue(gu.Morph.A)
		w.OnChange(func(e events.Event) {
			gu.Morph.A = w.CurrentItem.Value.(string)
			gu.Update()
		})
	})
	tree.Add(p, func(w *core.Text) { w.SetText("B:") })
	tree.Add(p, func(w *core.Chooser) {
		gu.chB = w
		w.SetEditable(true).SetStrings(gu.Objects()...).SetCurrentValue(gu.Morph.B)
		w.OnChange(func(e events.Event) {
			gu.Morph.B = w.CurrentItem.Value.(string)
			gu.Update()
		})
	})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Swap").SetIcon(icons.SwapHoriz).SetTooltip("Swap A and B").
			OnClick(func(e events.Event) {
				gu.Morph.A, gu.Morph.B = gu.Morph.B, gu.Morph.A
				gu.Update()
			})
	})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Update").SetIcon(icons.Update).
			SetTooltip("Reload and recompute, resetting the object rotations to ViewRot").
			OnClick(func(e events.Event) {
				gu.Update()
			})
	})
	tree.Add(p, func(w *core.Separator) {})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Save series").SetIcon(icons.Save).
			SetTooltip("Save NSteps+1 morphs from A to B as .obj files in SaveDir").
			OnClick(func(e events.Event) {
				fns, err := gu.Morph.SaveSeries(gu.SaveDir, gu.NSteps)
				if errors.Log(err) == nil {
					core.MessageSnackbar(gu.body, fmt.Sprintf("Saved %d morphs to %s", len(fns), gu.SaveDir))
				}
			})
	})
	tree.Add(p, func(w *core.Separator) {})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Overlaps").SetIcon(icons.TableChart).
			SetTooltip("Compute the shape overlap of all pairs of objects at OverlapRes, average by category, and cluster the categories (takes about 10 seconds)").
			OnClick(func(e events.Event) {
				core.MessageSnackbar(gu.body, "Computing overlaps...")
				go func() {
					ov := gu.ComputeOverlaps(gu.NClusters)
					gu.body.AsyncLock()
					gu.ShowOverlaps(ov)
					gu.body.AsyncUnlock()
				}()
			})
	})
	tree.Add(p, func(w *core.Button) {
		w.SetText("Load pair").SetIcon(icons.Open).
			SetTooltip("Load the pair selected in the Overlaps Pairs table").
			OnClick(func(e events.Event) {
				gu.LoadPair()
			})
	})
}

// ShowOverlaps shows the given overlaps results.
func (gu *GUI) ShowOverlaps(ov *Overlaps) {
	gu.Overlaps = ov
	gu.pairs.SetTable(ov.Pairs)
	gu.pairs.Update()
	gu.cats.SetTable(ov.Cats)
	gu.cats.Update()
	gu.plot.SetTable(ov.Plot)
	gu.plot.UpdatePlot()
	gu.summary.SetText(ov.Summary)
	gu.summary.UpdateRender()
}

// Update loads A and B, and recomputes and shows the morph.
func (gu *GUI) Update() {
	if gu.chA != nil {
		gu.chA.SetCurrentValue(gu.Morph.A)
		gu.chB.SetCurrentValue(gu.Morph.B)
	}
	if errors.Log(gu.Morph.Load()) != nil {
		return
	}
	gu.showObj(0, filepath.Join(gu.Morph.Path, gu.Morph.A), "A: "+gu.Morph.A, true)
	gu.showObj(2, filepath.Join(gu.Morph.Path, gu.Morph.B), "B: "+gu.Morph.B, true)
	gu.updateMorph(true)
	gu.form.Update()
}

// UpdateMorph recomputes and shows the morph, keeping its rotation.
func (gu *GUI) UpdateMorph() {
	if errors.Log(gu.Morph.Load()) != nil {
		return
	}
	gu.updateMorph(false)
}

func (gu *GUI) updateMorph(resetRot bool) {
	m := gu.Morph.Mesh(gu.Morph.T)
	if errors.Log(m.WriteObj(gu.tmpDir, "view")) != nil {
		return
	}
	gu.showObj(1, filepath.Join(gu.tmpDir, "view.obj"),
		fmt.Sprintf("Morph T=%.2f: %d tris", gu.Morph.T, len(m.Tris)), resetRot)
}

// showObj loads the given .obj file into view i, positioned as
// obj3dsac does, and rotated by ViewRot if resetRot.
func (gu *GUI) showObj(i int, fname, label string, resetRot bool) {
	sw := gu.views[i]
	sc := sw.SceneXYZ()
	gp := gu.groups[i]
	gp.DeleteChildren()
	sc.ResetMeshes()
	sc.Textures.Reset()
	err := sc.OpenObj(fname, gp)
	if sc.IsLive() {
		sc.Rebuild()
	}
	if errors.Log(err) != nil {
		return
	}
	ob := &gu.Obj
	bb := meshesBBox(sc)
	xysz := 0.5 * (bb.Max.X + bb.Max.Y) // as in obj3dsac.ObjState.UpdateSize
	gp.Pose.Pos = math32.Vec3(0, 0, ob.ZOffScale*(ob.ZOffXYtrg-xysz))
	if resetRot {
		gp.Pose.SetEulerRotation(gu.ViewRot.X, gu.ViewRot.Y, 0)
	}
	gu.labels[i].SetText(label)
	gu.labels[i].UpdateRender()
	sw.NeedsRender()
}

// meshesBBox returns the bounding box of all the (GenMesh) meshes in
// the scene, from their vertices, which is valid before rendering.
func meshesBBox(sc *xyz.Scene) math32.Box3 {
	var bb math32.Box3
	bb.SetEmpty()
	for _, ms := range sc.Meshes.Values {
		gm, ok := ms.(*xyz.GenMesh)
		if !ok {
			continue
		}
		for v := 0; v+2 < len(gm.Vertex); v += 3 {
			bb.ExpandByPoint(math32.Vec3(gm.Vertex[v], gm.Vertex[v+1], gm.Vertex[v+2]))
		}
	}
	return bb
}

// Render renders the given .obj file offscreen as obj3dsac does,
// with the object at the center and rotated by ViewRot.
func (gu *GUI) Render(fname string) (image.Image, error) {
	ob := &gu.Obj
	sc := ob.Scene
	gp := ob.Cur.Group
	gp.DeleteChildren()
	sc.ResetMeshes()
	sc.Textures.Reset()
	err := sc.OpenObj(fname, gp)
	sc.Rebuild()
	sc.UpdateMeshBBox()
	if err != nil {
		return nil, err
	}
	ob.Cur.UpdateSize(ob)
	gp.Pose.Pos = math32.Vec3(0, 0, ob.Cur.Zoff)
	gp.Pose.SetEulerRotation(gu.ViewRot.X, gu.ViewRot.Y, 0)
	img := sc.RenderGrabImage()
	if img == nil {
		return nil, fmt.Errorf("render failed for %s", fname)
	}
	return img, nil
}

// LoadPair loads the pair selected in the Pairs table.
func (gu *GUI) LoadPair() {
	dt := gu.Overlaps.Pairs
	row := gu.pairs.SelectedIndex()
	if row < 0 || row >= dt.NumRows() {
		core.MessageSnackbar(gu.body, "Select a row in the Overlaps Pairs table first")
		return
	}
	gu.Morph.A = dt.Column("A").StringRow(row, 0)
	gu.Morph.B = dt.Column("B").StringRow(row, 0)
	gu.Update()
}
