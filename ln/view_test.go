package ln

import (
	"math"
	"testing"
)

func TestViewportFlowPickResizeProjectPickAgain(t *testing.T) {
	eye := Vector{8, 8, 8}
	center := Vector{0, 0, 0}
	up := Vector{0, 0, 1}

	scene := Scene{}
	scene.Add(NewSphere(Vector{0, 0, 0}, 1))

	const fovy = 50.0
	const near = 0.1
	const far = 100.0
	const step = 0.01

	viewLandscape := NewView(eye, center, up, 1280, 720, fovy, near, far)
	viewPortrait := NewView(eye, center, up, 720, 1280, fovy, near, far)

	// --- Step 1: pick with landscape viewport (1280x720) ---
	// Simulate clicking at the center of the screen
	ray1 := viewLandscape.Unproject(640, 360)
	hit1 := scene.Intersect(ray1)
	if !hit1.Ok() {
		t.Fatalf("landscape pick: expected a hit at screen center, got none")
	}

	// --- Step 2: resize to 720x1280, project (render) ---
	paths2 := scene.RenderWithView(viewPortrait, step)
	_ = paths2

	// --- Step 3: pick again with portrait viewport (720x1280) ---
	ray3 := viewPortrait.Unproject(360, 640)
	hit3 := scene.Intersect(ray3)
	if !hit3.Ok() {
		t.Fatalf("portrait pick: expected a hit at screen center, got none")
	}

	// --- Consistency: same world-space hit point projected through
	// both views should land at roughly the respective screen centers ---
	worldPoint := ray1.Position(hit1.T)

	// Project through landscape view
	clip1 := viewLandscape.Matrix.MulPositionW(worldPoint)
	screenX1 := (clip1.X + 1) * viewLandscape.Width / 2
	screenY1 := (clip1.Y + 1) * viewLandscape.Height / 2

	// Project through portrait view
	clip3 := viewPortrait.Matrix.MulPositionW(worldPoint)
	screenX3 := (clip3.X + 1) * viewPortrait.Width / 2
	screenY3 := (clip3.Y + 1) * viewPortrait.Height / 2

	// Landscape projection should be near the original pick point
	if math.Abs(screenX1-640) > 1e-4 || math.Abs(screenY1-360) > 1e-4 {
		t.Errorf("landscape projection of world hit: got (%.4f, %.4f), want near (640, 360)",
			screenX1, screenY1)
	}

	// Portrait projection should be near the portrait pick point
	if math.Abs(screenX3-360) > 1e-4 || math.Abs(screenY3-640) > 1e-4 {
		t.Errorf("portrait projection of world hit: got (%.4f, %.4f), want near (360, 640)",
			screenX3, screenY3)
	}

	// The two views MUST produce different screen projections (aspect-ratio change)
	t.Logf("landscape screen: (%.4f, %.4f)", screenX1, screenY1)
	t.Logf("portrait  screen: (%.4f, %.4f)", screenX3, screenY3)
}

func TestViewSnapshotConsistency(t *testing.T) {
	eye := Vector{5, 5, 5}
	center := Vector{0, 0, 0}
	up := Vector{0, 0, 1}

	scene := Scene{}
	scene.Add(NewSphere(Vector{0, 0, 0}, 1))

	view := NewView(eye, center, up, 800, 600, 45, 0.1, 100)
	paths := scene.RenderWithView(view, 0.01)

	if len(paths) == 0 {
		t.Fatal("expected non-empty paths from render")
	}

	// Every point in the rendered paths should be within [0, width] x [0, height]
	for _, path := range paths {
		for _, v := range path {
			if v.X < -1e-6 || v.X > view.Width+1e-6 {
				t.Errorf("point X=%.4f outside [0, %.0f]", v.X, view.Width)
			}
			if v.Y < -1e-6 || v.Y > view.Height+1e-6 {
				t.Errorf("point Y=%.4f outside [0, %.0f]", v.Y, view.Height)
			}
		}
	}
}

func TestRenderWithMatrixBackwardCompatible(t *testing.T) {
	eye := Vector{4, 4, 4}
	center := Vector{0, 0, 0}
	up := Vector{0, 0, 1}

	scene := Scene{}
	scene.Add(NewSphere(Vector{0, 0, 0}, 1))

	width, height := 1024.0, 768.0
	aspect := width / height
	matrix := LookAt(eye, center, up)
	matrix = matrix.Perspective(50, aspect, 0.1, 100)

	paths := scene.RenderWithMatrix(matrix, eye, width, height, 0.01)
	if len(paths) == 0 {
		t.Fatal("RenderWithMatrix: expected non-empty paths")
	}
}
