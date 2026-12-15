// package probe does things.
package probe

// Add returns the sum of a and b
func Add(a, b int) int { return a + b }

// This function is deprecated; use Add.
func Sum(a, b int) int {
	// TODO make this faster
	// if a > b {
	//   return b
	// }
	return a + b // FIXME
}

// Point is a place on the plane.
type Point struct {
	X int // The distance along the horizontal axis
	Y int
}
