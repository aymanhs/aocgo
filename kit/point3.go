package kit

// Point3 is a point or vector in 3D integer space.
type Point3 struct{ X, Y, Z int }

func (p Point3) Add(q Point3) Point3 { return Point3{p.X + q.X, p.Y + q.Y, p.Z + q.Z} }
func (p Point3) Sub(q Point3) Point3 { return Point3{p.X - q.X, p.Y - q.Y, p.Z - q.Z} }
func (p Point3) Neg() Point3         { return Point3{-p.X, -p.Y, -p.Z} }

// Mul scales p by k.
func (p Point3) Mul(k int) Point3 { return Point3{p.X * k, p.Y * k, p.Z * k} }

// Dot returns the dot product of p and q.
func (p Point3) Dot(q Point3) int { return p.X*q.X + p.Y*q.Y + p.Z*q.Z }

// Cross returns the cross product p x q.
func (p Point3) Cross(q Point3) Point3 {
	return Point3{p.Y*q.Z - p.Z*q.Y, p.Z*q.X - p.X*q.Z, p.X*q.Y - p.Y*q.X}
}

// Manhattan returns the Manhattan distance from p to q.
func (p Point3) Manhattan(q Point3) int {
	return Abs(p.X-q.X) + Abs(p.Y-q.Y) + Abs(p.Z-q.Z)
}

// Dirs6 are the face neighbours (±X, ±Y, ±Z); Dirs26 also include edges and corners.
var (
	Dirs6  = []Point3{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	Dirs26 = dirs26()
)

func dirs26() []Point3 {
	var out []Point3
	for x := -1; x <= 1; x++ {
		for y := -1; y <= 1; y++ {
			for z := -1; z <= 1; z++ {
				if x != 0 || y != 0 || z != 0 {
					out = append(out, Point3{x, y, z})
				}
			}
		}
	}
	return out
}

// Neighbors6 returns the six face-adjacent points, in Dirs6 order.
func (p Point3) Neighbors6() []Point3 { return p.neighbors(Dirs6) }

// Neighbors26 returns all 26 surrounding points, in Dirs26 order.
func (p Point3) Neighbors26() []Point3 { return p.neighbors(Dirs26) }

func (p Point3) neighbors(dirs []Point3) []Point3 {
	out := make([]Point3, len(dirs))
	for i, d := range dirs {
		out[i] = p.Add(d)
	}
	return out
}
