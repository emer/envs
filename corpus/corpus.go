// Copyright (c) 2019, The Emergent Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package corpus

//go:generate core generate -add-types

import (
	"fmt"
	"math"
	"strings"

	"cogentcore.org/core/base/errors"
	"cogentcore.org/core/base/fsx"
	"cogentcore.org/core/base/iox/jsonx"
	"cogentcore.org/core/math32/vecint"
	"cogentcore.org/lab/base/mpi"
	"cogentcore.org/lab/base/randx"
	"cogentcore.org/lab/patterns"
	"cogentcore.org/lab/tensor"
	"cogentcore.org/lab/tensor/tensormpi"
	"github.com/emer/emergent/v2/env"
)

// CorpusEnv reads text from a file and presents a window of sequential words
// as the input.  Words included in the vocabulary can be filtered by frequency
// at both ends.
// For input, a simple bag-of-words is used, with words encoded as localist 1-hot
// units (requiring a large input layer) or using random distributed vectors in a
// lower-dimensional space.
// Call Config and then Init prior to Step.
type CorpusEnv struct {

	// Name of this environment.
	Name string

	// Words is the full list of words used for activating state units according to index.
	Words []string

	// WordMap is the map of words onto index in Words list.
	WordMap map[string]int

	// FreqMap is the map of words onto frequency in entire corpus, normalized.
	FreqMap map[string]float64

	// Corpus is the entire corpus as one long list of words.
	Corpus []string

	// Sentences is the full list of sentences.
	Sentences [][]string

	// SentOffs are offsets into corpus for each sentence.
	SentOffs []int

	// WordReps is the map of words into random distributed vector encodings.
	WordReps tensor.Float32

	// InputWords is the list of words in the current window.
	InputWords []string

	// Input is the current window activation state.
	Input tensor.Float32

	// ProbeMode, instead of presenting full sentences, just probes each word in turn.
	ProbeMode bool

	// WindowSize is the size of sliding window of words to show in input.
	WindowSize int

	// Localist uses localist 1-hot encoding of words, else random dist vectors.
	Localist bool

	// DistPctAct is for distributed representations of words: target
	// percent activity total for WindowSize words all on at same time.
	DistPctAct float64

	// DropOut randomly drops out the highest-frequency inputs.
	DropOut bool

	// UseUNK uses an UNK token for unknown words, otherwise just skip.
	UseUNK bool

	// InputSize is the size of input layer state.
	InputSize vecint.Vector2i

	// MaxVocab is the maximum number of words representable: InputSize.X*Y.
	MaxVocab int

	// VocabFile is the location of the generated vocabulary file.
	// Defaults to stored_vocab_cbt_train.json in the current directory.
	VocabFile string

	// CorpStart is, for this processor (MPI), starting index into Corpus.
	CorpStart int `edit:"-"`

	// CorpEnd is, for this processor (MPI), ending index into Corpus.
	CorpEnd int `edit:"-"`

	// Epoch is an arbitrary increment of number of times through Trial.Max steps.
	Epoch env.Counter `display:"inline"`

	// Trial is the network training step counter.
	Trial env.Counter `display:"inline"`

	// Tick counts steps through the Corpus.
	Tick env.Counter `display:"inline"`

	// Block counts iterations through the entire Corpus.
	Block env.Counter `display:"inline"`

	// Rand is the random number generator for the env, used for DropOut.
	// Created in Config or Init if not already there.
	Rand randx.Rand `display:"-"`

	// RunRandSeed is the random seed multiplier for run counter.
	// It is set to 73 if 0 at start for consistent results by default.
	RunRandSeed int64 `edit:"-"`
}

var epsilon = 1e-7

func (ev *CorpusEnv) Label() string { return ev.Name }

func (ev *CorpusEnv) State(element string) tensor.Values {
	switch element {
	case "Input":
		return &ev.Input
	}
	return nil
}

// initRand initializes the random number generator for given run.
func (ev *CorpusEnv) initRand(run int) {
	if ev.RunRandSeed == 0 {
		ev.RunRandSeed = 73
	}
	randx.InitSysRand(&ev.Rand, ev.RunRandSeed*(int64(run)+1))
}

// Init initializes the env for given run. Call after Config.
func (ev *CorpusEnv) Init(run int) {
	ev.initRand(run)
	ev.Epoch.Init()
	ev.Trial.Init()
	ev.Tick.Init()
	ev.Block.Init()
	ev.Trial.Cur = -1 // init state -- key so that first Step() = 0
	ev.Tick.Cur = -1
}

