// Copyright (c) 2020, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package xyhdenv

//go:generate core generate -add-types

import (
	"fmt"

	"cogentcore.org/core/math32"
	"cogentcore.org/lab/base/randx"
	"cogentcore.org/lab/tensor"
	"github.com/emer/emergent/v2/env"
	"github.com/emer/emergent/v2/popcode"
)

// XYHDEnv is a flat-world grid-based environment with XY position and Head Direction, adapted from fworld
type XYHDEnv struct {

	// name of this environment
	Name string

	// description of this environment
	Desc string

	// update display -- turn off to make it faster
	Disp bool

	// size of 2D world
	Size math32.Vector2i

	// size of patterns for mats, acts
	PatSize math32.Vector2i

	// size of patterns for xy coordinates
	PosSize math32.Vector2i

	// 2D grid world, each cell is a material (mat)
	World *tensor.Int `display:"no-inline"`

	// list of materials in the world, 0 = empty.  Any superpositions of states
	// need to be discretely encoded, can be transformed through action rules
	Mats []string

	// map of material name to index stored in world cell
	MatMap map[string]int

	// index of material below which (inclusive) cannot move -- e.g., 1 for wall
	BarrierIdx int

	// patterns for each material (must include Empty) and for each action
	Pats map[string]*tensor.Float32

	// list of actions: starts with: Left, Right, Forward
	Acts []string

	// action map of action names to indexes
	ActMap map[string]int

	// map of optional interoceptive and world-dynamic parameters -- cleaner to store in a map
	Params map[string]float32

	// angle increment for rotation, in degrees -- defaults to 90
	AngInc int

	// total number of rotation angles in a circle
	NRotAngles int `edit:"-"`

	// for debugging, print out a trace of the action generation logic
	TraceActGen bool

	// number of units in ring population codes
	RingSize int `edit:"-"`

	// number of units in population codes
	VesSize int `edit:"-"`

	// population code values, in normalized units
	PopCode popcode.OneD

	// 2d population code values, in normalized units
	PopCode2d popcode.TwoD

	// angle population code values, in normalized units
	AngCode popcode.Ring

	// previous location of agent, floating point
	PrevPosF math32.Vector2 `edit:"-"`

	// previous location of agent, integer
	PrevPosI math32.Vector2i `edit:"-"`

	// current location of agent, floating point
	PosF math32.Vector2 `edit:"-"`

	// current location of agent, integer
	PosI math32.Vector2i `edit:"-"`

	// previous angle, in degrees
	PrevAngle int `edit:"-"`

	// current angle, in degrees
	Angle int `edit:"-"`

	// angle that we just rotated -- drives vestibular
	RotAng int `edit:"-"`

	// last action taken
	Act int `edit:"-"`

	// material at each right angle: front, right, left, back
	ProxMats []int

	// coordinates for proximal grid points: front, right, left, back
	ProxPos []math32.Vector2i

	// current rendered state tensors -- extensible map
	CurStates map[string]*tensor.Float32

	// next rendered state tensors -- updated from actions
	NextStates map[string]*tensor.Float32

	// list of events, key is tick step, to check each step to drive refresh
	// of consumables -- removed from this active list when complete
	RefreshEvents map[int]*WEvent

	// list of all events, key is tick step
	AllEvents map[int]*WEvent

	// current run of model as provided during Init
	Run env.Counter `display:"inline"`

	// increments over arbitrary fixed number of trials, for general stats-tracking
	Epoch env.Counter `display:"inline"`

	// increments for each step of world, loops over epochs -- for general
	// stats-tracking independent of env state
	Trial env.Counter `display:"inline"`

	// monolithic time counter -- counts up time every step -- used for refreshing world state
	Tick env.Counter `display:"inline"`

	// arbitrary counter for steps within a scene -- resets at consumption event
	Event env.Counter `display:"inline"`

	// arbitrary counter incrementing over a coherent sequence of events:
	// e.g., approaching food -- increments at consumption
	Scene env.Counter `display:"inline"`

	// arbitrary counter incrementing over scenes within larger episode:
	// feeding, drinking, exploring, etc
	Episode env.Counter `display:"inline"`

	// random number generator for the env -- all random calls must use this
	Rand randx.Rand `display:"-"`

	// random seed multiplier for the run counter: seed = RunRandSeed * (run+1)
	RunRandSeed int64 `edit:"-"`
}

