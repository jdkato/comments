// Package probe does things.
package probe

// Add returns the sum of a and b.
func Add(a, b int) int { return a + b }

// Sum returns the sum of a and b.
//
// Deprecated: use Add.
func Sum(a, b int) int {
	// TODO(jdkato): make this faster.
	return a + b // slow path
}
