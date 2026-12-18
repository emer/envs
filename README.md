# envs

<p align="center">
    <a href="https://pkg.go.dev/github.com/emer/envs/v2"><img src="https://img.shields.io/badge/dev-reference-007d9c?logo=go&logoColor=white&style=flat" alt="pkg.go.dev docs"></a>
    <a href="https://github.com/emer/envs/actions"><img alt="GitHub Actions Workflow Status" src="https://img.shields.io/github/actions/workflow/status/emer/envs/go.yml"></a>
    <a href="https://raw.githack.com/wiki/emer/envs/coverage.html"><img alt="Test Coverage" src="https://github.com/emer/envs/wiki/coverage.svg"></a>
    <a href="https://github.com/emer/envs/tags"><img alt="Version" src="https://img.shields.io/github/v/tag/emer/envs?label=version&color=blue"></a>
</p>

This repository contains various [emergent](https://github.com/emer/emergent) `env.Env` environments for simulations, or ingredients for them, providing example code that can be used directly or adapted as needed. It uses [Cogent Core](https://cogentcore.org/core) and [Cogent Lab](https://cogentcore.org/lab).

Each environment is a library package (e.g., `github.com/emer/envs/v2/obj3dsac`), and most have a minimal GUI-based interactive testing program in a subdirectory of the same name (e.g., `obj3dsac/obj3dsac`), so you can directly run and test the code without a full associated simulation:

```bash
go run ./obj3dsac/obj3dsac
```

See also the `physics` package in Cogent Lab for virtual reality 3D environments, and `esg` in emergent for a random sentence generator.

# Strategies

## Separate the "script" from the "production"

For more complex environments, an approach analogous to making a movie can be productive, where you first generate a "script" (screenplay) for the events, and then have a separable system for turning that into a fully-rendered environment.  This separates the different levels of logic and constraints, and helps manage the complexity.

For example, the `saccade` package generates a script based on an abstract 2D visual environment, without any details of the objects involved.  It coordinates the timing of planning vs. execution, and updating current vs. next variables, etc, and renders everything as normalized coordinates in a table.  The `obj3d` package manages lists of 3D object files to present, with shuffled order and train / test sets.  We then use these two packages to animate 3D objects in the `xyz` based `obj3dsac` renderer to provide movie-like inputs for a predictive learning model.

The `emer/esg` package can be a useful tool for generating randomly-sampled story-like inputs with various sources of syntactic and semantic structure -- it is used for example in the `sg` sentence-gestalt model in https://github.com/CompCogNeuro/sims `ch9/sg` to generate sentences with these structures.

