package main

import (
	"fmt"
	"image/color"

	"github.com/fogleman/ln/ln"
)

func main() {
	scene := ln.Scene{}

	mesh, err := ln.LoadOBJ("examples/suzanne.obj")
	if err != nil {
		panic(err)
	}
	mesh.FitInside(ln.Box{ln.Vector{-1, -1, -1}, ln.Vector{1, 1, 1}}, ln.Vector{0.5, 0.5, 0.5})

	outerCube := ln.NewCube(ln.Vector{-1.5, -1.5, -1.5}, ln.Vector{1.5, 1.5, 1.5})
	clipSphere := ln.NewSphere(ln.Vector{0, 0, 0}, 1.2)
	innerShape := ln.NewTransformedShape(mesh, ln.Identity())

	scene.Add(outerCube)
	scene.Add(clipSphere)
	scene.Add(innerShape)

	eye := ln.Vector{-3, 2, 2}
	center := ln.Vector{0, 0, 0}
	up := ln.Vector{0, 0, 1}
	width := 1024.0
	height := 1024.0

	paths := scene.Render(eye, center, up, width, height, 50, 0.1, 100, 0.01)

	outerPaths := ln.Paths{}
	clipPaths := ln.Paths{}
	innerPaths := ln.Paths{}
	emptyPaths := ln.Paths{}
	secondPagePaths := ln.Paths{}

	for i, path := range paths {
		switch i % 5 {
		case 0:
			outerPaths = append(outerPaths, path)
		case 1:
			clipPaths = append(clipPaths, path)
		case 2:
			innerPaths = append(innerPaths, path)
		case 3:
			break
		case 4:
			secondPagePaths = append(secondPagePaths, path)
		}
	}

	layers := []ln.ExportLayer{
		{Name: "outer", Paths: outerPaths},
		{Name: "clip", Paths: clipPaths},
		{Name: "inner", Paths: innerPaths},
		{Name: "empty", Paths: emptyPaths},
		{Name: "second-page", Paths: secondPagePaths},
	}

	if err := ln.WriteDual("exportflow", width, height, layers); err != nil {
		panic(err)
	}

	transparent := color.RGBA{0, 0, 0, 0}
	if err := ln.WriteDualAlpha("exportflow_alpha", width, height, layers, transparent); err != nil {
		panic(err)
	}

	fmt.Println("Export-flow dual-format check complete.")
	fmt.Println("Generated: exportflow_outer.svg, exportflow_outer.png, ...")
	fmt.Println("Generated: exportflow_alpha_outer.svg, exportflow_alpha_outer.png, ...")
}
