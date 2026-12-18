// Copyright (c) 2021, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package images

//go:generate core generate -add-types

import (
	"fmt"
	"image"
	"path/filepath"
	"sort"
	"strings"

	"cogentcore.org/core/base/errors"
	"cogentcore.org/core/base/fsx"
	"cogentcore.org/core/base/imagex"
	"cogentcore.org/core/base/iox/jsonx"
	"cogentcore.org/core/base/slicesx"
	"cogentcore.org/core/gpu"
	"cogentcore.org/core/math32"
	"cogentcore.org/core/math32/minmax"
	"cogentcore.org/core/math32/vecint"
	"cogentcore.org/lab/base/mpi"
	"cogentcore.org/lab/base/randx"
	"cogentcore.org/lab/patterns"
	"cogentcore.org/lab/stats/metric"
	"cogentcore.org/lab/table"
	"cogentcore.org/lab/tensor"
	"cogentcore.org/lab/tensor/tensormpi"
	"github.com/emer/emergent/v2/env"
	"github.com/emer/v1vision/v1std"
	"github.com/emer/v1vision/v1vision"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// TrialState contains the state for a given trial.
// Trials are processed data-parallel per Step().
type TrialState struct {
	// Cat is the current category.
	Cat string

	// CatIdx is the index of current category.
	CatIdx int

	// Img is the current image file name, as cat/file or file.
	Img string

	// Trans is the current translation.
	Trans math32.Vector2

	// Scale is the current scaling.
	Scale float32

	// Rot is the current rotation, in degrees.
	Rot float32

	// Image is the transformed image, as presented to the V1 filters.
	Image image.Image `display:"-"`
}

func (st *TrialState) String() string {
	return fmt.Sprintf("%s:%s", st.Cat, st.Img)
}

// ImagesEnv presents images from a list of image files (see [Images]),
// with random affine transformations (translation, scale, rotation),
// filtered through V1-like complex and DoG color filters (v1vision V1cMulti).
// The Output state is a category pattern (localist or random).
// Multiple trials are processed data-parallel per Step(), as NData.
type ImagesEnv struct {

	// Name of this environment (Train, Test mode).
	Name string

	// NData is the number of steps to process in data-parallel.
	NData int

	// Trials has NData state per trial for last Step().
	Trials []TrialState

	// ImageFile is the base file name (possibly including a path) used for
	// saving and opening the category and train / test split config files:
	// ImageFile_cats.json, ImageFile_ntestN_tst.json, ImageFile_ntestN_trn.json.
	ImageFile string

	// Test presents test items, else train.
	Test bool

	// Sequential presents items in sequential order, else shuffled.
	Sequential bool

	// Images is the images list.
	Images Images

	// TransMax is the maximum amount of translation as proportion of
	// half-width size in each direction: 1 = something in center is now
	// at right edge.
	TransMax math32.Vector2

	// TransSigma, if > 0, generates translations using gaussian normal
	// distribution with this standard deviation, and then clips to TransMax
	// range. This facilitates learning on the central region while still
	// giving exposure to wider area. Typically turn off for last epochs
	// to measure true uniform distribution performance.
	TransSigma float32

	// ScaleRange is the range of scale.
	ScaleRange minmax.F32

	// RotateMax is the maximum degrees of rotation in plane.
	// image is rotated plus or minus in this range.
	RotateMax float32

	// V1c has the full set of V1c complex and DoG color contrast filters.
	V1c v1std.V1cMulti

	// MaxOut is the maximum number of output categories representable here.
	// Set to at least the number of categories in Init.
	MaxOut int

	// OutRandom uses random bit patterns instead of localist output units.
	OutRandom bool

	// RndPctOn is the proportion activity for random patterns.
	RndPctOn float32

	// RndMinDiff is the proportion minimum difference for random patterns.
	RndMinDiff float32

	// OutSize is the output tensor geometry: X*Y must be >= MaxOut.
	// If it is too small, it is set automatically in Init.
	OutSize vecint.Vector2i

	// NOutPer is the number of output units per category
	// for localist patterns. Spiking may benefit from replication.
	// Units are contiguous along the X axis of the output tensor.
	NOutPer int

	// Pats are the output patterns: either localist or random.
	Pats table.Table `display:"no-inline"`

	// Output is the output pattern for current items, NData outer dim.
	Output tensor.Float32

	// StRow is the starting row, e.g., for mpi allocation across processors.
	StRow int

	// EdRow is the ending row, ignored if 0.
	EdRow int

	// Shuffle is the shuffled list of entire set of images.
	// re-shuffled every time through ImgIdxs.
	Shuffle []int

	// ImgIdxs are the indexes of images to present, from StRow to EdRow.
	ImgIdxs []int

	// Row of item list: this is the actual counter driving everything.
	Row env.Counter `display:"inline"`

	// Rand is the random number generator for the env.
	// Created in Init if not already there.
	Rand randx.Rand `display:"-"`

	// RunRandSeed is the random seed multiplier for run counter.
	// It is set to 173 if 0 at start for consistent results by default.
	RunRandSeed int64 `edit:"-"`
}

func (ev *ImagesEnv) Label() string { return ev.Name }

// Trial returns the trial state for given data-parallel index.
func (ev *ImagesEnv) Trial(di int) *TrialState {
	return &ev.Trials[di]
}

// Defaults sets default parameters. Call prior to Config.
func (ev *ImagesEnv) Defaults() {
	ev.TransSigma = 0
	// hard:
	ev.TransMax.Set(0.3, 0.3)   // 0.2 easy, 0.3 hard
	ev.ScaleRange.Set(0.7, 1.2) // 0.8, 1.1 easy, .7-1.2 hard
	ev.RotateMax = 16           // 8 easy, 16 hard
	ev.RndPctOn = 0.2
	ev.RndMinDiff = 0.5
	ev.NOutPer = 5
	ev.V1c.Defaults()
	ev.V1c.SplitColor = true // split is better!
	ev.V1c.StdLowMed16DegZoom1()
}

// ImageList returns the list of images: train or test.
func (ev *ImagesEnv) ImageList() []string {
	if ev.Test {
		return ev.Images.FlatTest
	}
	return ev.Images.FlatTrain
}

// MPIAlloc allocates images across mpi processors,
// setting StRow, EdRow.
func (ev *ImagesEnv) MPIAlloc() {
	ws := mpi.WorldSize()
	nim := ws * (len(ev.ImageList()) / ws) // even multiple of size -- few at end are lost..
	ev.StRow, ev.EdRow, _ = tensormpi.AllocN(nim)
}

// Config configures the env for given number of data-parallel trials,
// and the GPU to use for V1 filtering (nil = create a new one if
// V1c.GPU is true).
func (ev *ImagesEnv) Config(ndata int, netGPU *gpu.GPU) {
	ev.NData = ndata
	v1vision.ComputeGPU = netGPU
	ev.Trials = slicesx.SetLength(ev.Trials, ndata)
	ev.V1c.Config(ndata)
}

func (ev *ImagesEnv) Init(run int) {
	if ev.RunRandSeed == 0 {
		ev.RunRandSeed = 173
	}
	randx.InitSysRand(&ev.Rand, ev.RunRandSeed*(int64(run)+1))
	ev.Images.Rand = ev.Rand
	ev.Row.Init()
	ev.Row.Cur = -1 // init state -- key so that first Step() = 0
	nitm := len(ev.ImageList())
	if ev.EdRow > 0 {
		ev.EdRow = min(ev.EdRow, nitm)
		ev.ImgIdxs = make([]int, ev.EdRow-ev.StRow)
	} else {
		ev.ImgIdxs = make([]int, nitm)
	}
	for i := range ev.ImgIdxs {
		ev.ImgIdxs[i] = ev.StRow + i
	}
	ev.Shuffle = ev.Rand.Perm(nitm)
	ev.Row.Max = len(ev.ImgIdxs)
	nc := len(ev.Images.Cats)
	ev.MaxOut = max(nc, ev.MaxOut)
	ev.ConfigOutSize()
	ev.ConfigPats()
}

// ConfigOutSize ensures that OutSize can hold MaxOut patterns,
// setting it to a roughly square shape if not.
func (ev *ImagesEnv) ConfigOutSize() {
	if ev.OutSize.X*ev.OutSize.Y >= ev.MaxOut {
		return
	}
	ev.OutSize.X = int(math32.Ceil(math32.Sqrt(float32(ev.MaxOut))))
	ev.OutSize.Y = (ev.MaxOut + ev.OutSize.X - 1) / ev.OutSize.X
}

// configFiles returns the category, test, and train config file names.
func (ev *ImagesEnv) configFiles() (cfnm, tsfnm, trfnm string) {
	cfnm = fmt.Sprintf("%s_cats.json", ev.ImageFile)
	tsfnm = fmt.Sprintf("%s_ntest%d_tst.json", ev.ImageFile, ev.Images.NTestPerCat)
	trfnm = fmt.Sprintf("%s_ntest%d_trn.json", ev.ImageFile, ev.Images.NTestPerCat)
	return
}

// OpenConfig opens saved configuration for current images, based on
// ImageFile and Images.NTestPerCat. Config files are required,
// and an error is logged and returned if not present.
// Images.Path must also be set (e.g., via Images.SetPath).
func (ev *ImagesEnv) OpenConfig() error {
	cfnm, tsfnm, trfnm := ev.configFiles()
	if ok, _ := fsx.FileExists(cfnm); !ok {
		return errors.Log(errors.New("ImagesEnv.OpenConfig: Required Cats config file not found: " + cfnm))
	}
	errors.Log(jsonx.Open(&ev.Images.Cats, cfnm))
	errors.Log(jsonx.Open(&ev.Images.ImagesTest, tsfnm))
	errors.Log(jsonx.Open(&ev.Images.ImagesTrain, trfnm))
	ev.Images.ToTrainAll()
	ev.Images.Flats()
	return nil
}

// SaveConfig saves configuration for current images, based on
// ImageFile and Images.NTestPerCat.
func (ev *ImagesEnv) SaveConfig() error {
	cfnm, tsfnm, trfnm := ev.configFiles()
	return errors.Join(errors.Log(jsonx.Save(ev.Images.Cats, cfnm)),
		errors.Log(jsonx.Save(ev.Images.ImagesTest, tsfnm)),
		errors.Log(jsonx.Save(ev.Images.ImagesTrain, trfnm)))
}

// ConfigPats configures the output patterns.
func (ev *ImagesEnv) ConfigPats() {
	if ev.OutRandom {
		ev.ConfigPatsRandom()
	} else {
		ev.ConfigPatsLocalist2D()
	}
}

// ConfigPatsName names the patterns, using category names where available.
func (ev *ImagesEnv) ConfigPatsName() {
	nms := ev.Pats.Column("Name")
	for i := range ev.MaxOut {
		nm := fmt.Sprintf("P%03d", i)
		if i < len(ev.Images.Cats) {
			nm = ev.Images.Cats[i]
		}
		nms.SetString1D(nm, i)
	}
}

// ConfigPatsLocalistPools configures the output patterns: localist case
// with pools for each sub-pool.
func (ev *ImagesEnv) ConfigPatsLocalistPools() {
	oshp := []int{ev.OutSize.Y, ev.OutSize.X, ev.NOutPer, 1}
	ev.Output.SetShapeSizes(ev.NData, ev.OutSize.Y, ev.OutSize.X, ev.NOutPer, 1)
	ev.Pats.Init()
	ev.Pats.AddStringColumn("Name")
	out := ev.Pats.AddFloat32Column("Output", oshp...)
	ev.Pats.SetNumRows(ev.MaxOut)
	for pi := range ev.MaxOut {
		op := out.SubSpace(pi)
		si := ev.NOutPer * pi
		for i := range ev.NOutPer {
			op.SetFloat1D(1, si+i)
		}
	}
	ev.ConfigPatsName()
}

// ConfigPatsLocalist2D configures the output patterns: localist case
// as an overall 2D layer: NOutPer goes along X axis to be contiguous.
func (ev *ImagesEnv) ConfigPatsLocalist2D() {
	oshp := []int{ev.OutSize.Y, ev.OutSize.X * ev.NOutPer}
	ev.Output.SetShapeSizes(ev.NData, ev.OutSize.Y, ev.OutSize.X*ev.NOutPer)
	ev.Pats.Init()
	ev.Pats.AddStringColumn("Name")
	out := ev.Pats.AddFloat32Column("Output", oshp...)
	ev.Pats.SetNumRows(ev.MaxOut)
	for pi := range ev.MaxOut {
		op := out.SubSpace(pi)
		si := ev.NOutPer * pi
		for i := range ev.NOutPer {
			op.SetFloat1D(1, si+i)
		}
	}
	ev.ConfigPatsName()
}

// ConfigPatsRandom configures the output patterns: random case,
// with RndPctOn active units in OutSize, and RndMinDiff proportion
// of active units different between patterns.
// Uses the [patterns] random source (see patterns.NewRand).
func (ev *ImagesEnv) ConfigPatsRandom() {
	oshp := []int{ev.OutSize.Y, ev.OutSize.X}
	ev.Output.SetShapeSizes(ev.NData, ev.OutSize.Y, ev.OutSize.X)
	ev.Pats.Init()
	ev.Pats.AddStringColumn("Name")
	out := ev.Pats.AddFloat32Column("Output", oshp...)
	ev.Pats.SetNumRows(ev.MaxOut)
	np := ev.OutSize.X * ev.OutSize.Y
	nOn := patterns.NFromPct(float64(ev.RndPctOn), np)
	minDiff := patterns.NFromPct(float64(ev.RndMinDiff), nOn)
	patterns.PermutedBinaryMinDiff(out, nOn, 1, 0, minDiff)
	ev.ConfigPatsName()
}

// NewShuffle generates a new random order of items to present.
func (ev *ImagesEnv) NewShuffle() {
	randx.PermuteInts(ev.Shuffle, ev.Rand)
}

// CurImage sets the current image in the given trial state based on Row,
// and returns it.
func (ev *ImagesEnv) CurImage(st *TrialState) string {
	il := ev.ImageList()
	sz := len(ev.ImgIdxs)
	if ev.Row.Cur >= sz {
		ev.Row.Max = sz
		ev.Row.Cur = 0
		ev.NewShuffle()
	}
	r := max(ev.Row.Cur, 0)
	i := ev.ImgIdxs[r]
	if !ev.Sequential {
		i = ev.Shuffle[i]
	}
	st.Img = il[i]
	st.Cat = ev.Images.Cat(st.Img)
	st.CatIdx = ev.Images.CatMap[st.Cat]
	return st.Img
}

// OpenImage opens current image.
func (ev *ImagesEnv) OpenImage(st *TrialState) (image.Image, error) {
	imgNm := ev.CurImage(st)
	fnm := filepath.Join(ev.Images.Path, imgNm)
	img, _, err := imagex.Open(fnm)
	return img, errors.Log(err)
}

// RandTransforms generates random transforms.
func (ev *ImagesEnv) RandTransforms(st *TrialState) {
	if ev.TransSigma > 0 {
		st.Trans.X = float32(randx.GaussianGen(0, float64(ev.TransSigma), ev.Rand))
		st.Trans.X = math32.Clamp(st.Trans.X, -ev.TransMax.X, ev.TransMax.X)
		st.Trans.Y = float32(randx.GaussianGen(0, float64(ev.TransSigma), ev.Rand))
		st.Trans.Y = math32.Clamp(st.Trans.Y, -ev.TransMax.Y, ev.TransMax.Y)
	} else {
		st.Trans.X = (ev.Rand.Float32()*2 - 1) * ev.TransMax.X
		st.Trans.Y = (ev.Rand.Float32()*2 - 1) * ev.TransMax.Y
	}
	st.Scale = ev.ScaleRange.Min + ev.ScaleRange.Range()*ev.Rand.Float32()
	st.Rot = (ev.Rand.Float32()*2 - 1) * ev.RotateMax
}

// TransformImage transforms the image according to current translation,
// scaling and rotation in given trial state.
func (ev *ImagesEnv) TransformImage(st *TrialState, img image.Image) image.Image {
	s := math32.FromPoint(img.Bounds().Size())
	transformer := draw.BiLinear
	tx := 0.5 * st.Trans.X * s.X
	ty := 0.5 * st.Trans.Y * s.Y
	m := math32.Translate2D(s.X*.5+tx, s.Y*.5+ty).Scale(st.Scale, st.Scale).Rotate(math32.DegToRad(st.Rot)).Translate(-s.X*.5, -s.Y*.5)
	s2d := f64.Aff3{float64(m.XX), float64(m.XY), float64(m.X0), float64(m.YX), float64(m.YY), float64(m.Y0)}

	// use first color in upper left as fill color
	clr := img.At(0, 0)
	dst := image.NewRGBA(img.Bounds())
	src := image.NewUniform(clr)
	draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)

	transformer.Transform(dst, s2d, img, img.Bounds(), draw.Over, nil) // Over superimposes over bg
	return dst
}

