// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package objmorph makes 3D shape morphs between two objects,
// without any point correspondence, by blending their signed
// distance fields: each object is normalized to the unit cube,
// converted to a signed distance [Grid] (with the color of the
// nearest surface point), the two grids are blended in proportion
// T, and the blended surface is extracted as a mesh, which is
// written as a .obj file that the xyz renderer (and obj3dsac) loads.
package objmorph

//go:generate core generate -add-types

import (
	"fmt"
	"path/filepath"
	"strings"

	"cogentcore.org/core/math32"
)

// MinExtent is the minimum extent of an axis, relative to the
// largest extent, for anisotropic normalization.
const MinExtent = 0.1

// Shape is one object loaded for morphing.
type Shape struct {

	// Obj is the object file, as cat/file.obj relative to the path.
	Obj string

	// Center is the bounding box center in the original coordinates.
	Center math32.Vector3

	// Size is the size of the normalized unit cube in the original
	// coordinates: the largest bounding box extent if not Aniso,
	// else the extent along each axis.
	Size math32.Vector3

	// Aniso is whether each axis was normalized separately.
	Aniso bool

	// Params are the grid parameters used.
	Params GridParams

	// Grid is the signed distance grid in the normalized frame.
	Grid *Grid
}

// LoadShape loads the given object file (cat/file.obj relative to
// path) and computes its [Grid]. If aniso, each axis is normalized
// separately (see [Normalize]).
func LoadShape(path, obj string, aniso bool, gp *GridParams) (*Shape, error) {
	m, err := LoadObj(filepath.Join(path, obj))
	if err != nil {
		return nil, err
	}
	sh := &Shape{Obj: obj, Aniso: aniso, Params: *gp}
	// center before rotating, then normalize the rotated bbox
	c, s := Normalize(m, aniso, MinExtent)
	m.Transform(c, s, math32.Vector3{})
	sh.Center = c
	sh.Size = math32.Vec3(1, 1, 1).Div(s)
	sh.Grid = NewGrid(m, gp)
	return sh, nil
}

// Name returns the object name without the category and extension.
func (sh *Shape) Name() string {
	return strings.TrimSuffix(filepath.Base(sh.Obj), ".obj")
}

// Morph makes morphs between two objects.
type Morph struct {

	// Path is the directory with the objects, in cat/file.obj subdirectories.
	Path string

	// A is the first object (T = 0), as cat/file.obj.
	A string

	// B is the second object (T = 1), as cat/file.obj.
	B string

	// Aniso normalizes each axis of the objects separately, so that
	// both fill the same cube, and the morph interpolates the extent
	// along each axis. This makes much better morphs between objects
	// with different aspect ratios (e.g., tall vs. wide).
	Aniso bool

	// T is the morph proportion: 0 = A, 1 = B.
	T float32 `min:"0" max:"1" step:"0.05"`

	// Grid has the parameters for the distance grids.
	Grid GridParams `display:"inline"`

	// SA is the loaded shape A.
	SA *Shape `display:"-"`

	// SB is the loaded shape B.
	SB *Shape `display:"-"`
}

func (mp *Morph) Defaults() {
	mp.Aniso = true
	mp.Grid.Defaults()
}

// Load loads shapes A and B as needed (if not already loaded
// with the current parameters).
func (mp *Morph) Load() error {
	need := func(sh *Shape, obj string) bool {
		return sh == nil || sh.Obj != obj || sh.Aniso != mp.Aniso || sh.Params != mp.Grid
	}
	var err error
	if need(mp.SA, mp.A) {
		mp.SA, err = LoadShape(mp.Path, mp.A, mp.Aniso, &mp.Grid)
		if err != nil {
			return err
		}
	}
	if need(mp.SB, mp.B) {
		mp.SB, err = LoadShape(mp.Path, mp.B, mp.Aniso, &mp.Grid)
		if err != nil {
			return err
		}
	}
	return nil
}

// Mesh returns the morph mesh at proportion t, in the original
// coordinate frame interpolated between A and B, so that t = 0
// and 1 are at the positions and sizes of A and B.
// Load must have been called.
func (mp *Morph) Mesh(t float32) *Mesh {
	g := mp.SA.Grid.Blend(mp.SB.Grid, t)
	m := g.SurfaceNet()
	size := mp.SA.Size.MulScalar(1 - t).Add(mp.SB.Size.MulScalar(t))
	ctr := mp.SA.Center.MulScalar(1 - t).Add(mp.SB.Center.MulScalar(t))
	m.Transform(math32.Vector3{}, size, ctr)
	return m
}

// FileName returns the file name (without extension) for the morph at t:
// A-B_tNNN, where NNN is the percent of B.
func (mp *Morph) FileName(t float32) string {
	return fmt.Sprintf("%s-%s_t%03d", mp.SA.Name(), mp.SB.Name(), int(t*100+0.5))
}

// Save writes the morph at proportion t to dir, returning the file name.
func (mp *Morph) Save(dir string, t float32) (string, error) {
	if err := mp.Load(); err != nil {
		return "", err
	}
	nm := mp.FileName(t)
	return nm + ".obj", mp.Mesh(t).WriteObj(dir, nm)
}

// SaveSeries writes morphs at steps of 1/nsteps from 0 to 1 to dir,
// returning the file names.
func (mp *Morph) SaveSeries(dir string, nsteps int) ([]string, error) {
	var fns []string
	for s := 0; s <= nsteps; s++ {
		fn, err := mp.Save(dir, float32(s)/float32(nsteps))
		if err != nil {
			return fns, err
		}
		fns = append(fns, fn)
	}
	return fns, nil
}
