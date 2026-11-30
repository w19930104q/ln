package ln

type Shape interface {
	Compile()
	BoundingBox() Box
	Contains(Vector, float64) bool
	Intersect(Ray) Hit
	Paths() Paths
}

type EmptyShape struct {
}

func (s *EmptyShape) Compile() {
}

func (s *EmptyShape) BoundingBox() Box {
	return Box{Vector{}, Vector{}}
}

func (s *EmptyShape) Contains(v Vector, f float64) bool {
	return false
}

func (s *EmptyShape) Intersect(r Ray) Hit {
	return NoHit
}

func (s *EmptyShape) Paths() Paths {
	return nil
}

type TransformedShape struct {
	Shape
	Matrix  Matrix
	Inverse Matrix
}

func NewTransformedShape(s Shape, m Matrix) Shape {
	return &TransformedShape{s, m, m.Inverse()}
}

func (s *TransformedShape) Compile() {
	s.Shape.Compile()
}

func (s *TransformedShape) BoundingBox() Box {
	return s.Matrix.MulBox(s.Shape.BoundingBox())
}

func (s *TransformedShape) Contains(v Vector, f float64) bool {
	return s.Shape.Contains(s.Inverse.MulPosition(v), f)
}

func (s *TransformedShape) Intersect(r Ray) Hit {
	localRay := s.Inverse.MulRay(r)
	hit := s.Shape.Intersect(localRay)
	if !hit.Ok() {
		return hit
	}
	localPoint := localRay.Position(hit.T)
	worldPoint := s.Matrix.MulPosition(localPoint)
	toPoint := worldPoint.Sub(r.Origin)
	worldT := toPoint.Dot(r.Direction)
	if worldT <= 0 {
		return NoHit
	}
	return Hit{s, worldT}
}

func (s *TransformedShape) Paths() Paths {
	return s.Shape.Paths().Transform(s.Matrix)
}
