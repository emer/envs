// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package xyhdenv

import "testing"

func TestXYHDEnv(t *testing.T) {
	ev := &XYHDEnv{}
	ev.Config(100)
	if err := ev.Validate(); err != nil {
		t.Fatal(err)
	}
	ev.Init(0)
	if len(ev.Pats) < len(ev.Mats)+len(ev.Acts) {
		t.Errorf("pats not loaded: %d", len(ev.Pats))
	}
	for i := 0; i < 500; i++ {
		act := ev.ActGen()
		ev.Action(ev.Acts[act], nil)
		ev.Step()
	}
	for _, nm := range []string{"ProxSoma", "Angle", "PrevAngle", "Vestibular", "Position", "PrevPosition", "Action"} {
		if ev.State(nm) == nil {
			t.Errorf("nil state: %s", nm)
		}
	}
}
