package skin

// plane is an affine function of the position of a point on a canvas: X*x + Y*y + C.
type plane struct {
	X float64
	Y float64
	C float64
}

// At returns the value of the function at the point.
func (p plane) At(x, y float64) float64 {
	return p.X*x + p.Y*y + p.C
}

// Scale returns the function multiplied by the factor.
func (p plane) Scale(factor float64) plane {
	return plane{p.X * factor, p.Y * factor, p.C * factor}
}
