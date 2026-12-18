// Copyright (c) 2025, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package obj3d

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"cogentcore.org/lab/base/randx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makeObjs makes a directory of category subdirectories with empty .obj files.
func makeObjs(t *testing.T, cats []string, nper int) string {
	dir := t.TempDir()
	for _, cat := range cats {
		cd := filepath.Join(dir, cat)
		require.NoError(t, os.MkdirAll(cd, 0755))
		for i := range nper {
			fn := filepath.Join(cd, fmt.Sprintf("%s_%03d.obj", cat, i))
			require.NoError(t, os.WriteFile(fn, nil, 0644))
			// .mtl files are ignored
			require.NoError(t, os.WriteFile(fn[:len(fn)-4]+".mtl", nil, 0644))
		}
	}
	// a category dir with no objects is dropped
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "empty"), 0755))
	return dir
}

func TestOpenSplit(t *testing.T) {
	cats := []string{"banana", "car", "chair"}
	ob := &Obj3D{NTestPerCat: 2, Rand: randx.NewSysRand(1)}
	require.NoError(t, ob.OpenPath(makeObjs(t, cats, 5)))
	assert.Equal(t, cats, ob.Cats)
	assert.Len(t, ob.FlatAll, 15)
	assert.Len(t, ob.FlatTrain, 9)
	assert.Len(t, ob.FlatTest, 6)
	for ci, cat := range cats {
		assert.Len(t, ob.ObjFilesTrain[ci], 3)
		assert.Len(t, ob.ObjFilesTest[ci], 2)
		for _, fn := range ob.ObjFilesTest[ci] {
			assert.NotContains(t, ob.ObjFilesTrain[ci], fn, cat)
		}
	}
	assert.Contains(t, ob.FlatAll, "car/car_002.obj")

	ob.SelectCats([]string{"car", "chair"})
	assert.Equal(t, []string{"car", "chair"}, ob.Cats)
	assert.Len(t, ob.FlatAll, 10)

	ob.DeleteCats([]string{"chair"})
	assert.Equal(t, []string{"car"}, ob.Cats)

	ob.SelectObjs([]string{"car_000", "car_001", "car_002", "car_003"})
	assert.Len(t, ob.FlatAll, 4)
	ob.DeleteObjs([]string{"car_003"})
	assert.Len(t, ob.FlatAll, 3)
	assert.Len(t, ob.FlatTrain, 1)
	assert.Len(t, ob.FlatTest, 2)

	assert.Error(t, ob.OpenPath(filepath.Join(t.TempDir(), "none")))
}

func TestCatProps(t *testing.T) {
	ob := &Obj3D{}
	require.NoError(t, ob.OpenCatPropsFS(Content, CU3DCatPropsFile))
	assert.Equal(t, 101, ob.ObjCatProps.NumRows())
	v, err := ob.CatProp("airplane", "z_offset")
	require.NoError(t, err)
	assert.Equal(t, -10.0, v)
	v, err = ob.CatProp("banana", "y_rot_mirror")
	require.NoError(t, err)
	assert.Equal(t, 1.0, v)
	_, err = ob.CatProp("nonesuch", "z_offset")
	assert.Error(t, err)
	_, err = ob.CatProp("banana", "nonesuch")
	assert.Error(t, err)
	for _, cat := range Objs20 {
		_, err = ob.CatProp(cat, "y_rot_mirror")
		assert.NoError(t, err, cat)
	}
}
