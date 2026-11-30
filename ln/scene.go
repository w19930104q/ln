package ln

type View struct {
	Matrix Matrix
	Eye    Vector
	Width  float64
	Height float64
}

func NewView(eye, center, up Vector, width, height, fovy, near, far float64) View {
	aspect := width / height
	matrix := LookAt(eye, center, up)
	matrix = matrix.Perspective(fovy, aspect, near, far)
	return View{matrix, eye, width, height}
}

func (v View) Unproject(screenX, screenY float64) Ray {
	ndc := Vector{
		(screenX/v.Width)*2 - 1,
		(screenY/v.Height)*2 - 1,
		-1,
	}
	inv := v.Matrix.Inverse()
	origin := inv.MulPositionW(ndc)
	far := Vector{ndc.X, ndc.Y, 1}
	farPoint := inv.MulPositionW(far)
	direction := farPoint.Sub(origin).Normalize()
	return Ray{origin, direction}
}

type Scene struct {
	Shapes []Shape
	Tree   *Tree
}

func (s *Scene) Compile() {
	for _, shape := range s.Shapes {
		shape.Compile()
	}
	if s.Tree == nil {
		s.Tree = NewTree(s.Shapes)
	}
}

func (s *Scene) Add(shape Shape) {
	s.Shapes = append(s.Shapes, shape)
}

func (s *Scene) Intersect(r Ray) Hit {
	return s.Tree.Intersect(r)
}

func (s *Scene) Visible(eye, point Vector) bool {
	v := eye.Sub(point)
	r := Ray{point, v.Normalize()}
	hit := s.Intersect(r)
	return hit.T >= v.Length()
}

func (s *Scene) Paths() Paths {
	var result Paths
	for _, shape := range s.Shapes {
		result = append(result, shape.Paths()...)
	}
	return result
}

func (s *Scene) Render(eye, center, up Vector, width, height, fovy, near, far, step float64) Paths {
	view := NewView(eye, center, up, width, height, fovy, near, far)
	return s.RenderWithView(view, step)
}

func (s *Scene) RenderWithMatrix(matrix Matrix, eye Vector, width, height, step float64) Paths {
	view := View{matrix, eye, width, height}
	return s.RenderWithView(view, step)
}

func (s *Scene) RenderWithView(view View, step float64) Paths {
	s.Compile()
	paths := s.Paths()
	if step > 0 {
		paths = paths.Chop(step)
	}
	paths = paths.Filter(&ClipFilter{view.Matrix, view.Eye, s})
	if step > 0 {
		paths = paths.Simplify(1e-6)
	}
	screenMatrix := Translate(Vector{1, 1, 0}).Scale(Vector{view.Width / 2, view.Height / 2, 0})
	paths = paths.Transform(screenMatrix)
	return paths
}