// Config configures the env, loading the corpus from given inputfile
// (see [JsonData] for format), and allocating across MPI processors.
func (ev *CorpusEnv) Config(probe bool, inputfile string, windowsize int, inputsize vecint.Vector2i, localist, dropout bool, distPctAct float64) error {
	if ev.Rand == nil {
		ev.initRand(0)
	}
	ev.ProbeMode = probe
	ev.WindowSize = windowsize
	ev.InputSize = inputsize
	ev.Localist = localist
	ev.DistPctAct = distPctAct
	ev.MaxVocab = ev.InputSize.X * ev.InputSize.Y
	ev.DropOut = dropout
	if ev.VocabFile == "" {
		ev.VocabFile = "stored_vocab_cbt_train.json"
	}

	if err := ev.LoadFromFile(inputfile); err != nil {
		return err
	}
	ev.SentToCorpus()

	ev.Input.SetShapeSizes(ev.InputSize.Y, ev.InputSize.X)
	ev.InputWords = make([]string, ev.WindowSize)

	if !ev.Localist {
		ev.ConfigWordReps()
	}

	n := len(ev.Corpus)
	if ev.ProbeMode {
		n = len(ev.Words)
	}
	ws := mpi.WorldSize()
	cmodn := ws * (n / ws) // actual number we can process under mpi
	ev.CorpStart, ev.CorpEnd, _ = tensormpi.AllocN(cmodn)
	ev.Tick.Max = ev.CorpEnd - ev.CorpStart
	return nil
}

// JsonData is the full original corpus, in sentence form
type JsonData struct {
	Vocab     []string
	Freqs     []int
	Sentences [][]string
}

// JsonVocab is the map-based encoding of just the vocabulary and frequency
type JsonVocab struct {
	Vocab map[string]int
	Freqs map[string]float64
}

// NormalizeFreqs normalizes the FreqMap values to sum to 1.
func (ev *CorpusEnv) NormalizeFreqs() {
	var s float64
	for _, f := range ev.FreqMap {
		s += f
	}
	for w := range ev.FreqMap {
		ev.FreqMap[w] /= s
	}
}

// LoadFromFile loads the corpus from given file (see [JsonData] for format),
// and either builds the vocabulary and saves it to VocabFile, or loads
// an existing VocabFile.
func (ev *CorpusEnv) LoadFromFile(filename string) error {
	var data JsonData
	if err := jsonx.Open(&data, filename); err != nil {
		return errors.Log(err)
	}
	ev.Words = data.Vocab
	ev.Sentences = data.Sentences
	ev.SentOffs = make([]int, len(ev.Sentences)+1)
	ev.SentOffs[0] = 0
	for i := 1; i <= len(ev.Sentences); i++ {
		ev.SentOffs[i] = ev.SentOffs[i-1] + len(ev.Sentences[i-1])
	}

	ev.WordMap = make(map[string]int)
	ev.FreqMap = make(map[string]float64)
	if ok, _ := fsx.FileExists(ev.VocabFile); ok {
		fmt.Println("Loading existing vocabulary from:", ev.VocabFile)
		var jobj JsonVocab
		if err := jsonx.Open(&jobj, ev.VocabFile); err != nil {
			return errors.Log(err)
		}
		ev.WordMap = jobj.Vocab
		ev.FreqMap = jobj.Freqs
		return nil
	}

	fmt.Println("Building new vocabulary")
	if ev.UseUNK {
		ev.WordMap["[UNK]"] = 0
		ev.FreqMap["[UNK]"] = 0
	}
	for i, w := range ev.Words {
		ev.WordMap[w] = len(ev.WordMap)
		ev.FreqMap[w] = float64(data.Freqs[i])
	}
	ev.NormalizeFreqs()

	if ev.Localist && len(ev.WordMap) > ev.MaxVocab {
		return errors.Log(fmt.Errorf("CorpusEnv: vocab size read %d > MaxVocab %d for localist input", len(ev.WordMap), ev.MaxVocab))
	}

	jobj := JsonVocab{Vocab: ev.WordMap, Freqs: ev.FreqMap}
	errors.Log(jsonx.SaveIndent(jobj, ev.VocabFile))
	return nil
}

// SentToCorpus makes the Corpus out of the Sentences
func (ev *CorpusEnv) SentToCorpus() {
	ev.Corpus = make([]string, 0, len(ev.SentOffs)-1)
	for si := range ev.Sentences {
		for wi := range ev.Sentences[si] {
			w := ev.LookUpWord(ev.Sentences[si][wi])
			if w != "" {
				ev.Corpus = append(ev.Corpus, w)
			}
		}
	}
}

