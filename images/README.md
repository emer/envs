# images

The `images` package manages lists of image files to present, with shuffled order and train / test sets. 

It looks for .jpg or .png files with filenames indicating object category, or in subdirectories organized by category names.

This example is useful for seeing how to generate lists of directories and files.

`ImagesEnv` is an `env.Env` that presents these images with random affine transformations (translation, scale, rotation), filtered through V1-like complex-cell and DoG color-contrast filters from [v1vision](https://github.com/emer/v1vision) (`v1std.V1cMulti`, default `StdLowMed16DegZoom1`). It processes `NData` images in data-parallel per `Step()`, optionally on the GPU (`V1c.GPU`, sharing the network's GPU via `Config(ndata, gpu)`). This is the same env used in the axon `lvis` sim.

Usage:

```go
ev := &images.ImagesEnv{Name: "Train"}
ev.Defaults()
ev.ImageFile = "cu3d100plus" // prefix for saved cats / train / test split json files
ev.Images.NTestPerCat = 2
ev.Images.SplitByItm = true
ev.Images.OpenPath(path, []string{".png"}, "_") // or Images.SetPath + OpenConfig for saved splits
ev.SaveConfig()
ev.Config(ndata, nil) // nil = v1vision creates its own GPU if V1c.GPU
ev.Init(run)
ev.Step()
```

`State` elements: `V1` + V1c filter name (`V1l16`, `V1m16`, `V1m8`, `V1h8`), `V1C` + DoG filter name (`V1Cl16`, `V1Cm16`, `V1Cl8`, `V1Cm8`), and `Output` (category pattern, localist or random). All have `NData` as the outer dimension.

The `images` subdirectory has a GUI test program: `cd images; go run .` (it reads images from `~/ccn_images/CU3D_100_plus_renders`, see below).

# Files

This [google drive folder](https://drive.google.com/drive/folders/13Mi9aUlF1A3sx3JaofX-qzKlxGoViT86?usp=sharing) has .png input files for use in this env.

`CU3D_100_plus_renders.tar.gz` is a set of 30,240 rendered images from 100 3D object categories, with 14.45 average different instances per category, used for much of our object recognition work, including the above paper and originally: O'Reilly, R.C., Wyatte, D., Herd, S., Mingus, B. & Jilk, D.J. (2013). Recurrent Processing during Object Recognition. *Frontiers in Psychology, 4,* 124. [PDF](https://ccnlab.org/papers/OReillyWyatteHerdEtAl13.pdf) | [URL](http://www.ncbi.nlm.nih.gov/pubmed/23554596)

The image specs are: 320x320 color images. 100 object classes, 20 images per exemplar. Rendered with 40° depth rotation about y-axis (plus horizontal flip), 20° tilt rotation about x-axis, 80° overhead lighting rotation. There are no affine in-plane transformations (translation, scale, rotation) because these are easily done on the fly as part of "data augmentation".

