// Copyright (c) 2025, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package obj3dsac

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

// TestRun renders a short run of trials to a temp dir, and checks that
// the saved data can be loaded by the Obj3DSacEnv table loader.
// Set OBJ3DSAC_SAVE to a directory to keep the images.
func TestRun(t *testing.T) {
	ob := &Obj3DSac{}
	ob.Defaults()
	if !fsx.Exists(ob.Objs.Path) {
		t.Skip("objects not found at:", ob.Objs.Path)
	}
	ob.SaveDir = os.Getenv("OBJ3DSAC_SAVE")
	if ob.SaveDir == "" {
		ob.SaveDir = t.TempDir()
	}
	ob.NTrials = 3
	ob.NEpcs = 1
	require.NoError(t, ob.Config())
	ob.Step()
	assert.Greater(t, objectPixels(ob.Background, ob.Image), 100, "blank image")
	ob.Init()
	assert.Len(t, ob.Objs.Cats, 20)
	assert.Len(t, ob.Objs.FlatAll, 196) // Objs20orig, as in CU3D_100_20obj8inst_8tick4sac
	assert.Len(t, ob.Objs.FlatTrain, 156)
	ob.Run()

	dir := filepath.Join(ob.SaveDir, "train")
	dt := table.New()
	require.NoError(t, dt.OpenCSV(fsx.Filename(filepath.Join(dir, "data.tsv")), tensor.Tab))
	assert.Equal(t, 3*8, dt.NumRows())
	for i := range dt.NumRows() {
		assert.Equal(t, i%8, dt.Column("Tick").IntRow(i, 0))
		assert.True(t, fsx.Exists(filepath.Join(dir, dt.Column("ImgFile").StringRow(i, 0))))
	}
	assert.Equal(t, 2, dt.Column("EyePos").DimSize(1))
}