func (ev *XYHDEnv) Label() string { return ev.Name }

// Config configures the world
func (ev *XYHDEnv) Config(ntrls int) {
	ev.Name = "Demo"
	ev.Desc = "Example world with xy coordinate system and head direction"
	ev.Mats = []string{"Empty", "Wall"}
	ev.BarrierIdx = 1
	ev.Acts = []string{"Left", "Right", "Forward"}
	ev.Params = make(map[string]float32)

	ev.Disp = false
	ev.Size.Set(200, 200) // if changing to non-square, reset the popcode2d min
	ev.PatSize.Set(5, 5)
	ev.PosSize.Set(12, 12)
	ev.AngInc = 90
	ev.RingSize = 16 // was 16
	ev.VesSize = 12  // was 12
	ev.PopCode.Defaults()
	ev.PopCode.SetRange(-0.2, 1.2, 0.1)
	ev.PopCode2d.Defaults()
	ev.PopCode2d.SetRange(1/(float32(ev.Size.X)-2), 1, 0.2) // assume it's a square, 2 is length of walls
	//ev.PopCode2d.SetRange(0, 1, 0.1) // assume it's a square, 2 is length of walls
	ev.AngCode.Defaults()
	ev.AngCode.SetRange(0, 1, 0.1) // zycyc experiment

	// debugging options:
	ev.TraceActGen = false

	ev.Trial.Max = ntrls

	if ev.RunRandSeed == 0 {
		ev.RunRandSeed = 173
	}
	randx.InitSysRand(&ev.Rand, ev.RunRandSeed)

	ev.ConfigPats()
	ev.ConfigImpl()

	// uncomment to generate a new world
	ev.GenWorld()
	//ev.SaveWorld("world.tsv")
}

// ConfigPats configures the bit pattern representations of mats and acts
func (ev *XYHDEnv) ConfigPats() {
	ev.Pats = make(map[string]*tensor.Float32)
	for _, m := range ev.Mats {
		ev.Pats[m] = tensor.NewFloat32(int(ev.PatSize.Y), int(ev.PatSize.X))
	}
	for _, a := range ev.Acts {
		ev.Pats[a] = tensor.NewFloat32(int(ev.PatSize.Y), int(ev.PatSize.X))
	}
	ev.OpenPatsFS(embedFS, "pats.json") // hand crafted..
}

// ConfigImpl does the automatic parts of configuration
// generally does not require editing
func (ev *XYHDEnv) ConfigImpl() {
	ev.NRotAngles = (360 / ev.AngInc) + 1

	ev.World = tensor.NewInt(int(ev.Size.Y), int(ev.Size.X))

	ev.ProxMats = make([]int, 4)
	ev.ProxPos = make([]math32.Vector2i, 4)

	ev.CurStates = make(map[string]*tensor.Float32)
	ev.NextStates = make(map[string]*tensor.Float32)

	ev.NextStates["ProxSoma"] = tensor.NewFloat32(1, 4, 2, 1)
	ev.NextStates["Angle"] = tensor.NewFloat32(1, ev.RingSize)
	ev.NextStates["PrevAngle"] = tensor.NewFloat32(1, ev.RingSize)
	ev.NextStates["Vestibular"] = tensor.NewFloat32(1, ev.VesSize)
	ev.NextStates["Position"] = tensor.NewFloat32(int(ev.PosSize.Y), int(ev.PosSize.X))
	ev.NextStates["PrevPosition"] = tensor.NewFloat32(int(ev.PosSize.Y), int(ev.PosSize.X))
	ev.NextStates["Action"] = tensor.NewFloat32(int(ev.PatSize.Y), int(ev.PatSize.X))

	ev.CopyNextToCur() // get CurStates from NextStates

	ev.MatMap = make(map[string]int, len(ev.Mats))
	for i, m := range ev.Mats {
		ev.MatMap[m] = i
	}
	ev.ActMap = make(map[string]int, len(ev.Acts))
	for i, m := range ev.Acts {
		ev.ActMap[m] = i
	}
}

