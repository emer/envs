// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path"
	"path/filepath"

	"cogentcore.org/core/base/fsx"
	"cogentcore.org/lab/table"
	"cogentcore.org/lab/tensor"
	"github.com/emer/envs/v2/objmorph"
)

// GenControls makes the controls for the morphs in the given directory, as
// listed in its IndexFile: the objects A and B of each morph pair by
// themselves, i.e., at T = 0 and 1. There are two sets, each used in the same
// way as the morphs, with its own IndexFile:
//
//   - morphs_orig has only an IndexFile, for the original objects in mp.Path.
//
//   - morphs_remesh has the objects made in the same way as the morphs, with
//     the distance grids, to separate the effects of that from those of the
//     morphing. Each object is only there once, in its category directory.
//
// Each pair has its own rows, with its categories A and B. As the Obj must be
// unique, and start with catA-catB/ as for the morphs, it is a path of the
// form catA-catB/../cat/file.obj, relative to the directory of the IndexFile.
// The number of rows of each index is returned.
func GenControls(mp *objmorph.Morph, morphs string) (int, error) {
	morphs = filepath.Clean(morphs)
	origDir, remeshDir := morphs+"_orig", morphs+"_remesh"
	objs, err := filepath.Rel(origDir, mp.Path)
	if err != nil {
		return 0, err
	}
	src := table.New("Morphs")
	if err := src.OpenCSV(fsx.Filename(filepath.Join(morphs, IndexFile)), tensor.Tab); err != nil {
		return 0, err
	}
	orig, remesh := table.New("Orig"), table.New("Remesh")
	strs := []string{"Obj", "A", "B", "CatA", "CatB", "AltA", "AltB"}
	for _, ix := range []*table.Table{orig, remesh} {
		for _, nm := range strs {
			ix.AddStringColumn(nm)
		}
		ix.AddFloat32Column("T")
		ix.AddFloat32Column("Overlap")
	}
	add := func(ix *table.Table, row, t int, obj string) {
		r := ix.NumRows()
		ix.SetNumRows(r + 1)
		ix.Column("Obj").SetStringRow(obj, r, 0)
		for _, nm := range strs[1:] {
			ix.Column(nm).SetStringRow(src.Column(nm).StringRow(row, 0), r, 0)
		}
		ix.Column("T").SetFloatRow(float64(t), r, 0)
		ix.Column("Overlap").SetFloatRow(src.Column("Overlap").FloatRow(row, 0), r, 0)
	}

	done := map[string]bool{} // pairs and objects
	for row := range src.NumRows() {
		str := func(nm string) string { return src.Column(nm).StringRow(row, 0) }
		pair := str("A") + " " + str("B")
		if done[pair] {
			continue
		}
		done[pair] = true
		for t, obj := range []string{str("A"), str("B")} {
			if !done[obj] {
				done[obj] = true
				if err := remeshObj(mp, obj, remeshDir); err != nil {
					return 0, err
				}
			}
			key := str("CatA") + "-" + str("CatB") + "/../"
			add(orig, row, t, key+filepath.ToSlash(objs)+"/"+obj)
			add(remesh, row, t, key+obj)
		}
	}
	if err := os.MkdirAll(origDir, 0755); err != nil {
		return 0, err
	}
	if err := orig.SaveCSV(fsx.Filename(filepath.Join(origDir, IndexFile)), tensor.Tab, table.Headers); err != nil {
		return 0, err
	}
	return remesh.NumRows(), remesh.SaveCSV(fsx.Filename(filepath.Join(remeshDir, IndexFile)), tensor.Tab, table.Headers)
}

// remeshObj writes the given object (cat/file.obj in mp.Path) to dir, with the
// same name, made as for a morph with T = 0 (which does not depend on B).
func remeshObj(mp *objmorph.Morph, obj, dir string) error {
	mp.A, mp.B = obj, obj
	if err := mp.Load(); err != nil {
		return err
	}
	return mp.Mesh(0).WriteObj(filepath.Join(dir, path.Dir(obj)), mp.SA.Name())
}
