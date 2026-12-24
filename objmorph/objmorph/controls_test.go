// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"testing"

	"cogentcore.org/core/base/fsx"
	"cogentcore.org/lab/table"
	"cogentcore.org/lab/tensor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestControls makes the controls for the morphs of 2 pairs that share an
// object, and checks that the objects render as the originals do.
func TestControls(t *testing.T) {
	gu := &GUI{}
	if err := gu.Config(); err != nil {
		t.Skip("objects not available:", err)
	}
	defer os.RemoveAll(gu.tmpDir)
	gu.Morph.Grid.Res = 64
	dir := filepath.Join(t.TempDir(), "morphs")
	require.NoError(t, os.MkdirAll(dir, 0755))
	hdr := "$Obj\t$A\t$B\t$CatA\t$CatB\t$AltA\t$AltB\t%T\t%Overlap\n"
	row := func(b, cat, alt, tv string) string {
		return "banana-" + cat + "/x_" + b + tv + ".obj\tbanana/banana_005.obj\t" + cat + "/" + b + ".obj\tbanana\t" + cat + "\t4-horiz\t" + alt + "\t" + tv + "\t0.5\n"
	}
	ixs := hdr + row("car_convertible_002", "car", "3-wheels", "0.4") + row("car_convertible_002", "car", "3-wheels", "0.6") + row("fish_001", "fish", "4-horiz", "0.4")
	require.NoError(t, os.WriteFile(filepath.Join(dir, IndexFile), []byte(ixs), 0644))

	n, err := GenControls(&gu.Morph, dir)
	require.NoError(t, err)
	require.Equal(t, 4, n)
	for _, sub := range []string{"_orig", "_remesh"} {
		ix := table.New()
		require.NoError(t, ix.OpenCSV(fsx.Filename(filepath.Join(dir+sub, IndexFile)), tensor.Tab))
		require.Equal(t, 4, ix.NumRows())
		objs := map[string]bool{}
		for r := range ix.NumRows() {
			obj := ix.Column("Obj").StringRow(r, 0)
			objs[obj] = true
			assert.Equal(t, ix.Column("CatA").StringRow(r, 0)+"-"+ix.Column("CatB").StringRow(r, 0), objCat(obj))
			which := []string{"A", "B"}[int(ix.Column("T").FloatRow(r, 0))]
			orig, err := gu.Render(filepath.Join(gu.Morph.Path, ix.Column(which).StringRow(r, 0)))
			require.NoError(t, err)
			img, err := gu.Render(filepath.Join(dir+sub, obj))
			require.NoError(t, err)
			if sub == "_orig" {
				assert.Equal(t, orig, img)
			} else {
				assert.InEpsilon(t, objectPixels(orig), objectPixels(img), 0.2, obj)
			}
		}
		assert.Len(t, objs, 4) // unique
	}
}
