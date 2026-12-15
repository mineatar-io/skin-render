package skin

var (
	// identity is the matrix that leaves vectors as they are
	identity matrix = matrix{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
)

// matrix is a 3x3 matrix that turns vectors, stored as its rows.
type matrix [3]vector

// newRotation returns the matrix that turns vectors x degrees around the X axis, then y degrees around the Y axis,
// then z degrees around the Z axis, each counterclockwise when the axis points toward the viewer.
func newRotation(x, y, z float64) matrix {
	var (
		sinX, cosX float64 = sinCos(x)
		sinY, cosY float64 = sinCos(y)
		sinZ, cosZ float64 = sinCos(z)
	)

	return matrix{
		{cosZ * cosY, cosZ*sinY*sinX - sinZ*cosX, cosZ*sinY*cosX + sinZ*sinX},
		{sinZ * cosY, sinZ*sinY*sinX + cosZ*cosX, sinZ*sinY*cosX - cosZ*sinX},
		{-sinY, cosY * sinX, cosY * cosX},
	}
}

// Apply returns the vector turned by the matrix.
func (m matrix) Apply(v vector) vector {
	return vector{m[0].Dot(v), m[1].Dot(v), m[2].Dot(v)}
}
