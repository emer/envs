// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cogentcore.org/core/base/fsx"
	"cogentcore.org/lab/table"
	"cogentcore.org/lab/tensor"
)

// IndexFile is the name of the index of generated morphs in the
// generation directory.
const IndexFile = "morphs.tsv"

// GenParams are the parameters for generating a set of morphs.
type GenParams struct {

	// Dir is the directory to save morphs into: each category pair
	// is in its own catA-catB subdirectory, and IndexFile lists them all.
	Dir string

	// Ts are the morph proportions to generate.
	Ts []float32

	// NPerPair is the number of object pairs per category pair,
	// taking the pairs with the highest overlap (cleanest morphs).
	NPerPair int

	// CrossAlt only uses pairs of categories in different Alt1 categories.
	CrossAlt bool
}

func (gn *GenParams) Defaults() {
	gn.Dir = "morphs"
	gn.Ts = []float32{0.4, 0.45, 0.5, 0.55, 0.6}
	gn.NPerPair = 1
}

// Generate generates morphs between objects in different categories,
// writing them to gn.Dir, along with the IndexFile index table, which
// is also returned. Object pairs are selected by highest overlap,
// computed with the same normalization as the morphs (Morph.Aniso).
func (gu *GUI) Generate(gn *GenParams) (*table.Table, error) {
	oaniso := gu.OverlapAniso
	gu.OverlapAniso = gu.Morph.Aniso
	ov := gu.ComputeOverlaps(0)
	gu.OverlapAniso = oaniso

	ix := table.New("Morphs")
	ix.AddStringColumn("Obj")
	ix.AddStringColumn("A")
	ix.AddStringColumn("B")
	ix.AddStringColumn("CatA")
	ix.AddStringColumn("CatB")
	ix.AddStringColumn("AltA")
	ix.AddStringColumn("AltB")
	ix.AddFloat32Column("T")
	ix.AddFloat32Column("Overlap")

	pairs := ov.Pairs // sorted by descending overlap
	npair := map[string]int{}
	for row := range pairs.NumRows() {
		a := pairs.Column("A").StringRow(row, 0)
		b := pairs.Column("B").StringRow(row, 0)
		altA := pairs.Column("AltA").StringRow(row, 0)
		altB := pairs.Column("AltB").StringRow(row, 0)
		if gn.CrossAlt && altA == altB {
			continue
		}
		catA, catB := objCat(a), objCat(b)
		if catA > catB { // canonical order
			a, b, catA, catB, altA, altB = b, a, catB, catA, altB, altA
		}
		key := catA + "-" + catB
		if npair[key] >= gn.NPerPair {
			continue
		}
		npair[key]++
		gu.Morph.A, gu.Morph.B = a, b
		if err := gu.Morph.Load(); err != nil {
			return ix, err
		}
		ovl := pairs.Column("Overlap").FloatRow(row, 0)
		for _, t := range gn.Ts {
			fn, err := gu.Morph.Save(filepath.Join(gn.Dir, key), t)
			if err != nil {
				return ix, err
			}
			r := ix.NumRows()
			ix.SetNumRows(r + 1)
			ix.Column("Obj").SetStringRow(key+"/"+fn, r, 0)
			ix.Column("A").SetStringRow(a, r, 0)
			ix.Column("B").SetStringRow(b, r, 0)
			ix.Column("CatA").SetStringRow(catA, r, 0)
			ix.Column("CatB").SetStringRow(catB, r, 0)
			ix.Column("AltA").SetStringRow(altA, r, 0)
			ix.Column("AltB").SetStringRow(altB, r, 0)
			ix.Column("T").SetFloatRow(float64(t), r, 0)
			ix.Column("Overlap").SetFloatRow(ovl, r, 0)
		}
		fmt.Fprintf(os.Stderr, "%d: %s %.3f\n", len(npair), key, ovl)
	}
	ix.SortColumns(tensor.Ascending, tensor.StableSort, "Obj")
	err := ix.SaveCSV(fsx.Filename(filepath.Join(gn.Dir, IndexFile)), tensor.Tab, table.Headers)
	return ix, err
}

// objCat returns the category of cat/file.obj.
func objCat(obj string) string {
	return strings.Split(obj, "/")[0]
}
