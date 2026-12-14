package kit

import "testing"

func TestPoint3(t *testing.T) {
	a, b := Point3{1, 2, 3}, Point3{-4, 5, 6}
	if a.Add(b) != (Point3{-3, 7, 9}) || a.Sub(b) != (Point3{5, -3, -3}) || a.Neg() != (Point3{-1, -2, -3}) || a.Mul(3) != (Point3{3, 6, 9}) {
		t.Fatal("Add/Sub/Neg/Mul")
	}
	if a.Dot(b) != -4+10+18 {
		t.Fatalf("Dot = %d", a.Dot(b))
	}
	x, y := Point3{1, 0, 0}, Point3{0, 1, 0}
	if x.Cross(y) != (Point3{0, 0, 1}) || y.Cross(x) != (Point3{0, 0, -1}) {
		t.Fatal("Cross")
	}
	if a.Manhattan(b) != 5+3+3 {
		t.Fatal("Manhattan")
	}
	if len(Dirs6) != 6 || len(Dirs26) != 26 || len(a.Neighbors6()) != 6 || len(a.Neighbors26()) != 26 {
		t.Fatal("neighbour counts")
	}
	seen := map[Point3]bool{}
	for _, d := range Dirs26 {
		if d == (Point3{}) || seen[d] {
			t.Fatalf("bad Dirs26 entry %v", d)
		}
		seen[d] = true
	}
}
