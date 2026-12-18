# Approach

This environment is a simplified version of [fworld](../fworld) focused on approaching things you want / need.  Target behavior is to orient L / R until a CS sensory cue appears that is consistent with current body state, and then move Forward until the Distance = proximal, and you then Consume.

* Actions are: Forward, Left, Right, Consume: move forward to approach desired item, go L or R to look for something you desire.  Consume when you get to zero distance -- no effect before then (waste of time).

* `Drives`: different drive-like body states (hunger, thirst, etc), that are satisfied by a corresponding US outcome.

* `CSPerDrive`: number of different CS sensory cues associated with each US (simplest case is 1 -- one-to-one mapping), presented on a "fovea" input layer.

* `Locations`: different locations where you can be currently looking, each of which can hold a different CS sensory cue and associated US, available when you approach and consume.  Current location is an input, and determines contents of the fovea.  wraps around.

* `DistMax`: Maximum Distance in time steps -- actual starting distance can be less than this.  This can be represented as a popcode.  Start at random distances.

# Usage

`approach` is a library package (`github.com/emer/envs/v2/approach`) implementing the emergent v2 `env.Env` interface (`Init(run)`, `Step()`, `State(name)`, `String()`, `Label()`). Call `Defaults()` and then `Init(run)`, which re-seeds the env's own `Rand` source (from `RunRandSeed` and the run number) and calls `Config()`. The agent acts via `Action(name, nil)`, and `ActGen()` returns an "instinctive" action that implements a basic policy.

The `approach/approach` subdirectory has a GUI for interactive testing: `go run ./approach/approach` (from the `envs` repo root).