func (ev *XYHDEnv) Validate() error {
	if ev.Size == (math32.Vector2i{}) {
		return fmt.Errorf("XYHDEnv: %v has size == 0 -- need to Config", ev.Name)
	}
	return nil
}

// State returns the given current state tensor, or nil if not found.
func (ev *XYHDEnv) State(element string) tensor.Values {
	st, ok := ev.CurStates[element]
	if !ok {
		return nil
	}
	return st
}

// String returns the current state as a string
func (ev *XYHDEnv) String() string {
	return fmt.Sprintf("Evt_%d_Pos_%d_%d_Ang_%d_Act_%s", ev.Event.Cur, ev.PosI.X, ev.PosI.Y, ev.Angle, ev.Acts[ev.Act])
}

// Init is called to restart environment, re-seeding the random
// number generator based on the run.
func (ev *XYHDEnv) Init(run int) {
	if ev.RunRandSeed == 0 {
		ev.RunRandSeed = 173
	}
	randx.InitSysRand(&ev.Rand, ev.RunRandSeed*(int64(run)+1))

	// note: could gen a new random world too..
	//ev.OpenWorld("world.tsv")

	ev.Run.Init()
	ev.Epoch.Init()
	ev.Trial.Init()
	ev.Tick.Init()
	ev.Event.Init()
	ev.Scene.Init()
	ev.Episode.Init()

	ev.Run.Cur = run
	ev.Trial.Cur = -1 // init state -- key so that first Step() = 0
	ev.Tick.Cur = -1
	ev.Event.Cur = -1

	ev.PosI = ev.Size.DivScalar(2) // start in middle -- could be random..
	ev.PosF = Vec2iToVec2(ev.PosI)
	for i := 0; i < 4; i++ {
		ev.ProxMats[i] = 0
	}

	ev.Angle = 0
	ev.RotAng = 0

	ev.RefreshEvents = make(map[int]*WEvent)
	ev.AllEvents = make(map[int]*WEvent)
}

// SetWorld sets given mat at given point coord in world
func (ev *XYHDEnv) SetWorld(p math32.Vector2i, mat int) {
	ev.World.Set(mat, int(p.Y), int(p.X))
}

// GetWorld returns mat at given point coord in world
func (ev *XYHDEnv) GetWorld(p math32.Vector2i) int {
	return ev.World.Value(int(p.Y), int(p.X))
}

// AngMod returns angle modulo within 360 degrees
func AngMod(ang int) int {
	if ang < 0 {
		ang += 360
	} else if ang > 360 {
		ang -= 360
	}
	return ang
}

// AngVec returns the incremental vector to use for given angle, in deg
// such that the largest value is 1.
func AngVec(ang int) math32.Vector2 {
	a := math32.DegToRad(float32(AngMod(ang)))
	v := math32.Vec2(math32.Cos(a), math32.Sin(a))
	return NormVecLine(v)
}

// NormVecLine normalize vector for drawing a line
func NormVecLine(v math32.Vector2) math32.Vector2 {
	av := v.Abs()
	if av.X > av.Y {
		v = v.DivScalar(av.X)
	} else {
		v = v.DivScalar(av.Y)
	}
	return v
}

// Vec2iToVec2 converts an integer vector to a floating point one.
func Vec2iToVec2(v math32.Vector2i) math32.Vector2 {
	return math32.Vec2(float32(v.X), float32(v.Y))
}

