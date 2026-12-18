// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objmorph

import (
	"cogentcore.org/core/math32"
)

// SurfaceNet extracts the iso-surface of the grid at its Iso level
// as a triangle mesh, using naive surface nets: one vertex per cell
// that the surface crosses, at the mean of the edge crossings, and
// one quad (two triangles) per grid edge that crosses the surface.
// Vertex colors are interpolated the same way, and normals are
// area-weighted face normals. The mesh is in the normalized frame.
func (g *Grid) SurfaceNet() *Mesh {
	n := g.N
	nc := n - 1
	cellIdx := func(i, j, k int) int { return (k*nc+j)*nc + i }
	vid := make([]int32, nc*nc*nc)
	m := &Mesh{}
	iso := g.Iso
	// cube corner offsets and the 12 edges between them
	corners := [8][3]int{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}, {1, 1, 0}, {0, 0, 1}, {1, 0, 1}, {0, 1, 1}, {1, 1, 1}}
	edges := [12][2]int{{0, 1}, {2, 3}, {4, 5}, {6, 7}, {0, 2}, {1, 3}, {4, 6}, {5, 7}, {0, 4}, {1, 5}, {2, 6}, {3, 7}}
	var cv [8]float32
	var ci [8]int
	for k := range nc {
		for j := range nc {
			for i := range nc {
				c := cellIdx(i, j, k)
				vid[c] = -1
				nin := 0
				for q, o := range corners {
					idx := g.Index(i+o[0], j+o[1], k+o[2])
					ci[q] = idx
					cv[q] = g.Dist[idx] - iso
					if cv[q] < 0 {
						nin++
					}
				}
				if nin == 0 || nin == 8 {
					continue
				}
				var pos, clr math32.Vector3
				ne := 0
				for _, e := range edges {
					a, b := e[0], e[1]
					if (cv[a] < 0) == (cv[b] < 0) {
						continue
					}
					t := cv[a] / (cv[a] - cv[b])
					oa, ob := corners[a], corners[b]
					pa := math32.Vec3(float32(oa[0]), float32(oa[1]), float32(oa[2]))
					pb := math32.Vec3(float32(ob[0]), float32(ob[1]), float32(ob[2]))
					pos = pos.Add(pa.Add(pb.Sub(pa).MulScalar(t)))
					ca, cb := g.Colors[ci[a]], g.Colors[ci[b]]
					clr = clr.Add(ca.Add(cb.Sub(ca).MulScalar(t)))
					ne++
				}
				pos = pos.DivScalar(float32(ne))
				clr = clr.DivScalar(float32(ne))
				p := g.Pos(i, j, k).Add(pos.MulScalar(g.H))
				vid[c] = int32(len(m.Verts))
				m.Verts = append(m.Verts, p)
				m.Colors = append(m.Colors, clr)
			}
		}
	}
	// quads for each grid edge crossing the surface: the 4 cells that
	// share the edge all have vertices.
	axes := [3][3]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for d := range 3 {
		u, v := (d+1)%3, (d+2)%3
		eu, ev := axes[u], axes[v]
		ed := axes[d]
		out := math32.Vec3(float32(ed[0]), float32(ed[1]), float32(ed[2]))
		for k := range n {
			for j := range n {
				for i := range n {
					p := [3]int{i, j, k}
					if p[d] >= nc || p[u] < 1 || p[u] >= nc || p[v] < 1 || p[v] >= nc {
						continue
					}
					in0 := g.Dist[g.Index(i, j, k)] < iso
					in1 := g.Dist[g.Index(i+ed[0], j+ed[1], k+ed[2])] < iso
					if in0 == in1 {
						continue
					}
					cell := func(du, dv int) int32 {
						return vid[cellIdx(i-du*eu[0]-dv*ev[0], j-du*eu[1]-dv*ev[1], k-du*eu[2]-dv*ev[2])]
					}
					c00, c10, c11, c01 := cell(0, 0), cell(1, 0), cell(1, 1), cell(0, 1)
					t1 := [3]int32{c00, c10, c11}
					t2 := [3]int32{c00, c11, c01}
					// orient so that normals point outside: +d if inside at p
					nrm := m.Verts[c10].Sub(m.Verts[c00]).Cross(m.Verts[c11].Sub(m.Verts[c00]))
					dir := out
					if !in0 {
						dir = out.Negate()
					}
					if nrm.Dot(dir) < 0 {
						t1 = [3]int32{c00, c11, c10}
						t2 = [3]int32{c00, c01, c11}
					}
					m.Tris = append(m.Tris, t1, t2)
				}
			}
		}
	}
	m.ComputeNormals()
	return m
}

// ComputeNormals sets per-vertex normals from area-weighted face normals.
func (m *Mesh) ComputeNormals() {
	m.Normals = make([]math32.Vector3, len(m.Verts))
	for _, t := range m.Tris {
		a, b, c := m.Verts[t[0]], m.Verts[t[1]], m.Verts[t[2]]
		fn := b.Sub(a).Cross(c.Sub(a))
		for _, vi := range t {
			m.Normals[vi] = m.Normals[vi].Add(fn)
		}
	}
	for i, nv := range m.Normals {
		if l := nv.Length(); l > 0 {
			m.Normals[i] = nv.DivScalar(l)
		}
	}
}
