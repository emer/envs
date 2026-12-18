# corpus

`CorpusEnv` reads text from a file and presents a window of sequential words as the input.  Words included in the vocabulary can be filtered by frequency at both ends.

For input, a simple bag-of-words is used, with words encoded as localist 1-hot units (requiring a large input layer) or using random distributed vectors in a lower-dimensional space.

Usage: call `Config` (loads the corpus and vocabulary, and allocates corpus positions across MPI processors), then `Init`, then `Step`. The `Input` state has the current window rendered as an `InputSize.Y` x `InputSize.X` tensor.

The vocabulary (`VocabFile`, default `stored_vocab_cbt_train.json`) and the distributed word representations (`word_reps_*.json`) are generated and saved in the current directory on first use, and loaded from there subsequently.

`cbt_valid_filt.json` is a sample corpus (Children's Book Test validation set, filtered). The `corpus` subdirectory has a GUI test program: `cd corpus; go run .` (note: the first run generates distributed word representations for the full vocabulary, which takes about a minute).

Contributed by Taiqi He and Randy O'Reilly