// SetOutput sets output for given data index by category.
func (ev *ImagesEnv) SetOutput(di, out int) {
	ot := ev.Output.SubSpace(di).(*tensor.Float32)
	ot.SetZeros()
	otc := ev.Pats.Column("Output").SubSpace(out)
	ot.CopyCellsFrom(otc, 0, 0, ot.Len())
}

// FloatIdx32 contains a float32 value and its index.
type FloatIdx32 struct {
	Val float32
	Idx int
}

// ClosestRows32 returns the sorted list of distances from probe pattern
// and patterns in an tensor.Float32 where the outer-most dimension is
// assumed to be a row (e.g., as a column in a table), using the given metric function,
// *which must have the Increasing property*, i.e., larger = further.
// Col cell sizes must match size of probe (panics if not).
func ClosestRows32(probe *tensor.Float64, col *tensor.Float32, mfun metric.Metrics) []FloatIdx32 {
	pr1d := tensor.As1D(probe)
	rows := col.DimSize(0)
	csz := col.Len() / rows
	if csz != probe.Len() {
		panic("images.ClosestRows32: probe size != cell size of tensor column!\n")
	}
	dsts := make([]FloatIdx32, rows)
	for ri := range rows {
		st := ri * csz
		rvals := col.Values[st : st+csz]
		v := mfun.Call(pr1d, tensor.NewFloat32FromValues(rvals...))
		dsts[ri].Val = float32(v.Float1D(0))
		dsts[ri].Idx = ri
	}
	sort.Slice(dsts, func(i, j int) bool {
		return dsts[i].Val < dsts[j].Val
	})
	return dsts
}

