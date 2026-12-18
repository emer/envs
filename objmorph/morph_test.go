// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objmorph

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cogentcore.org/core/math32"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cube returns a closed unit cube mesh centered at c with size s,
// all one color.
func cube(c math32.Vector3, s float32) *Mesh {
	m := &Mesh{}
	for k := range 2 {
		for j := range 2 {
			for i := range 2 {
				m.Verts = append(m.Verts, c.Add(math32.Vec3(float32(i)-.5, float32(j)-.5, float32(k)-.5).MulScalar(s)))
			}
		}
	}
	quads := [][4]int32{{0, 2, 3, 1}, {4, 5, 7, 6}, {0, 1, 5, 4}, {2, 6, 7, 3}, {0, 4, 6, 2}, {1, 3, 7, 5}}
	for _, q := range quads {
		m.Tris = append(m.Tris, [3]int32{q[0], q[1], q[2]}, [3]int32{q[0], q[2], q[3]})
	}
	m.mats = []*material{{color: math32.Vec3(1, 0, 0), repeat: math32.Vec2(1, 1)}}
	m.triTex = make([]triTex, len(m.Tris))
	return m
}

func TestGridCube(t *testing.T) {
	gp := &GridParams{}
	gp.Defaults()
	gp.Res = 32
	m := cube(math32.Vector3{}, 0.5)
	g := NewGrid(m, gp)
	// center is inside, at distance 0.25
	ci := g.Index(g.N/2, g.N/2, g.N/2)
	assert.True(t, g.Inside(ci))
	assert.InDelta(t, -0.25, g.Dist[ci], float64(2*g.H))
	// corner is outside
	assert.False(t, g.Inside(0))
	assert.InDelta(t, math32.Sqrt(3)*(-g.Min-0.25), g.Dist[0], float64(g.H))
	assert.Equal(t, math32.Vec3(1, 0, 0), g.Colors[0])

	sm := g.SurfaceNet()
	assert.Greater(t, len(sm.Tris), 100)
	bb := sm.BBox()
	sz := 0.5 + 2*gp.Thick*g.H
	assert.InDelta(t, sz, bb.Max.X-bb.Min.X, float64(g.H))
	// normals point outward
	for i, p := range sm.Verts {
		assert.Greater(t, sm.Normals[i].Dot(p), float32(0))
	}

}

func TestPalette(t *testing.T) {
	img := PaletteImage()
	for _, c := range []math32.Vector3{math32.Vec3(0, 0, 0), math32.Vec3(1, 1, 1), math32.Vec3(0.9, 0.6, 0), math32.Vec3(0.2, 0.4, 0.8)} {
		pi := paletteIndex(c)
		u, v := paletteUV(pi)
		px := int(u * palW)
		py := int((1 - v) * palH)
		r, g, b, _ := img.At(px, py).RGBA()
		assert.InDelta(t, c.X, float32(r)/0xffff, 0.02)
		assert.InDelta(t, c.Y, float32(g)/0xffff, 0.02)
		assert.InDelta(t, c.Z, float32(b)/0xffff, 0.02)
	}
}

// TestMorphCU3D morphs two CU3D objects, if they are available.
func TestMorphCU3D(t *testing.T) {
	hdir, _ := os.UserHomeDir()
	path := filepath.Join(hdir, "ccn_images/CU3D_100_plus_models_obj")
	if _, err := os.Stat(path); err != nil {
		t.Skip("CU3D objects not found at", path)
	}
	mp := &Morph{Path: path, A: "trafficcone/trafficcone_001.obj", B: "banana/banana_001.obj"}
	mp.Defaults()
	st := time.Now()
	require.NoError(t, mp.Load())
	t.Log("load time:", time.Since(st))
	st = time.Now()
	m := mp.Mesh(0.5)
	t.Log("mesh time:", time.Since(st), "verts:", len(m.Verts), "tris:", len(m.Tris))
	assert.Greater(t, len(m.Tris), 1000)
	ov := Overlap(mp.SA.Grid, mp.SB.Grid)
	t.Log("overlap:", ov)

	dir := t.TempDir()
	fns, err := mp.SaveSeries(dir, 2)
	require.NoError(t, err)
	assert.Equal(t, []string{"trafficcone_001-banana_001_t000.obj", "trafficcone_001-banana_001_t050.obj", "trafficcone_001-banana_001_t100.obj"}, fns)
	// written files load back, with the palette colors
	lm, err := LoadObj(filepath.Join(dir, fns[0]))
	require.NoError(t, err)
	assert.Greater(t, len(lm.Tris), 1000)
	assert.NotNil(t, lm.mats[0].img)
	// the cone is orange
	c := lm.TriColor(0, 0.3, 0.3)
	assert.InDelta(t, 0.92, c.X, 0.1)
	assert.InDelta(t, 0.6, c.Y, 0.1)
	// t = 0 has about the same size as A
	ma, err := LoadObj(filepath.Join(path, mp.A))
	require.NoError(t, err)
	ba, bl := ma.BBox(), lm.BBox()
	assert.InDelta(t, ba.Max.Y-ba.Min.Y, bl.Max.Y-bl.Min.Y, float64(0.05*(ba.Max.Y-ba.Min.Y)))
}
