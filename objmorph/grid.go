// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objmorph

import (
	"math"
	"slices"

	"cogentcore.org/core/math32"
)

// GridParams are the parameters for computing a [Grid].
type GridParams struct {

	// Res is the number of grid points along each axis.
	Res int `default:"96" min:"16"`

	// Margin is the number of grid points outside of the unit cube
	// that holds the normalized object, on each side.
	Margin int `default:"3" min:"2"`

	// GapClose is the distance from the surface, in grid units,
	// within which grid points block the flood fill that determines
	// the outside. Larger values close bigger holes in the meshes,
	// at the cost of filling in concavities.
	GapClose float32 `default:"0.75"`

	// Votes is the number of the 6 axis-aligned rays from a point
	// (in the + and - directions along each axis) that must cross the
	// surface an odd number of times for a point that is reachable
	// from the outside by the flood fill to count as inside. This
	// handles meshes with holes, which the flood fill leaks through.
	Votes int `default:"4" min:"1" max:"7"`

	// Thick is the iso-surface level, in grid units, at which the
	// surface is extracted: open surfaces (e.g., sails) become
	// slabs 2*Thick thick, and solids grow by Thick.
	Thick float32 `default:"0.75"`
}

func (gp *GridParams) Defaults() {
	gp.Res = 96
	gp.Margin = 3
	gp.GapClose = 0.75
	gp.Votes = 4
	gp.Thick = 0.75
}

// Grid is a signed distance field (negative inside) with surface
// colors, on a regular cubic grid of points centered on the origin,
// in the normalized object frame where the object fits in the unit
// cube centered on the origin.
type Grid struct {

	// N is the number of points along each axis.
	N int

	// H is the grid spacing.
	H float32

	// Min is the coordinate of the first point on each axis
	// (the grid is symmetric: Min = -(N-1)*H/2).
	Min float32

	// Iso is the iso-surface level, = Thick * H.
	Iso float32

	// Dist is the signed distance to the surface at each point,
	// indexed by [Grid.Index].
	Dist []float32

	// Colors is the color of the nearest surface point.
	Colors []math32.Vector3
}

// Index returns the index of point i,j,k (x,y,z).
func (g *Grid) Index(i, j, k int) int {
	return (k*g.N+j)*g.N + i
}

// Pos returns the position of point i,j,k.
func (g *Grid) Pos(i, j, k int) math32.Vector3 {
	return math32.Vec3(g.Min+float32(i)*g.H, g.Min+float32(j)*g.H, g.Min+float32(k)*g.H)
}

// Inside returns whether the point at index is inside the surface.
func (g *Grid) Inside(idx int) bool {
	return g.Dist[idx] < g.Iso
}

// Normalize returns the center and scale that map the mesh into the
// unit cube centered on the origin: p' = (p - center) * scale.
// If aniso, each axis is scaled separately to fill the cube,
// except that axes with less than minExtent of the largest extent
// are scaled to minExtent; otherwise the scale is uniform.
func Normalize(m *Mesh, aniso bool, minExtent float32) (center, scale math32.Vector3) {
	bb := m.BBox()
	center = bb.Min.Add(bb.Max).MulScalar(0.5)
	sz := bb.Max.Sub(bb.Min)
	mx := max(sz.X, sz.Y, sz.Z)
	if mx <= 0 {
		return center, math32.Vec3(1, 1, 1)
	}
	if !aniso {
		return center, math32.Vec3(1, 1, 1).DivScalar(mx)
	}
	ax := func(x float32) float32 {
		return 1 / max(x, minExtent*mx)
	}
	return center, math32.Vec3(ax(sz.X), ax(sz.Y), ax(sz.Z))
}