// Vec2ToVec2iRound converts a floating point vector to an integer one, rounding.
func Vec2ToVec2iRound(v math32.Vector2) math32.Vector2i {
	return math32.Vec2i(int(math32.Round(v.X)), int(math32.Round(v.Y)))
}

// NextVecPoint returns the next grid point along vector,
// from given current floating and grid points.  v is normalized
// such that the largest value is 1.
func NextVecPoint(cp, v math32.Vector2) (math32.Vector2, math32.Vector2i) {
	n := cp.Add(v)
	g := Vec2ToVec2iRound(n)
	return n, g
}

////////  Vision

// ScanProx scan the proximal space around the agent
func (ev *XYHDEnv) ScanProx() {
	angs := []int{0, -90, 90, 180}
	for i := 0; i < 4; i++ {
		v := AngVec(ev.Angle + angs[i])
		_, gp := NextVecPoint(ev.PosF, v)
		ev.ProxMats[i] = ev.GetWorld(gp)
		ev.ProxPos[i] = gp
	}
}

////////  Actions

// WEvent records an event
type WEvent struct {

	// tick when event happened
	Tick int

	// discrete integer grid position where event happened
	PosI math32.Vector2i

	// floating point grid position where event happened
	PosF math32.Vector2

	// angle pointing when event happened
	Angle int

	// action that took place
	Act int

	// material that was involved (front fovea mat)
	Mat int

	// position of material involved in event
	MatPos math32.Vector2i
}

// NewEvent returns new event with current state and given act, mat
func (ev *XYHDEnv) NewEvent(act, mat int, matpos math32.Vector2i) *WEvent {
	return &WEvent{Tick: ev.Tick.Cur, PosI: ev.PosI, PosF: ev.PosF, Angle: ev.Angle, Act: act, Mat: mat, MatPos: matpos}
}

// AddNewEventRefresh adds event to RefreshEvents (a consumable was consumed).
// always adds to AllEvents
func (ev *XYHDEnv) AddNewEventRefresh(wev *WEvent) {
	ev.RefreshEvents[wev.Tick] = wev
	ev.AllEvents[wev.Tick] = wev
}

// TakeAct takes the action, updates state
func (ev *XYHDEnv) TakeAct(act int) {
	as := ev.Acts[act]
	ev.RotAng = 0

	nmat := len(ev.Mats)
	frmat := min(ev.ProxMats[0], nmat)

	ev.PrevPosF, ev.PrevPosI = ev.PosF, ev.PosI
	ev.PrevAngle = ev.Angle
	switch as {
	case "Left":
		ev.RotAng = ev.AngInc
		ev.Angle = AngMod(ev.Angle + ev.RotAng)
		ev.PosF, ev.PosI = NextVecPoint(ev.PosF, AngVec(ev.Angle)) // when L/R contains forward
	case "Right":
		ev.RotAng = -ev.AngInc
		ev.Angle = AngMod(ev.Angle + ev.RotAng)
		ev.PosF, ev.PosI = NextVecPoint(ev.PosF, AngVec(ev.Angle)) // when L/R contains forward
	case "Forward":
		if frmat > 0 && frmat <= ev.BarrierIdx {
		} else {
			ev.PosF, ev.PosI = NextVecPoint(ev.PosF, AngVec(ev.Angle))
		}
	}
	ev.ScanProx()

	ev.RenderState()
}

// RenderProxSoma renders proximal soma state
func (ev *XYHDEnv) RenderProxSoma() {
	ps := ev.NextStates["ProxSoma"]
	ps.SetZeros()
	for i := 0; i < 4; i++ {
		if ev.ProxMats[i] != 0 {
			ps.Set(1, 0, i, 0, 0) // on
		} else {
			ps.Set(1, 0, i, 1, 0) // off
		}
	}
}

// RenderAngle renders angle using pop ring
func (ev *XYHDEnv) RenderAngle(statenm string, angle int) {
	as := ev.NextStates[statenm]
	av := (float32(angle) / 360.0)
	ev.AngCode.Encode(&as.Values, av, ev.RingSize)
}

