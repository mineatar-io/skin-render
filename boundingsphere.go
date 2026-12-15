package skin

// boundingSphere returns the middle of the smallest box holding the points, and how far the farthest point is from
// it.
func boundingSphere(points []vector) (vector, float64) {
	var (
		low    vector  = points[0]
		high   vector  = points[0]
		radius float64 = 0
	)

	for _, p := range points[1:] {
		low = vector{min(low.X, p.X), min(low.Y, p.Y), min(low.Z, p.Z)}
		high = vector{max(high.X, p.X), max(high.Y, p.Y), max(high.Z, p.Z)}
	}

	center := low.Add(high).Scale(0.5)

	for _, p := range points {
		radius = max(radius, p.Sub(center).Length())
	}

	return center, radius
}