// NewGrid computes the signed distance [Grid] for the given mesh,
// which must already be in the normalized frame (see [Normalize]).
func NewGrid(m *Mesh, gp *GridParams) *Grid {
	n := gp.Res
	g := &Grid{N: n}
	g.H = 1 / float32(n-1-2*gp.Margin)
	g.Min = -0.5 * float32(n-1) * g.H
	g.Iso = gp.Thick * g.H
	nt := n * n * n
	inf := float32(math.MaxFloat32)

	// exact distances in a band around each triangle
	const band = 2
	bandD := float32(band) * g.H
	best := make([]float32, nt) // squared distance
	for i := range best {
		best[i] = inf
	}
	near := make([]math32.Vector3, nt)
	nearTri := make([]int32, nt)
	nearBary := make([]math32.Vector2, nt)
	toIdx := func(x float32) int {
		return int(math.Floor(float64((x - g.Min) / g.H)))
	}
	for ti, t := range m.Tris {
		a, b, c := m.Verts[t[0]], m.Verts[t[1]], m.Verts[t[2]]
		if b.Sub(a).Cross(c.Sub(a)).Length() < 1e-12 {
			continue // degenerate
		}
		mn := a.Min(b).Min(c).SubScalar(bandD)
		mx := a.Max(b).Max(c).AddScalar(bandD)
		i0, j0, k0 := max(toIdx(mn.X), 0), max(toIdx(mn.Y), 0), max(toIdx(mn.Z), 0)
		i1, j1, k1 := min(toIdx(mx.X)+1, n-1), min(toIdx(mx.Y)+1, n-1), min(toIdx(mx.Z)+1, n-1)
		for k := k0; k <= k1; k++ {
			for j := j0; j <= j1; j++ {
				for i := i0; i <= i1; i++ {
					p := g.Pos(i, j, k)
					cp, v, w := closestPtTri(p, a, b, c)
					d2 := p.Sub(cp).LengthSquared()
					idx := g.Index(i, j, k)
					if d2 < best[idx] {
						best[idx] = d2
						near[idx] = cp
						nearTri[idx] = int32(ti)
						nearBary[idx] = math32.Vec2(v, w)
					}
				}
			}
		}
	}

	// feature transform from the band points, which are exact
	f := make([]float32, nt)
	feat := make([]int32, nt)
	for i := range f {
		if best[i] <= bandD*bandD {
			f[i] = 0
			feat[i] = int32(i)
		} else {
			f[i] = inf
			feat[i] = -1
		}
	}
	featureTransform(n, f, feat)

	g.Dist = make([]float32, nt)
	g.Colors = make([]math32.Vector3, nt)
	for k := range n {
		for j := range n {
			for i := range n {
				idx := g.Index(i, j, k)
				s := feat[idx]
				if s < 0 { // no surface at all
					g.Dist[idx] = inf
					continue
				}
				g.Dist[idx] = g.Pos(i, j, k).Sub(near[s]).Length()
				bc := nearBary[s]
				g.Colors[idx] = m.TriColor(int(nearTri[s]), bc.X, bc.Y)
			}
		}
	}

	// sign: flood fill the outside from the boundary
	block := gp.GapClose * g.H
	outside := make([]bool, nt)
	queue := make([]int32, 0, nt/4)
	push := func(i, j, k int) {
		idx := g.Index(i, j, k)
		if outside[idx] || g.Dist[idx] <= block {
			return
		}
		outside[idx] = true
		queue = append(queue, int32(idx))
	}
	for a := range n {
		for b := range n {
			push(0, a, b)
			push(n-1, a, b)
			push(a, 0, b)
			push(a, n-1, b)
			push(a, b, 0)
			push(a, b, n-1)
		}
	}
	for len(queue) > 0 {
		idx := int(queue[len(queue)-1])
		queue = queue[:len(queue)-1]
		i := idx % n
		j := (idx / n) % n
		k := idx / (n * n)
		if i > 0 {
			push(i-1, j, k)
		}
		if i < n-1 {
			push(i+1, j, k)
		}
		if j > 0 {
			push(i, j-1, k)
		}
		if j < n-1 {
			push(i, j+1, k)
		}
		if k > 0 {
			push(i, j, k-1)
		}
		if k < n-1 {
			push(i, j, k+1)
		}
	}
	votes := rayVotes(m, g)
	for idx := range nt {
		if g.Dist[idx] <= block {
			continue
		}
		if !outside[idx] || int(votes[idx]) >= gp.Votes {
			g.Dist[idx] = -g.Dist[idx]
		}
	}
	return g
}

