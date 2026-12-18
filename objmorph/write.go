// Copyright (c) 2026, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package objmorph

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"cogentcore.org/core/base/imagex"
	"cogentcore.org/core/math32"
)

// PaletteFile is the name of the shared palette texture that
// colors the faces of written meshes.
const PaletteFile = "objmorph_palette.png"

// palette texture: 5 bits per channel = 32768 colors, one texel each.
const (
	palBits = 5
	palLev  = 1 << palBits
	palW    = 256
	palH    = palLev * palLev * palLev / palW
)

// paletteIndex returns the quantized palette index for color c (0-1).
func paletteIndex(c math32.Vector3) int {
	q := func(x float32) int {
		return min(max(int(x*(palLev-1)+0.5), 0), palLev-1)
	}
	return (q(c.X)*palLev+q(c.Y))*palLev + q(c.Z)
}

// PaletteImage returns the palette texture image.
func PaletteImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, palW, palH))
	lv := func(x int) uint8 { return uint8((x*255 + (palLev-1)/2) / (palLev - 1)) }
	for idx := range palLev * palLev * palLev {
		b := idx % palLev
		g := (idx / palLev) % palLev
		r := idx / (palLev * palLev)
		img.SetRGBA(idx%palW, idx/palW, color.RGBA{lv(r), lv(g), lv(b), 255})
	}
	return img
}

// paletteUV returns the texture coordinates of the center of the
// texel for palette index idx, given the y flip in the xyz texture shader.
func paletteUV(idx int) (u, v float32) {
	x, y := idx%palW, idx/palW
	return (float32(x) + 0.5) / palW, 1 - (float32(y)+0.5)/palH
}

// WriteObj writes the mesh (which must have per-vertex Colors) to
// dir/name.obj and dir/name.mtl, with each face colored by the mean
// of its vertex colors, via the shared [PaletteFile] texture,
// which is written to dir if it does not exist.
func (m *Mesh) WriteObj(dir, name string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	pfn := filepath.Join(dir, PaletteFile)
	if _, err := os.Stat(pfn); err != nil {
		if err := imagex.Save(PaletteImage(), pfn); err != nil {
			return err
		}
	}
	mtl := fmt.Sprintf("newmtl morph\nKa 0 0 0\nKd 1 1 1\nKs 0 0 0\nmap_Kd %s\n", PaletteFile)
	if err := os.WriteFile(filepath.Join(dir, name+".mtl"), []byte(mtl), 0644); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(dir, name+".obj"))
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	fmt.Fprintf(w, "# objmorph\nmtllib %s.mtl\n", name)
	for _, p := range m.Verts {
		fmt.Fprintf(w, "v %.5g %.5g %.5g\n", p.X, p.Y, p.Z)
	}
	for _, nv := range m.Normals {
		fmt.Fprintf(w, "vn %.4g %.4g %.4g\n", nv.X, nv.Y, nv.Z)
	}
	// one vt per palette color used
	vts := map[int]int{}
	ftex := make([]int, len(m.Tris))
	for ti, t := range m.Tris {
		c := m.Colors[t[0]].Add(m.Colors[t[1]]).Add(m.Colors[t[2]]).DivScalar(3)
		pi := paletteIndex(c)
		vi, ok := vts[pi]
		if !ok {
			vi = len(vts) + 1
			vts[pi] = vi
			u, v := paletteUV(pi)
			fmt.Fprintf(w, "vt %.6g %.6g\n", u, v)
		}
		ftex[ti] = vi
	}
	fmt.Fprintf(w, "g morph\nusemtl morph\n")
	hasN := len(m.Normals) == len(m.Verts)
	for ti, t := range m.Tris {
		tx := ftex[ti]
		if hasN {
			fmt.Fprintf(w, "f %d/%d/%d %d/%d/%d %d/%d/%d\n", t[0]+1, tx, t[0]+1, t[1]+1, tx, t[1]+1, t[2]+1, tx, t[2]+1)
		} else {
			fmt.Fprintf(w, "f %d/%d %d/%d %d/%d\n", t[0]+1, tx, t[1]+1, tx, t[2]+1, tx)
		}
	}
	return w.Flush()
}
