// Copyright (c) 2019, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package corpus

import (
	"path/filepath"
	"slices"
	"testing"

	"cogentcore.org/core/math32/vecint"
)

func TestCorpus(t *testing.T) {
	fnm, err := filepath.Abs("cbt_valid_filt.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir()) // generated vocab file goes here
	ev := &CorpusEnv{Name: "Train"}
	ev.Trial.Max = 1000
	// localist avoids slow generation of distributed word reps.
	if err := ev.Config(false, fnm, 5, vecint.Vec2i(75, 75), true, false, 0.1); err != nil {
		t.Fatal(err)
	}
	ev.Init(0)
	ev.Step()
	if ev.Tick.Cur != 0 || ev.Trial.Cur != 0 {
		t.Errorf("first step counters: tick %d trial %d, want 0", ev.Tick.Cur, ev.Trial.Cur)
	}
	if !slices.Equal(ev.Corpus[0:5], ev.InputWords) {
		t.Errorf("input words %v != corpus %v", ev.InputWords, ev.Corpus[0:5])
	}
	inp := ev.State("Input")
	if !slices.Equal([]int{75, 75}, inp.Shape().Sizes) {
		t.Errorf("input shape: %v", inp.Shape().Sizes)
	}
	sum := 0.0
	for i := range inp.Len() {
		sum += inp.Float1D(i)
	}
	if sum < 1 || sum > 5 { // repeated words can overlap
		t.Errorf("input sum: %g, want 1..5", sum)
	}
	ev.Step()
	if !slices.Equal(ev.Corpus[1:6], ev.InputWords) {
		t.Errorf("input words %v != corpus %v", ev.InputWords, ev.Corpus[1:6])
	}
	t.Log(ev.String())
}
