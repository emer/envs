// Copyright (c) 2021, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package images

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"cogentcore.org/core/base/imagex"
)

// makeImages writes simple test images in category_item_view.png format.
func makeImages(t *testing.T, dir string) {
	for ci, cat := range []string{"bird", "car", "cup"} {
		for it := range 3 {
			for vw := range 2 {
				img := image.NewRGBA(image.Rect(0, 0, 160, 160))
				for y := range 160 {
					for x := range 160 {
						img.Set(x, y, color.RGBA{uint8(40 * ci), uint8(x), uint8(y * it), 255})
					}
				}
				fn := filepath.Join(dir, fmt.Sprintf("%s_%03d_%02d.png", cat, it, vw))
				if err := imagex.Save(img, fn); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestImagesEnv(t *testing.T) {
	dir := t.TempDir()
	makeImages(t, dir)
	ev := &ImagesEnv{Name: "Train"}
	ev.Defaults()
	ev.V1c.GPU = false
	ev.ImageFile = filepath.Join(dir, "test")
	ev.Images.NTestPerCat = 1
	ev.Images.SplitByItm = true
	if err := ev.Images.OpenPath(dir, []string{".png"}, "_"); err != nil {
		t.Fatal(err)
	}
	if len(ev.Images.Cats) != 3 || len(ev.Images.FlatTrain) != 12 || len(ev.Images.FlatTest) != 6 {
		t.Fatalf("cats: %v ntrain: %d ntest: %d", ev.Images.Cats, len(ev.Images.FlatTrain), len(ev.Images.FlatTest))
	}
	if err := ev.SaveConfig(); err != nil {
		t.Fatal(err)
	}
	ev2 := &ImagesEnv{ImageFile: ev.ImageFile}
	ev2.Images.NTestPerCat = 1
	if err := ev2.OpenConfig(); err != nil {
		t.Fatal(err)
	}
	if len(ev2.Images.FlatTrain) != 12 {
		t.Errorf("OpenConfig ntrain: %d", len(ev2.Images.FlatTrain))
	}

	ev.Config(2, nil)
	ev.Init(0)
	ev.Step()
	for di := range 2 {
		st := ev.Trial(di)
		if st.Image == nil || st.Cat == "" || ev.Images.Cats[st.CatIdx] != st.Cat {
			t.Errorf("trial %d: %s %d", di, st.String(), st.CatIdx)
		}
	}
	for _, nm := range []string{"V1l16", "V1m16", "V1m8", "V1h8", "V1Cl16", "V1Cm16", "V1Cl8", "V1Cm8", "Output"} {
		st := ev.State(nm)
		if st == nil || st.Len() == 0 || st.DimSize(0) != 2 {
			t.Errorf("state %s: %v", nm, st)
		}
	}
	out := ev.State("Output")
	sum := 0.0
	for i := range out.Len() {
		sum += out.Float1D(i)
	}
	if sum != float64(2*ev.NOutPer) {
		t.Errorf("output sum: %g", sum)
	}
}
