// Copyright (c) 2025, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package saccade

import (
	"testing"

	"cogentcore.org/lab/base/randx"
	"github.com/stretchr/testify/assert"
)

func TestSaccade(t *testing.T) {
	sc := &Saccade{}
	sc.Defaults()
	sc.TrajLenRange.Set(8, 8)
	sc.Rand = randx.NewSysRand(1)
	sc.AddRows = true
	sc.Init()
	nsac := 0
	for i := range 800 {
		sc.Step()
		assert.Equal(t, i%8, sc.Tick.Cur)
		if sc.NewSac {
			nsac++
		}
		assert.LessOrEqual(t, sc.ObjPos.Abs().X, float32(1))
		assert.LessOrEqual(t, sc.ObjPos.Abs().Y, float32(1))
		assert.LessOrEqual(t, sc.EyePos.Abs().X, float32(1))
		assert.LessOrEqual(t, sc.EyePos.Abs().Y, float32(1))
		// object stays in view
		assert.LessOrEqual(t, sc.ObjViewPos.Abs().X, sc.ViewPct)
		assert.LessOrEqual(t, sc.ObjViewPos.Abs().Y, sc.ViewPct)
	}
	assert.Equal(t, 801, sc.Table.NumRows()) // Init leaves an empty first row
	assert.Equal(t, 400, nsac)               // FixDur = 2
	wt := sc.Table.Column("World").RowTensor(800)
	sum := 0.0
	for i := range wt.Len() {
		sum += wt.Float1D(i)
	}
	assert.Equal(t, 1.0, sum)
}
