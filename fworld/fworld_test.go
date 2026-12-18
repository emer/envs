// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fworld

import "testing"

func TestFWorld(t *testing.T) {
	ev := &FWorld{}
	ev.Config(100)
	if err := ev.Validate(); err != nil {
		t.Fatal(err)
	}
	ev.Init(0)
	if len(ev.Pats) != len(ev.Mats)+len(ev.Acts) {
		t.Errorf("pats not loaded: %d", len(ev.Pats))
	}
	sum := float32(0)
	for _, v := range ev.Pats["Wall"].Values {
		sum += v
	}
	if sum == 0 {
		t.Errorf("Wall pattern is empty")
	}
	for i := 0; i < 500; i++ {
		act := ev.ActGen()
		ev.Action(ev.Acts[act], nil)
		ev.Step()
	}
	if ev.Trial.Cur != 499%100 || ev.Epoch.Cur != 4 {
		t.Errorf("counters: trial %d epoch %d", ev.Trial.Cur, ev.Epoch.Cur)
	}
	for _, nm := range []string{"Depth", "FovDepth", "Fovea", "ProxSoma", "Vestibular", "Inters", "Action"} {
		if ev.State(nm) == nil {
			t.Errorf("nil state: %s", nm)
		}
	}
	if ev.State("Nope") != nil {
		t.Errorf("expected nil state")
	}
}
