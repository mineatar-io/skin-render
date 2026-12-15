package skin

import "math"

// vector is a point or a direction in the space of the player model, measured in skin pixels. X points to the
// player's left, Y up and Z forward, out of their face, and the player stands on Y = 0.
type vector struct {
	X float64
	Y float64
	Z float64
}

// Add returns the sum of both vectors.
func (a vector) Add(b vector) vector {
	return vector{a.X + b.X, a.Y + b.Y, a.Z + b.Z}
}

// Sub returns the difference of both vectors.
func (a vector) Sub(b vector) vector {
	return vector{a.X - b.X, a.Y - b.Y, a.Z - b.Z}
}

// Scale returns the vector multiplied by the factor.
func (a vector) Scale(factor float64) vector {
	return vector{a.X * factor, a.Y * factor, a.Z * factor}
}

// Dot returns the dot product of both vectors.
func (a vector) Dot(b vector) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

// Cross returns the cross product of both vectors.
func (a vector) Cross(b vector) vector {
	return vector{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}

// Length returns the length of the vector.
func (a vector) Length() float64 {
	return math.Sqrt(a.Dot(a))
}
