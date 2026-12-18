// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"cogentcore.org/core/base/imagex"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// objectPixels returns the number of pixels that differ from the
// background color.
func objectPixels(img image.Image) int {
	bg := img.At(0, 0)
	br, bgg, bb, _ := bg.RGBA()
	n := 0
	bd := img.Bounds()
	for y := bd.Min.Y; y < bd.Max.Y; y++ {
		for x := bd.Min.X; x < bd.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r != br || g != bgg || b != bb {
				n++
			}
		}
	}
	return n
}

// TestRender renders A, morphs, and B. Set OBJMORPH_SAVE to a
// directory to save the images there.
func TestRender(t *testing.T) {
	gu := &GUI{}
	if err := gu.Config(); err != nil {
		t.Skip("objects not available:", err)
	}
	defer os.RemoveAll(gu.tmpDir)
	save := os.Getenv("OBJMORPH_SAVE")
	pairs := [][2]string{
		{"trafficcone/trafficcone_001.obj", "banana/banana_001.obj"},
		{"fish/fish_001.obj", "car/car_sportscar_001.obj"},
		{"piano/piano_008.obj", "slrcamera/slrcamera_009.obj"},
		{"person/person_001.obj", "elephant/elephant_002.obj"},
	}
	for _, pr := range pairs {
		gu.Morph.A, gu.Morph.B = pr[0], pr[1]
		require.NoError(t, gu.Morph.Load())
		for _, tv := range []float32{0, 0.25, 0.5, 0.75, 1} {
			m := gu.Morph.Mesh(tv)
			require.NoError(t, m.WriteObj(gu.tmpDir, "view"))
			img, err := gu.Render(filepath.Join(gu.tmpDir, "view.obj"))
			require.NoError(t, err)
			assert.Greater(t, objectPixels(img), 500)
			if save != "" {
				imagex.Save(img, filepath.Join(save, gu.Morph.FileName(tv)+".png"))
			}
		}
		for _, fn := range []string{pr[0], pr[1]} {
			img, err := gu.Render(filepath.Join(gu.Morph.Path, fn))
			require.NoError(t, err)
			if save != "" {
				imagex.Save(img, filepath.Join(save, filepath.Base(fn)+".png"))
			}
		}
	}
	if save != "" {
		gu.OverlapRes = 48
		st := time.Now()
		ov := gu.ComputeOverlaps(0)
		t.Log("overlaps:", ov.Pairs.NumRows(), "pairs in", time.Since(st))
		t.Log("\n" + ov.Summary)
		for row := range 10 {
			t.Log(ov.Pairs.Column("A").StringRow(row, 0), ov.Pairs.Column("B").StringRow(row, 0),
				ov.Pairs.Column("Overlap").FloatRow(row, 0))
		}
		ct := ov.Cats
		for r := range ct.NumRows() {
			t.Log(ct.Column("Cat").StringRow(r, 0), ct.Column("Alt1").StringRow(r, 0), ct.Column("Cluster").IntRow(r, 0))
		}
	}
}
