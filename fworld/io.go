// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fworld

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"

	"cogentcore.org/core/base/errors"
	"cogentcore.org/core/base/fsx"
	"cogentcore.org/core/base/iox/jsonx"
	"cogentcore.org/lab/tensor"
)

//go:embed pats.json
var embedFS embed.FS

// SaveWorld saves the world to a tsv file with empty string for empty cells
func (ev *FWorld) SaveWorld(filename fsx.Filename) error { //types:add
	fp, err := os.Create(string(filename))
	if err != nil {
		return errors.Log(err)
	}
	defer fp.Close()
	bw := bufio.NewWriter(fp)
	for y := 0; y < int(ev.Size.Y); y++ {
		for x := 0; x < int(ev.Size.X); x++ {
			mat := ev.World.Value(y, x)
			ms := ev.Mats[mat]
			if ms == "Empty" {
				ms = ""
			}
			bw.WriteString(ms + "\t")
		}
		bw.WriteString("\n")
	}
	return bw.Flush()
}

// OpenWorld loads the world from a tsv file with empty string for empty cells.
// The loaded world is also used as the initial world restored by Init.
func (ev *FWorld) OpenWorld(filename fsx.Filename) error { //types:add
	fp, err := os.Open(string(filename))
	if err != nil {
		return errors.Log(err)
	}
	defer fp.Close()
	err = ev.ReadWorld(fp)
	if err == nil {
		ev.InitWorld.CopyFrom(ev.World)
	}
	return err
}

// ReadWorld reads the world from tsv-formatted reader,
// with empty string for empty cells.
func (ev *FWorld) ReadWorld(r io.Reader) error {
	ev.World.SetZeros()
	scan := bufio.NewScanner(r)
	for y := 0; y < int(ev.Size.Y); y++ {
		if !scan.Scan() {
			break
		}
		ln := scan.Bytes()
		sz := len(ln)
		if sz == 0 {
			break
		}
		sp := bytes.Split(ln, []byte("\t"))
		sz = min(int(ev.Size.X), len(sp))
		for x := 0; x < sz; x++ {
			ms := string(sp[x])
			if ms == "" {
				continue
			}
			mi, ok := ev.MatMap[ms]
			if !ok {
				fmt.Printf("Mat not found: %s\n", ms)
			} else {
				ev.World.Set(mi, y, x)
			}
		}
	}
	return scan.Err()
}

// patJSON is the JSON format for a pattern, compatible with
// the original etensor JSON format (other fields are ignored).
type patJSON struct {
	Shp    []int
	Values []float32
}

// SavePats saves the patterns to a JSON file.
func (ev *FWorld) SavePats(filename fsx.Filename) error { //types:add
	pj := make(map[string]*patJSON, len(ev.Pats))
	for k, p := range ev.Pats {
		pj[k] = &patJSON{Shp: p.ShapeSizes(), Values: p.Values}
	}
	return errors.Log(jsonx.Save(pj, string(filename)))
}

// OpenPats opens the patterns from a JSON file.
func (ev *FWorld) OpenPats(filename fsx.Filename) error { //types:add
	pj := make(map[string]*patJSON)
	err := jsonx.Open(&pj, string(filename))
	if err != nil {
		return errors.Log(err)
	}
	ev.setPats(pj)
	return nil
}

// OpenPatsFS opens the patterns from a JSON file in given filesystem.
func (ev *FWorld) OpenPatsFS(fsys fs.FS, filename string) error {
	pj := make(map[string]*patJSON)
	err := jsonx.OpenFS(&pj, fsys, filename)
	if err != nil {
		return errors.Log(err)
	}
	ev.setPats(pj)
	return nil
}

// setPats sets Pats from loaded JSON data.
func (ev *FWorld) setPats(pj map[string]*patJSON) {
	if ev.Pats == nil {
		ev.Pats = make(map[string]*tensor.Float32)
	}
	for k, p := range pj {
		t := tensor.NewFloat32(p.Shp...)
		copy(t.Values, p.Values)
		ev.Pats[k] = t
	}
}