// RenderVestibular renders vestibular state
func (ev *XYHDEnv) RenderVestibular() {
	vs := ev.NextStates["Vestibular"]
	nv := 0.5*(float32(-ev.RotAng)/90) + 0.5
	ev.PopCode.Encode(&vs.Values, nv, ev.VesSize, false)
}

// RenderPosition renders position using 2d popcode
func (ev *XYHDEnv) RenderPosition(statenm string, posf math32.Vector2) {
	xy := ev.NextStates[statenm]
	pv := posf
	pv.X /= float32(ev.Size.X) - 2
	pv.Y /= float32(ev.Size.Y) - 2
	ev.PopCode2d.Encode(xy, pv, false)
}

// RenderAction renders action pattern
func (ev *XYHDEnv) RenderAction() {
	av := ev.NextStates["Action"]
	if ev.Act < len(ev.Acts) {
		as := ev.Acts[ev.Act]
		ap, ok := ev.Pats[as]
		if ok {
			av.CopyFrom(ap)
		}
	}
}

// RenderState renders the current state into NextState vars
func (ev *XYHDEnv) RenderState() {
	ev.RenderProxSoma()
	ev.RenderAngle("Angle", ev.Angle)
	ev.RenderAngle("PrevAngle", ev.PrevAngle)
	ev.RenderVestibular()
	ev.RenderPosition("Position", ev.PosF)
	ev.RenderPosition("PrevPosition", ev.PrevPosF)
	ev.RenderAction()
}

// CopyNextToCur copy next state to current state
func (ev *XYHDEnv) CopyNextToCur() {
	for k, ns := range ev.NextStates {
		cs, ok := ev.CurStates[k]
		if !ok {
			cs = ns.Clone().(*tensor.Float32)
			ev.CurStates[k] = cs
		} else {
			cs.CopyFrom(ns)
		}
	}
}

// Step is called to advance the environment state
func (ev *XYHDEnv) Step() bool {
	ev.Epoch.Same() // good idea to just reset all non-inner-most counters at start
	ev.CopyNextToCur()
	ev.Tick.Incr()
	ev.Event.Incr()
	if ev.Trial.Incr() { // true if wraps around Max back to 0
		ev.Epoch.Incr()
	}
	return true
}

// Action takes the given named action. The tensor argument is unused.
func (ev *XYHDEnv) Action(action string, nop tensor.Values) {
	a, ok := ev.ActMap[action]
	if !ok {
		fmt.Printf("Action not recognized: %s\n", action)
		return
	}
	ev.Act = a
	ev.TakeAct(ev.Act)
}

// Compile-time check that implements Env interface
var _ env.Env = (*XYHDEnv)(nil)

////////  Render world

// WorldLineHoriz draw horizontal line
func (ev *XYHDEnv) WorldLineHoriz(st, ed math32.Vector2i, mat int) {
	sx := min(st.X, ed.X)
	ex := max(st.X, ed.X)
	for x := sx; x <= ex; x++ {
		ev.World.Set(mat, int(st.Y), int(x))
	}
}

// WorldLineVert draw vertical line
func (ev *XYHDEnv) WorldLineVert(st, ed math32.Vector2i, mat int) {
	sy := min(st.Y, ed.Y)
	ey := max(st.Y, ed.Y)
	for y := sy; y <= ey; y++ {
		ev.World.Set(mat, int(y), int(st.X))
	}
}

// WorldLine draw line in world with given mat
func (ev *XYHDEnv) WorldLine(st, ed math32.Vector2i, mat int) {
	di := ed.Sub(st)

	if di.X == 0 {
		ev.WorldLineVert(st, ed, mat)
		return
	}
	if di.Y == 0 {
		ev.WorldLineHoriz(st, ed, mat)
		return
	}

	dv := Vec2iToVec2(di)
	dst := dv.Length()
	v := NormVecLine(dv)
	op := Vec2iToVec2(st)
	cp := op
	gp := math32.Vector2i{}
	for {
		cp, gp = NextVecPoint(cp, v)
		ev.SetWorld(gp, mat)
		d := cp.DistanceTo(op) // not very efficient, but works.
		if d >= dst {
			break
		}
	}
}