// ConfigWordReps configures the random distributed word representations,
// loading them from a file if it exists, and otherwise generating and
// saving them.
func (ev *CorpusEnv) ConfigWordReps() {
	nwords := len(ev.Words)
	nin := ev.InputSize.X * ev.InputSize.Y
	nun := int(ev.DistPctAct * float64(nin))
	nper := nun / ev.WindowSize // each word has this many active, assuming no overlap
	mindif := nper / 2

	ev.WordReps.SetShapeSizes(nwords, ev.InputSize.Y, ev.InputSize.X)

	fname := fmt.Sprintf("word_reps_%dx%d_on%d_mind%d.json", ev.InputSize.Y, ev.InputSize.X, nper, mindif)

	if ok, _ := fsx.FileExists(fname); ok {
		fmt.Printf("Loading word reps from: %s\n", fname)
		errors.Log(jsonx.Open(&ev.WordReps.Values, fname))
		return
	}
	fmt.Printf("ConfigWordReps: nwords: %d  nin: %d  nper: %d  minDif: %d\n", nwords, nin, nper, mindif)
	patterns.MinDiffPrintIterations = true
	patterns.PermutedBinaryMinDiff(&ev.WordReps, nper, 1, 0, mindif)
	errors.Log(jsonx.Save(ev.WordReps.Values, fname))
}

// CorpusPosToSentIdx returns the sentence, idx of given corpus position
func (ev *CorpusEnv) CorpusPosToSentIdx(pos int) []int {
	idx := make([]int, 2)
	var i, j, curr int
	i = 0
	j = len(ev.SentOffs) - 1
	for {
		curr = (i + j) / 2
		if pos < ev.SentOffs[curr] {
			j = curr - 1
		} else {
			i = curr + 1
		}
		if i >= j {
			idx[0] = curr
			idx[1] = pos - ev.SentOffs[idx[0]]
			break
		}
	}
	return idx
}

// String returns the current state as a string
func (ev *CorpusEnv) String() string {
	if ev.InputWords == nil {
		return ""
	}
	curr := make([]string, len(ev.InputWords))
	copy(curr, ev.InputWords)
	for i := range curr {
		if curr[i] == "" {
			curr[i] = "--"
		}
	}
	return strings.Join(curr, " ")
}

// RenderWords renders the current list of InputWords to Input state
func (ev *CorpusEnv) RenderWords() {
	ev.Input.SetZeros()
	for i := 0; i < ev.WindowSize; i++ {
		if ev.InputWords[i] == "" {
			continue
		}
		widx := ev.WordMap[ev.InputWords[i]]
		if ev.Localist {
			ev.Input.SetFloat1D(1, widx)
			continue
		}
		wp := ev.WordReps.SubSpace(widx)
		n := ev.InputSize.Y * ev.InputSize.X
		for idx := range n {
			wv := wp.Float1D(idx)
			cv := ev.Input.Float1D(idx)
			ev.Input.SetFloat1D(math.Max(wv, cv), idx)
		}
	}
}

// LookUpWord returns the word to use for given word: UNK or "" if
// not in the vocabulary, or "" if dropped out by DropOut.
func (ev *CorpusEnv) LookUpWord(word string) string {
	ans := word
	if _, ok := ev.WordMap[ans]; !ok {
		if ev.UseUNK {
			ans = "[UNK]"
		} else {
			ans = ""
		}
	} else if ev.DropOut {
		samp := ev.Rand.Float64()
		if ev.FreqMap[word]-samp > epsilon {
			ans = ""
		}
	}
	return ans
}

// RenderState renders the current state
func (ev *CorpusEnv) RenderState() {
	cur := ev.CorpStart + ev.Tick.Cur
	if ev.ProbeMode {
		ev.InputWords[0] = ev.Words[cur]
		for i := 1; i < ev.WindowSize; i++ {
			ev.InputWords[i] = ""
		}
	} else {
		for i := 0; i < ev.WindowSize; i++ {
			ev.InputWords[i] = ev.Corpus[(cur+i)%len(ev.Corpus)]
		}
	}
	ev.RenderWords()
}

func (ev *CorpusEnv) Step() bool {
	ev.Epoch.Same() // good idea to just reset all non-inner-most counters at start
	ev.Block.Same()
	if ev.Tick.Incr() {
		ev.Block.Incr()
	}
	if ev.Trial.Incr() {
		ev.Epoch.Incr()
	}
	ev.RenderState()
	return true
}

// Compile-time check that implements Env interface
var _ env.Env = (*CorpusEnv)(nil)
