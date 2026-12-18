// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"math/bits"
	"slices"
	"sort"
	"strings"

	"cogentcore.org/core/base/errors"
	"cogentcore.org/lab/stats/cluster"
	"cogentcore.org/lab/table"
	"cogentcore.org/lab/tensor"
	"github.com/emer/envs/v2/objmorph"
)

// Overlaps has the shape overlap analysis of all the objects.
type Overlaps struct {

	// Pairs has all pairs of objects in different categories,
	// sorted by descending overlap.
	Pairs *table.Table

	// Cats has the mean overlap between categories, as a matrix
	// with one column per category, along with the Alt1 category
	// and the Cluster from clustering the matrix. Rows and columns
	// are in the order of the cluster plot.
	Cats *table.Table

	// Plot is the cluster plot of the categories.
	Plot *table.Table

	// ARI is the adjusted Rand index between the Alt1 categories
	// and the clusters: 1 = identical, 0 = chance.
	ARI float64

	// Summary is a text summary of the results.
	Summary string
}

// newPairsTable returns an empty table for [Overlaps.Pairs].
func newPairsTable() *table.Table {
	dt := table.New("Pairs")
	dt.AddStringColumn("A")
	dt.AddStringColumn("B")
	dt.AddStringColumn("AltA")
	dt.AddStringColumn("AltB")
	dt.AddFloat32Column("Overlap")
	return dt
}

// ComputeOverlaps computes the overlap (intersection over union of
// the normalized shapes, as presented) of all pairs of objects in
// the Alt1 categories (normalized per OverlapAniso), averages it by category, and clusters the
// categories by average linkage on 1 - overlap, into nclust clusters
// (0 = the number of Alt1 categories).
func (gu *GUI) ComputeOverlaps(nclust int) *Overlaps {
	gp := gu.Morph.Grid
	gp.Res = gu.OverlapRes
	type shapeBits struct {
		obj, cat, alt string
		bits          []uint64
	}
	var shapes []*shapeBits
	for _, obj := range gu.Objects() {
		cat := strings.Split(obj, "/")[0]
		alt, ok := Alt1Cats[cat]
		if !ok {
			continue
		}
		sh, err := objmorph.LoadShape(gu.Morph.Path, obj, gu.OverlapAniso, &gp)
		if errors.Log(err) != nil {
			continue
		}
		g := sh.Grid
		bs := make([]uint64, (len(g.Dist)+63)/64)
		for i := range g.Dist {
			if g.Inside(i) {
				bs[i/64] |= 1 << (i % 64)
			}
		}
		shapes = append(shapes, &shapeBits{obj: obj, cat: cat, alt: alt, bits: bs})
	}
	var cats []string
	for _, sh := range shapes {
		if !slices.Contains(cats, sh.cat) {
			cats = append(cats, sh.cat)
		}
	}
	nc := len(cats)
	catSum := make([]float64, nc*nc)
	catN := make([]int, nc*nc)
	ov := &Overlaps{Pairs: newPairsTable()}
	dt := ov.Pairs
	for ai, sa := range shapes {
		ca := slices.Index(cats, sa.cat)
		for _, sb := range shapes[ai+1:] {
			cb := slices.Index(cats, sb.cat)
			in, un := 0, 0
			for i, a := range sa.bits {
				b := sb.bits[i]
				in += bits.OnesCount64(a & b)
				un += bits.OnesCount64(a | b)
			}
			o := 0.0
			if un > 0 {
				o = float64(in) / float64(un)
			}
			catSum[ca*nc+cb] += o
			catN[ca*nc+cb]++
			if ca != cb {
				catSum[cb*nc+ca] += o
				catN[cb*nc+ca]++
			}
			if ca == cb {
				continue
			}
			row := dt.NumRows()
			dt.SetNumRows(row + 1)
			dt.Column("A").SetStringRow(sa.obj, row, 0)
			dt.Column("B").SetStringRow(sb.obj, row, 0)
			dt.Column("AltA").SetStringRow(sa.alt, row, 0)
			dt.Column("AltB").SetStringRow(sb.alt, row, 0)
			dt.Column("Overlap").SetFloatRow(o, row, 0)
		}
	}
	dt.SortColumn("Overlap", tensor.Descending)

	// category matrix and clustering
	catOv := tensor.NewFloat64(nc, nc)
	dmat := tensor.NewFloat64(nc, nc)
	for i := range nc {
		for j := range nc {
			o := 0.0
			if n := catN[i*nc+j]; n > 0 {
				o = catSum[i*nc+j] / float64(n)
			}
			catOv.Set(o, i, j)
			if i != j {
				dmat.Set(1-o, i, j)
			}
		}
	}
	labels := tensor.NewString(nc)
	alts := make([]string, nc)
	for i, c := range cats {
		alts[i] = Alt1Cats[c]
		labels.SetString1D(c+" ("+alts[i][:1]+")", i)
	}
	root := cluster.Cluster(cluster.Avg, dmat, labels)
	ov.Plot = table.New("Cluster")
	cluster.Plot(ov.Plot, root, dmat, labels)

	var altNames []string
	for _, a := range alts {
		if !slices.Contains(altNames, a) {
			altNames = append(altNames, a)
		}
	}
	sort.Strings(altNames)
	if nclust <= 0 {
		nclust = len(altNames)
	}
	clust := cutTree(root, nclust, nc)
	altIdx := make([]int, nc)
	for i, a := range alts {
		altIdx[i] = slices.Index(altNames, a)
	}
	ov.ARI = adjustedRand(altIdx, clust)

	// order: leaves of the cluster tree, top to bottom
	order := make([]int, nc)
	ctr := 0
	root.Indexes(order, &ctr)
	ct := table.New("Categories")
	ct.AddStringColumn("Cat")
	ct.AddStringColumn("Alt1")
	ct.AddIntColumn("Cluster")
	for _, oi := range order {
		ct.AddFloat32Column(cats[oi])
	}
	ct.SetNumRows(nc)
	for r, oi := range order {
		ct.Column("Cat").SetStringRow(cats[oi], r, 0)
		ct.Column("Alt1").SetStringRow(alts[oi], r, 0)
		ct.Column("Cluster").SetIntRow(clust[oi], r, 0)
		for _, oj := range order {
			ct.Column(cats[oj]).SetFloatRow(catOv.Value(oi, oj), r, 0)
		}
	}
	ov.Cats = ct

	// summary
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d objects in %d categories; %d Alt1 categories; %d clusters (average linkage on 1 - mean overlap)\n",
		len(shapes), nc, len(altNames), nclust)
	fmt.Fprintf(&sb, "Adjusted Rand index (Alt1 vs. clusters): %.3f\n", ov.ARI)
	within, between := 0.0, 0.0
	nw, nb := 0, 0
	same := 0.0
	for i := range nc {
		same += catOv.Value(i, i)
		for j := range nc {
			if i == j {
				continue
			}
			if alts[i] == alts[j] {
				within += catOv.Value(i, j)
				nw++
			} else {
				between += catOv.Value(i, j)
				nb++
			}
		}
	}
	fmt.Fprintf(&sb, "Mean overlap: same category %.3f, same Alt1 (different category) %.3f, different Alt1 %.3f\n",
		same/float64(nc), within/max(float64(nw), 1), between/max(float64(nb), 1))
	for c := range nclust {
		var mem []string
		for _, oi := range order {
			if clust[oi] == c {
				mem = append(mem, cats[oi]+" ("+alts[oi]+")")
			}
		}
		fmt.Fprintf(&sb, "Cluster %d: %s\n", c, strings.Join(mem, ", "))
	}
	ov.Summary = sb.String()
	return ov
}