// OutErr scores the output activity of network, returning the index of
// item with closest fit to given pattern, and 1 if that is error, 0 if correct.
// also returns a top-two error: if 2nd closest pattern was correct.
func (ev *ImagesEnv) OutErr(tsr *tensor.Float64, curCatIdx int) (maxi int, err, err2 float64) {
	ocol := ev.Pats.Column("Output").Tensor.(*tensor.Float32)
	dsts := ClosestRows32(tsr, ocol, metric.MetricInvCorrelation)
	maxi = dsts[0].Idx
	err = 1.0
	if maxi == curCatIdx {
		err = 0
	}
	err2 = err
	if dsts[1].Idx == curCatIdx {
		err2 = 0
	}
	return
}

func (ev *ImagesEnv) String() string {
	return ev.TrialName(0)
}

// TrialName returns the string rep of the env state for given data index.
func (ev *ImagesEnv) TrialName(di int) string {
	st := ev.Trial(di)
	return st.String()
}

func (ev *ImagesEnv) Step() bool {
	imgs := make([]image.Image, ev.NData)
	for di := range ev.NData {
		st := ev.Trial(di)
		if ev.Row.Incr() {
			ev.NewShuffle()
		}
		ev.RandTransforms(st)
		img, err := ev.OpenImage(st)
		if err != nil {
			continue
		}
		img = ev.TransformImage(st, img)
		st.Image = img
		imgs[di] = img
		ev.SetOutput(di, st.CatIdx)
	}
	ev.V1c.RunImages(imgs...)
	return true
}

// State returns the given state element. V1 complex outputs are named
// "V1" + the V1cParams Name, and DoG color outputs are "V1C" + the
// DoGParams Name, matched case-insensitively. For the default
// StdLowMed16DegZoom1 config these are: V1l16, V1m16, V1m8, V1h8,
// V1Cl16, V1Cm16, V1Cl8, V1Cm8. "Output" is the category output.
func (ev *ImagesEnv) State(element string) tensor.Values {
	if element == "Output" {
		return &ev.Output
	}
	if nm, ok := strings.CutPrefix(element, "V1C"); ok {
		for _, vp := range ev.V1c.DoGParams {
			if strings.EqualFold(vp.Name, nm) {
				return &vp.Output
			}
		}
	}
	if nm, ok := strings.CutPrefix(element, "V1"); ok {
		for _, vp := range ev.V1c.V1cParams {
			if strings.EqualFold(vp.Name, nm) {
				return &vp.Output
			}
		}
	}
	return nil
}

// Compile-time check that implements Env interface
var _ env.Env = (*ImagesEnv)(nil)