// rayVotes returns, for each grid point, the number of the 6 rays
// along the + and - directions of each axis that cross the surface
// an odd number of times. Crossings at nearly the same position are
// counted once, so duplicated (e.g., two-sided) faces count once.
func rayVotes(m *Mesh, g *Grid) []uint8 {
	n := g.N
	votes := make([]uint8, n*n*n)
	hits := make([][]float32, n*n)
	const jitter = 1.0e-3 // avoid lines through vertices and edges
	coord := func(i int) float32 { return g.Min + float32(i)*g.H }
	toIdx := func(x float32) int {
		return int(math.Floor(float64((x - g.Min) / g.H)))
	}
	for a := range 3 {
		u, v := (a+1)%3, (a+2)%3
		for i := range hits {
			hits[i] = hits[i][:0]
		}
		for _, t := range m.Tris {
			ps := [3]math32.Vector3{m.Verts[t[0]], m.Verts[t[1]], m.Verts[t[2]]}
			u0, v0 := ps[0].Dim(math32.Dims(u)), ps[0].Dim(math32.Dims(v))
			u1, v1 := ps[1].Dim(math32.Dims(u)), ps[1].Dim(math32.Dims(v))
			u2, v2 := ps[2].Dim(math32.Dims(u)), ps[2].Dim(math32.Dims(v))
			den := (v1-v2)*(u0-u2) + (u2-u1)*(v0-v2)
			if math32.Abs(den) < 1e-12 {
				continue // edge-on
			}
			iu0, iu1 := max(toIdx(min(u0, u1, u2))-1, 0), min(toIdx(max(u0, u1, u2))+1, n-1)
			iv0, iv1 := max(toIdx(min(v0, v1, v2))-1, 0), min(toIdx(max(v0, v1, v2))+1, n-1)
			for iv := iv0; iv <= iv1; iv++ {
				pv := coord(iv) + jitter*g.H
				for iu := iu0; iu <= iu1; iu++ {
					pu := coord(iu) + 0.7*jitter*g.H
					b0 := ((v1-v2)*(pu-u2) + (u2-u1)*(pv-v2)) / den
					b1 := ((v2-v0)*(pu-u2) + (u0-u2)*(pv-v2)) / den
					b2 := 1 - b0 - b1
					if b0 < 0 || b1 < 0 || b2 < 0 {
						continue
					}
					x := b0*ps[0].Dim(math32.Dims(a)) + b1*ps[1].Dim(math32.Dims(a)) + b2*ps[2].Dim(math32.Dims(a))
					li := iv*n + iu
					hits[li] = append(hits[li], x)
				}
			}
		}
		var pt [3]int
		for iv := range n {
			for iu := range n {
				hs := hits[iv*n+iu]
				if len(hs) == 0 {
					continue
				}
				slices.Sort(hs)
				dd := hs[:1]
				for _, h := range hs[1:] {
					if h-dd[len(dd)-1] > 1.0e-4*g.H {
						dd = append(dd, h)
					}
				}
				nh := len(dd)
				below := 0
				pt[u], pt[v] = iu, iv
				for ia := range n {
					x := coord(ia)
					for below < nh && dd[below] < x {
						below++
					}
					pt[a] = ia
					idx := g.Index(pt[0], pt[1], pt[2])
					votes[idx] += uint8(below%2 + (nh-below)%2)
				}
			}
		}
	}
	return votes
}

// Blend returns the grid (1-t)*g + t*o, for both distance and color.
// The grids must have the same geometry.
func (g *Grid) Blend(o *Grid, t float32) *Grid {
	bg := &Grid{N: g.N, H: g.H, Min: g.Min, Iso: (1-t)*g.Iso + t*o.Iso}
	nt := len(g.Dist)
	bg.Dist = make([]float32, nt)
	bg.Colors = make([]math32.Vector3, nt)
	for i := range nt {
		bg.Dist[i] = (1-t)*g.Dist[i] + t*o.Dist[i]
		bg.Colors[i] = g.Colors[i].MulScalar(1 - t).Add(o.Colors[i].MulScalar(t))
	}
	return bg
}

// Overlap returns the intersection over union of the insides of
// the two grids (which must have the same geometry).
func Overlap(a, b *Grid) float32 {
	in, un := 0, 0
	for i := range a.Dist {
		ai, bi := a.Inside(i), b.Inside(i)
		if ai && bi {
			in++
		}
		if ai || bi {
			un++
		}
	}
	if un == 0 {
		return 0
	}
	return float32(in) / float32(un)
}