// cutTree cuts the cluster tree into k clusters, by repeatedly
// splitting the cluster with the largest distance, returning the
// cluster index of each of the n leaves. Clusters are numbered in
// the order of the leaves in the tree.
func cutTree(root *cluster.Node, k, n int) []int {
	nodes := []*cluster.Node{root}
	for len(nodes) < k {
		bi := -1
		for i, nd := range nodes {
			if !nd.IsLeaf() && (bi < 0 || nd.Dist > nodes[bi].Dist) {
				bi = i
			}
		}
		if bi < 0 {
			break
		}
		kids := nodes[bi].Kids
		nodes = slices.Replace(nodes, bi, bi+1, kids...)
	}
	clust := make([]int, n)
	for c, nd := range nodes {
		ix := make([]int, n)
		ctr := 0
		nd.Indexes(ix, &ctr)
		for _, li := range ix[:ctr] {
			clust[li] = c
		}
	}
	return clust
}

// adjustedRand returns the adjusted Rand index between two labelings.
func adjustedRand(a, b []int) float64 {
	n := len(a)
	cont := map[[2]int]int{}
	ac := map[int]int{}
	bc := map[int]int{}
	for i := range n {
		cont[[2]int{a[i], b[i]}]++
		ac[a[i]]++
		bc[b[i]]++
	}
	c2 := func(x int) float64 { return float64(x*(x-1)) / 2 }
	sij, sa, sb := 0.0, 0.0, 0.0
	for _, v := range cont {
		sij += c2(v)
	}
	for _, v := range ac {
		sa += c2(v)
	}
	for _, v := range bc {
		sb += c2(v)
	}
	exp := sa * sb / c2(n)
	mx := 0.5 * (sa + sb)
	if mx == exp {
		return 1
	}
	return (sij - exp) / (mx - exp)
}
