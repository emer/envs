# objmorph

Package `objmorph` makes 3D shape morphs between two objects without any point correspondence, by blending their signed distance fields:

1. Each object's mesh (.obj with materials and textures) is normalized to the unit cube: uniformly, or with each axis scaled separately (`Aniso`, the default for morphs), so that objects with different aspect ratios fill the same space and the morph interpolates the extent along each axis.
2. The mesh is converted to a signed distance `Grid`, storing the color of the nearest surface point. Inside vs. outside is determined by a flood fill from the boundary, plus ray-parity votes along the 6 axis directions, which handles meshes with holes and inconsistently oriented or duplicated faces.
3. The morph at proportion `T` is the iso-surface of `(1-T)*A + T*B`, extracted with surface nets, and written as a .obj file whose faces are colored via a shared palette texture, so it loads in the xyz renderer (and obj3dsac) unchanged.

The `objmorph/objmorph` GUI shows objects A and B and the morph between them in interactive 3D views, saves morph series, and computes the shape overlap of all pairs of objects (intersection over union of the normalized shapes), averaged by category and clustered, compared with the self-organized shape categories (`Alt1Cats`) from the axon deepvision model.

The CU3D objects are expected at `~/ccn_images/CU3D_100_plus_models_obj`, as for obj3dsac.

To generate a set of morphs without the GUI:

```sh
cd objmorph/objmorph
go run . -gen -dir ~/ccn_images/CU3D_morphs
```

This makes morphs at T = .40, .45, .50, .55, .60 for each pair of categories (190 pairs, 950 morphs, about 1.8 GB at the default `-res 64`), using the pair of objects with the highest shape overlap per category pair (`-nper` for more; `-alt` for only pairs in different Alt1 categories). Each category pair is in a `catA-catB` subdirectory, and `morphs.tsv` indexes them all: Obj (file, relative to the directory), A, B, CatA, CatB, AltA, AltB, T, Overlap.
