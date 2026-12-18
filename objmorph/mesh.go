// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objmorph

import (
	"fmt"
	"image"
	"math"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"

	"cogentcore.org/core/base/fsx"
	"cogentcore.org/core/base/imagex"
	"cogentcore.org/core/math32"
	"cogentcore.org/core/xyz"
	"cogentcore.org/core/xyz/io/obj"
)

// Mesh is a triangle mesh with surface colors.
// Meshes loaded from .obj files have per-triangle color samplers
// (material color or texture), while meshes produced by
// [Grid.SurfaceNet] have per-vertex colors and normals.
type Mesh struct {

	// Verts are the vertex positions.
	Verts []math32.Vector3

	// Tris are the triangles, as indexes into Verts.
	Tris [][3]int32

	// Normals are per-vertex normals (output meshes only).
	Normals []math32.Vector3

	// Colors are per-vertex colors in 0-1 RGB (output meshes only).
	Colors []math32.Vector3

	// triTex has the color source for each triangle (loaded meshes only).
	triTex []triTex

	// mats are the materials (loaded meshes only).
	mats []*material
}

// material is the color source for loaded triangles.
type material struct {
	color  math32.Vector3
	img    image.Image
	repeat math32.Vector2
	offset math32.Vector2
}

// triTex is the color source for one loaded triangle.
type triTex struct {
	mat   int32
	hasUV bool
	uv    [3]math32.Vector2
}

// LoadObj loads a Wavefront .obj file (with its .mtl materials and
// texture images) as a [Mesh], using the xyz obj decoder.
// Polygons are triangulated as fans, as the xyz renderer does.
func LoadObj(fname string) (*Mesh, error) {
	fsys, fnm, err := fsx.DirFS(fname)
	if err != nil {
		return nil, err
	}
	d, err := xyz.DecodeFileFS(fsys, fnm)
	if err != nil {
		return nil, err
	}
	dec, ok := d.(*obj.Decoder)
	if !ok {
		return nil, fmt.Errorf("objmorph.LoadObj: not an .obj file: %s", fname)
	}
	m := &Mesh{}
	nv := len(dec.Vertices) / 3
	m.Verts = make([]math32.Vector3, nv)
	for i := range nv {
		m.Verts[i] = math32.Vec3(dec.Vertices[3*i], dec.Vertices[3*i+1], dec.Vertices[3*i+2])
	}
	nuv := len(dec.Uvs) / 2
	matIndex := map[string]int32{}
	images := map[string]image.Image{}
	getMat := func(name string) int32 {
		if mi, ok := matIndex[name]; ok {
			return mi
		}
		mt := &material{repeat: math32.Vec2(1, 1)}
		mt.color = math32.Vec3(0.627, 0.627, 0.627) // decoder default
		if dm := dec.Materials[name]; dm != nil {
			c := dm.Diffuse
			mt.color = math32.Vec3(float32(c.R)/255, float32(c.G)/255, float32(c.B)/255)
			if dm.MapKd != "" {
				img, ok := images[dm.MapKd]
				if !ok {
					img, _, err = imagex.OpenFS(dec.FS, dm.MapKd)
					if err != nil {
						img = nil // fall back on the material color
					}
					images[dm.MapKd] = img
				}
				mt.img = img
				if dm.Tiling.Repeat.X > 0 {
					mt.repeat = dm.Tiling.Repeat
				}
				mt.offset = dm.Tiling.Offset
			}
		}
		mi := int32(len(m.mats))
		m.mats = append(m.mats, mt)
		matIndex[name] = mi
		return mi
	}
	for oi := range dec.Objects {
		ob := &dec.Objects[oi]
		for fi := range ob.Faces {
			fc := &ob.Faces[fi]
			mi := getMat(fc.Material)
			for k := 2; k < len(fc.Vertices); k++ {
				cs := [3]int{0, k - 1, k}
				var tri [3]int32
				tt := triTex{mat: mi, hasUV: true}
				for c, ci := range cs {
					tri[c] = int32(fc.Vertices[ci])
					ui := fc.Uvs[ci]
					if ui < 0 || ui >= nuv {
						tt.hasUV = false
					} else {
						tt.uv[c] = math32.Vec2(dec.Uvs[2*ui], dec.Uvs[2*ui+1])
					}
				}
				m.Tris = append(m.Tris, tri)
				m.triTex = append(m.triTex, tt)
			}
		}
	}
	if len(m.Tris) == 0 {
		return nil, fmt.Errorf("objmorph.LoadObj: no faces in %s", fname)
	}
	return m, nil
}

// BBox returns the bounding box of the vertices used by triangles.
func (m *Mesh) BBox() math32.Box3 {
	var bb math32.Box3
	bb.SetEmpty()
	for _, t := range m.Tris {
		for _, vi := range t {
			bb.ExpandByPoint(m.Verts[vi])
		}
	}
	return bb
}

// TriColor returns the surface color of loaded triangle ti at the
// given barycentric coordinates (weights of vertices 1 and 2),
// using the texture if present, as the xyz texture shader does.
func (m *Mesh) TriColor(ti int, v, w float32) math32.Vector3 {
	if ti >= len(m.triTex) {
		return math32.Vec3(0.627, 0.627, 0.627)
	}
	tt := &m.triTex[ti]
	mt := m.mats[tt.mat]
	if mt.img == nil || !tt.hasUV {
		return mt.color
	}
	u := 1 - v - w
	uv := tt.uv[0].MulScalar(u).Add(tt.uv[1].MulScalar(v)).Add(tt.uv[2].MulScalar(w))
	// same as texture.wgsl: flip y, then tiling, then wrap
	tx := uv.X*mt.repeat.X + mt.offset.X
	ty := (1-uv.Y)*mt.repeat.Y + mt.offset.Y
	tx -= float32(math.Floor(float64(tx)))
	ty -= float32(math.Floor(float64(ty)))
	bd := mt.img.Bounds()
	px := bd.Min.X + min(int(tx*float32(bd.Dx())), bd.Dx()-1)
	py := bd.Min.Y + min(int(ty*float32(bd.Dy())), bd.Dy()-1)
	r, g, b, _ := mt.img.At(px, py).RGBA()
	return math32.Vec3(float32(r)/0xffff, float32(g)/0xffff, float32(b)/0xffff)
}

// Transform applies p' = s * (p - c) + o to all vertices, in place,
// with per-axis scaling s, and recomputes Normals if present.
func (m *Mesh) Transform(c, s, o math32.Vector3) {
	for i, p := range m.Verts {
		m.Verts[i] = p.Sub(c).Mul(s).Add(o)
	}
	if len(m.Normals) > 0 {
		m.ComputeNormals()
	}
}
