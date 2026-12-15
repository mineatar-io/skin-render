package skin

// vector3 is a point or a distance in the space of the player model, measured in skin pixels. X points to the
// player's left, Y points down and Z points forwards, the directions the textures of a skin are laid out in.
type vector3 struct {
	X float64
	Y float64
	Z float64
}

// Add returns the sum of both vectors.
func (a vector3) Add(b vector3) vector3 {
	return vector3{a.X + b.X, a.Y + b.Y, a.Z + b.Z}
}
