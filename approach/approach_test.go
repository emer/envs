// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package approach

import "testing"

func TestApproach(t *testing.T) {
	ev := &Approach{}
	ev.Defaults()
	ev.Init(0)
	ev.Step()
	nrew := 0
	for i := 0; i < 500; i++ {
		act := ev.ActGen()
		ev.Action(ev.Acts[act], nil)
		if ev.Rew > 0 {
			nrew++
		}
		ev.Step()
	}
	if nrew == 0 {
		t.Errorf("instinctive policy never got reward")
	}
	if ev.State("CS") == nil || ev.State("Nope") != nil {
		t.Errorf("State lookup wrong")
	}
}