// WorldRandom distributes n of given material in random locations
func (ev *XYHDEnv) WorldRandom(n, mat int) {
	cnt := 0
	for cnt < n {
		px := ev.Rand.Intn(int(ev.Size.X))
		py := ev.Rand.Intn(int(ev.Size.Y))
		cm := ev.World.Value(py, px)
		if cm == 0 {
			ev.World.Set(mat, py, px)
			cnt++
		}
	}
}

// WorldRect draw rectangle in world with given mat
func (ev *XYHDEnv) WorldRect(st, ed math32.Vector2i, mat int) {
	ev.WorldLineHoriz(st, math32.Vector2i{X: ed.X, Y: st.Y}, mat)
	ev.WorldLineHoriz(math32.Vector2i{X: st.X, Y: ed.Y}, math32.Vector2i{X: ed.X, Y: ed.Y}, mat)
	ev.WorldLineVert(st, math32.Vector2i{X: st.X, Y: ed.Y}, mat)
	ev.WorldLineVert(math32.Vector2i{X: ed.X, Y: st.Y}, math32.Vector2i{X: ed.X, Y: ed.Y}, mat)
}

// GenWorld generates a world -- edit to create in way desired
func (ev *XYHDEnv) GenWorld() {
	wall := ev.MatMap["Wall"]
	ev.World.SetZeros()
	// always start with a wall around the entire world -- no seeing the turtles..
	ev.WorldRect(math32.Vec2i(0, 0), math32.Vec2i(int(ev.Size.X)-1, int(ev.Size.Y)-1), wall)

	// don't put anything in center starting point
	ctr := ev.Size.DivScalar(2)
	ev.SetWorld(ctr, wall)

	// clear center
	ev.SetWorld(ctr, 0)
}

////////  Subcortex / Instinct

// ActGenTrace prints trace of act gen if enabled
func (ev *XYHDEnv) ActGenTrace(desc string, act int) {
	if !ev.TraceActGen {
		return
	}
	fmt.Printf("%s: act: %s\n", desc, ev.Acts[act])
}

// ActGen generates an action for current situation based on simple
// coded heuristics -- i.e., what subcortical evolutionary instincts provide.
func (ev *XYHDEnv) ActGen() int {
	wall := ev.MatMap["Wall"]
	left := ev.ActMap["Left"]
	right := ev.ActMap["Right"]

	nmat := len(ev.Mats)
	frmat := min(ev.ProxMats[0], nmat)
	rmat := min(ev.ProxMats[1], nmat)
	lmat := min(ev.ProxMats[2], nmat)

	rlp := float64(.5)
	rlact := left
	if randx.BoolP(rlp, ev.Rand) {
		rlact = right
	}
	rlps := fmt.Sprintf("%.3g", rlp)

	lastact := ev.Act
	frnd := ev.Rand.Float32()

	act := ev.ActMap["Forward"] // default

	// when L/R contains forward
	switch {
	case frmat == wall:
		if (rmat != wall) && (lmat != wall) {
			if lastact == left || lastact == right {
				act = lastact // keep going
				ev.ActGenTrace("at wall, keep turning", act)
			} else {
				act = rlact
				ev.ActGenTrace(fmt.Sprintf("at wall, rlp: %s, turn", rlps), act)
			}
		} else if rmat == wall {
			act = left
		} else {
			act = right
		}
	default: // random explore -- nothing obvious
		switch {
		case frnd < 0.15:
			if lmat == wall {
				act = right
			} else {
				act = left
			}
			ev.ActGenTrace("turn", act)
		case frnd < 0.3:
			if rmat == wall {
				act = left
			} else {
				act = right
			}
			ev.ActGenTrace("turn", act)
		default:
			ev.ActGenTrace("go", act)
		}
	}
	return act
}