// closestPtTri returns the closest point on triangle abc to p,
// and its barycentric weights for b and c (Ericson, Real-Time
// Collision Detection, 5.1.5).
func closestPtTri(p, a, b, c math32.Vector3) (math32.Vector3, float32, float32) {
	ab := b.Sub(a)
	ac := c.Sub(a)
	ap := p.Sub(a)
	d1 := ab.Dot(ap)
	d2 := ac.Dot(ap)
	if d1 <= 0 && d2 <= 0 {
		return a, 0, 0
	}
	bp := p.Sub(b)
	d3 := ab.Dot(bp)
	d4 := ac.Dot(bp)
	if d3 >= 0 && d4 <= d3 {
		return b, 1, 0
	}
	vc := d1*d4 - d3*d2
	if vc <= 0 && d1 >= 0 && d3 <= 0 {
		v := d1 / (d1 - d3)
		return a.Add(ab.MulScalar(v)), v, 0
	}
	cp := p.Sub(c)
	d5 := ab.Dot(cp)
	d6 := ac.Dot(cp)
	if d6 >= 0 && d5 <= d6 {
		return c, 0, 1
	}
	vb := d5*d2 - d1*d6
	if vb <= 0 && d2 >= 0 && d6 <= 0 {
		w := d2 / (d2 - d6)
		return a.Add(ac.MulScalar(w)), 0, w
	}
	va := d3*d6 - d5*d4
	if va <= 0 && (d4-d3) >= 0 && (d5-d6) >= 0 {
		w := (d4 - d3) / ((d4 - d3) + (d5 - d6))
		return b.Add(c.Sub(b).MulScalar(w)), 1 - w, w
	}
	denom := 1 / (va + vb + vc)
	v := vb * denom
	w := vc * denom
	return a.Add(ab.MulScalar(v)).Add(ac.MulScalar(w)), v, w
}

// featureTransform computes, for each point of the n^3 grid, the
// nearest seed point (f == 0; others are +Inf), in grid units,
// using the separable exact Euclidean distance transform of
// Felzenszwalb & Huttenlocher (2012), tracking the source index.
// On return, feat has the index of the nearest seed (-1 if none),
// and f the squared distance to it.
func featureTransform(n int, f []float32, feat []int32) {
	lf := make([]float64, n)
	lfeat := make([]int32, n)
	od := make([]float64, n)
	ofeat := make([]int32, n)
	v := make([]int, n)
	z := make([]float64, n+1)
	strides := []int{1, n, n * n}
	for _, st := range strides {
		// iterate over all lines along this axis
		for a := range n {
			for b := range n {
				var base int
				switch st {
				case 1:
					base = (b*n + a) * n
				case n:
					base = b*n*n + a
				default:
					base = b*n + a
				}
				for q := range n {
					lf[q] = float64(f[base+q*st])
					lfeat[q] = feat[base+q*st]
				}
				dt1d(n, lf, lfeat, od, ofeat, v, z)
				for q := range n {
					f[base+q*st] = float32(od[q])
					feat[base+q*st] = ofeat[q]
				}
			}
		}
	}
}

// dt1d is the 1D squared distance transform with source tracking.
func dt1d(n int, f []float64, feat []int32, d []float64, ofeat []int32, v []int, z []float64) {
	const inf = math.MaxFloat32
	k := -1
	for q := range n {
		if f[q] >= inf {
			continue
		}
		fq := f[q] + float64(q*q)
		var s float64
		for k >= 0 {
			vk := v[k]
			s = (fq - (f[vk] + float64(vk*vk))) / float64(2*q-2*vk)
			if s <= z[k] {
				k--
				continue
			}
			break
		}
		k++
		v[k] = q
		if k == 0 {
			z[k] = math.Inf(-1)
		} else {
			z[k] = s
		}
		z[k+1] = math.Inf(1)
	}
	if k < 0 {
		for q := range n {
			d[q] = inf
			ofeat[q] = -1
		}
		return
	}
	k = 0
	for q := range n {
		for z[k+1] < float64(q) {
			k++
		}
		vk := v[k]
		dq := float64(q - vk)
		d[q] = dq*dq + f[vk]
		ofeat[q] = feat[vk]
	}
}
