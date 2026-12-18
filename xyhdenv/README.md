# XY + Head Direction Environment

xyhdenv is adapted from [FWorld](https://github.com/emer/envs/tree/master/fworld).  It is designed for developing navigation models that require only simple inputs like location, orientation, and vestibular info.

It simply contains 4 walls at the edges of the environment, and the rest of the environment if blank.

# Usage

`xyhdenv` is a library package (`github.com/emer/envs/v2/xyhdenv`) implementing the emergent v2 `env.Env` interface (`Init(run)`, `Step()`, `State(name)`, `String()`, `Label()`), plus agent-style `Action(name, nil)` and `ActGen()` methods, following the same conventions as [fworld](../fworld). The state elements are: `ProxSoma`, `Angle`, `PrevAngle`, `Vestibular`, `Position`, `PrevPosition`, and `Action`.

The hand-crafted bit patterns in `pats.json` are embedded in the package. All random numbers come from the env's own `Rand` source, seeded in `Init` from `RunRandSeed` and the run number.

The `xyhdenv/xyhdenv` subdirectory has a GUI for interactive testing: `go run ./xyhdenv/xyhdenv` (from the `envs` repo root).
